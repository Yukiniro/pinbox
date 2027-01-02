package library

import (
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Yukiniro/pinbox/internal/version"

	_ "modernc.org/sqlite"
)

const dbFile = "library.db"

// Library is one folder-backed Pinbox library.
type Library struct {
	root string
	db   *sql.DB
}

// Root is the library folder on disk. It may change if the folder is copied.
func (l *Library) Root() string {
	if l == nil {
		return ""
	}
	return l.root
}

// Name is the folder name shown in the workbench.
func (l *Library) Name() string {
	if l == nil || l.root == "" {
		return ""
	}
	return filepath.Base(l.root)
}

// FilesDir is the absolute files/ directory inside the library.
func (l *Library) FilesDir() string {
	return filepath.Join(l.root, filesDir)
}

// DBPath is the absolute library.db path. Callers must not persist it.
func (l *Library) DBPath() string {
	return filepath.Join(l.root, dbFile)
}

// Create initializes an empty library in dir. It never writes sample assets.
func Create(dir string) (*Library, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	switch {
	case err == nil && !info.IsDir():
		return nil, wrap(ErrNotDir, abs, "请选择一个文件夹")
	case err == nil:
		if isLibraryDir(abs) {
			return nil, wrap(ErrAlreadyExists, abs, "")
		}
		empty, err := dirEmpty(abs)
		if err != nil {
			return nil, err
		}
		if !empty {
			return nil, wrap(ErrNotEmpty, abs, "请选择空文件夹，或改用「打开资料库」")
		}
	case os.IsNotExist(err):
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return nil, wrap(ErrNotFound, abs, "无法创建资料库文件夹")
		}
	default:
		return nil, err
	}

	if err := ensureLayout(abs); err != nil {
		return nil, err
	}
	lib, err := openWritable(abs)
	if err != nil {
		return nil, err
	}
	migs, err := builtinMigrations()
	if err != nil {
		_ = lib.Close()
		return nil, err
	}
	if err := initFreshSchema(lib.db, migs); err != nil {
		_ = lib.Close()
		return nil, wrap(ErrCorrupt, abs, "无法初始化资料库结构")
	}
	if schemaVersion > 1 {
		if err := applyPending(lib.db, migs, 1, schemaVersion); err != nil {
			_ = lib.Close()
			return nil, wrap(ErrCorrupt, abs, "无法初始化资料库结构")
		}
	}
	storeID, err := metaValue(lib.db, storeIDKey)
	if err != nil {
		_ = lib.Close()
		return nil, err
	}
	if err := writeManifest(abs, Manifest{
		Format:            formatValue,
		SchemaVersion:     schemaVersion,
		StoreID:           storeID,
		CreatedAppVersion: version.String(),
	}); err != nil {
		_ = lib.Close()
		return nil, err
	}
	return lib, nil
}

// Open validates dir and opens an existing library. It never creates a new
// library when the folder is missing or invalid.
func Open(dir string) (*Library, error) {
	return openLibrary(dir, builtinMigrations, schemaVersion)
}

func openLibrary(dir string, load func() ([]migration, error), target int) (*Library, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, wrap(ErrNotFound, abs, "请重新选择资料库文件夹")
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, wrap(ErrNotDir, abs, "请选择资料库文件夹，而不是单个文件")
	}
	dbPath := filepath.Join(abs, dbFile)
	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			return nil, wrap(ErrNotLibrary, abs, "未找到 library.db。请选择包含 library.db 和 files/ 的资料库文件夹")
		}
		return nil, err
	}
	if !looksLikeSQLite(dbPath) {
		return nil, wrap(ErrCorrupt, abs, "library.db 不是有效的 SQLite 数据库")
	}

	dbVersion, err := peekSchemaVersion(dbPath)
	if err != nil {
		return nil, err
	}
	if dbVersion > target {
		return nil, wrap(ErrUnsupported, abs, "这些数据由更新版本的 Pinbox 创建，请升级 Pinbox 后再打开")
	}

	lib, err := openWritable(abs)
	if err != nil {
		return nil, err
	}
	migs, err := load()
	if err != nil {
		_ = lib.Close()
		return nil, err
	}
	if err := validateFormat(lib.db, abs); err != nil {
		_ = lib.Close()
		return nil, err
	}
	if dbVersion < target {
		if err := upgradeIfNeeded(abs, lib.db, migs, target); err != nil {
			_ = lib.db.Close()
			lib.db = nil
			return nil, err
		}
	} else if err := verifyAppliedMigrations(lib.db, migs, dbVersion); err != nil {
		_ = lib.Close()
		return nil, err
	}
	if err := ensureLayout(abs); err != nil {
		_ = lib.Close()
		return nil, err
	}
	return lib, nil
}

// Close checkpoints WAL and releases the database handle.
func (l *Library) Close() error {
	if l == nil || l.db == nil {
		return nil
	}
	_, _ = l.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	err := l.db.Close()
	l.db = nil
	return err
}

// AbsPath resolves a stored relative path against the current library root.
func (l *Library) AbsPath(rel string) (string, error) {
	if l == nil || l.db == nil {
		return "", ErrClosed
	}
	return joinRoot(l.root, rel)
}

func openWritable(root string) (*Library, error) {
	dbPath := filepath.Join(root, dbFile)
	dsn := dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(1)&_journal_mode=WAL"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, wrap(ErrCorrupt, root, err.Error())
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, wrap(ErrCorrupt, root, "无法读取 library.db")
	}
	if err := applyPragmas(db); err != nil {
		_ = db.Close()
		return nil, wrap(ErrCorrupt, root, err.Error())
	}
	return &Library{root: root, db: db}, nil
}

func applyPragmas(db *sql.DB) error {
	for _, stmt := range []string{
		`PRAGMA journal_mode = WAL`,
		`PRAGMA foreign_keys = ON`,
		`PRAGMA busy_timeout = 5000`,
		`PRAGMA synchronous = NORMAL`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func peekSchemaVersion(dbPath string) (int, error) {
	db, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		return 0, wrap(ErrCorrupt, dbPath, "无法读取 library.db")
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return 0, wrap(ErrCorrupt, dbPath, "无法读取 library.db")
	}
	var format string
	err = db.QueryRow(`SELECT value FROM meta WHERE key = ?`, formatKey).Scan(&format)
	if err != nil {
		return 0, wrap(ErrNotLibrary, dbPath, "library.db 缺少 Pinbox 资料库标记")
	}
	if format != formatValue {
		return 0, wrap(ErrNotLibrary, dbPath, "library.db 不是 Pinbox 资料库")
	}
	var raw string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = ?`, schemaKey).Scan(&raw); err != nil {
		return 0, wrap(ErrCorrupt, dbPath, "缺少 schema_version")
	}
	ver, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, wrap(ErrCorrupt, dbPath, "schema_version 无效")
	}
	if ver < 1 {
		return 0, wrap(ErrCorrupt, dbPath, "schema_version 过旧且无法迁移")
	}
	return ver, nil
}

func validateFormat(db *sql.DB, root string) error {
	format, err := metaValue(db, formatKey)
	if err != nil {
		return wrap(ErrNotLibrary, root, "library.db 缺少 Pinbox 资料库标记")
	}
	if format != formatValue {
		return wrap(ErrNotLibrary, root, "library.db 不是 Pinbox 资料库")
	}
	return nil
}

func isLibraryDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, dbFile))
	return err == nil
}

func dirEmpty(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

func looksLikeSQLite(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var hdr [16]byte
	n, err := f.Read(hdr[:])
	if err != nil || n < 16 {
		return false
	}
	return string(hdr[:]) == "SQLite format 3\x00"
}
