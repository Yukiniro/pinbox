package library

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Yukiniro/pinbox/internal/version"
)

type migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

func builtinMigrations() ([]migration, error) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	out := make([]migration, 0, len(names))
	for i, name := range names {
		raw, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		ver, migName, err := parseMigrationName(name)
		if err != nil {
			return nil, err
		}
		if ver != i+1 {
			return nil, fmt.Errorf("迁移编号不连续：%s", name)
		}
		sum := sha256.Sum256(raw)
		out = append(out, migration{
			Version:  ver,
			Name:     migName,
			SQL:      string(raw),
			Checksum: hex.EncodeToString(sum[:]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("缺少内置迁移文件")
	}
	return out, nil
}

func parseMigrationName(filename string) (int, string, error) {
	base := strings.TrimSuffix(filename, ".sql")
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		return 0, "", fmt.Errorf("迁移文件名无效：%s", filename)
	}
	ver, err := strconv.Atoi(parts[0])
	if err != nil || ver < 1 {
		return 0, "", fmt.Errorf("迁移编号无效：%s", filename)
	}
	return ver, parts[1], nil
}

func checksumSQL(sqlText string) string {
	sum := sha256.Sum256([]byte(sqlText))
	return hex.EncodeToString(sum[:])
}

func currentSchemaVersion(db *sql.DB) (int, error) {
	var raw string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = ?`, schemaKey).Scan(&raw); err != nil {
		return 0, err
	}
	ver, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, err
	}
	return ver, nil
}

func verifyAppliedMigrations(db *sql.DB, migs []migration, dbVersion int) error {
	rows, err := db.Query(`SELECT version, name, checksum FROM schema_migrations ORDER BY version ASC`)
	if err != nil {
		return wrap(ErrCorrupt, "", "缺少 schema_migrations")
	}
	defer rows.Close()
	applied := map[int]migration{}
	for rows.Next() {
		var ver int
		var name, sum string
		if err := rows.Scan(&ver, &name, &sum); err != nil {
			return err
		}
		applied[ver] = migration{Version: ver, Name: name, Checksum: sum}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(applied) != dbVersion {
		return wrap(ErrCorrupt, "", "迁移记录与 schema_version 不一致")
	}
	for _, m := range migs {
		if m.Version > dbVersion {
			break
		}
		got, ok := applied[m.Version]
		if !ok {
			return wrap(ErrCorrupt, "", fmt.Sprintf("缺少迁移记录 %d", m.Version))
		}
		if got.Checksum != m.Checksum {
			return wrap(ErrCorrupt, "", fmt.Sprintf("迁移 %d 校验和不匹配，已发布的迁移文件不能改动", m.Version))
		}
	}
	var userVersion int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&userVersion); err != nil {
		return err
	}
	if userVersion != dbVersion {
		return wrap(ErrCorrupt, "", "user_version 与 schema_version 不一致")
	}
	return nil
}

func applyMigration(db *sql.DB, m migration) error {
	rebuild := strings.Contains(strings.ToUpper(m.SQL), "DROP TABLE")
	if rebuild {
		if _, err := db.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
			return err
		}
		defer func() { _, _ = db.Exec(`PRAGMA foreign_keys = ON`) }()
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(m.SQL); err != nil {
		return err
	}
	if rebuild {
		fkRows, err := tx.Query(`PRAGMA foreign_key_check`)
		if err != nil {
			return err
		}
		hasFK := fkRows.Next()
		_ = fkRows.Close()
		if hasFK {
			return fmt.Errorf("重建表后外键检查失败")
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.Exec(`
INSERT INTO schema_migrations(version, name, checksum, applied_at, app_version)
VALUES (?, ?, ?, ?, ?)`, m.Version, m.Name, m.Checksum, now, version.String()); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE meta SET value = ? WHERE key = ?`, strconv.Itoa(m.Version), schemaKey); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, m.Version)); err != nil {
		return err
	}
	return tx.Commit()
}

func applyPending(db *sql.DB, migs []migration, from, to int) error {
	for _, m := range migs {
		if m.Version <= from {
			continue
		}
		if m.Version > to {
			break
		}
		if err := applyMigration(db, m); err != nil {
			return err
		}
	}
	return checkIntegrity(db)
}

func checkIntegrity(db *sql.DB) error {
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("integrity_check: %s", result)
	}
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return fmt.Errorf("foreign_key_check 失败")
	}
	return rows.Err()
}

func snapshotBeforeUpgrade(root string, db *sql.DB, dbVersion int) (string, error) {
	if err := os.MkdirAll(filepath.Join(root, backupsDir), 0o755); err != nil {
		return "", err
	}
	if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return "", err
	}
	need, err := snapshotNeed(root)
	if err != nil {
		return "", err
	}
	free, err := diskFree(root)
	if err != nil {
		return "", err
	}
	if free < need {
		return "", fmt.Errorf("磁盘空间不足，无法在升级前备份资料库")
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	name := fmt.Sprintf("library-v%d-%s.db", dbVersion, stamp)
	dest := filepath.Join(root, backupsDir, name)
	quoted := strings.ReplaceAll(dest, `'`, `''`)
	if _, err := db.Exec(`VACUUM INTO '` + quoted + `'`); err != nil {
		_ = os.Remove(dest)
		return "", err
	}
	if err := verifySnapshot(dest); err != nil {
		_ = os.Remove(dest)
		return "", err
	}
	return dest, nil
}

func snapshotNeed(root string) (uint64, error) {
	var total uint64
	for _, name := range []string{dbFile, dbFile + "-wal", dbFile + "-shm"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return 0, err
		}
		total += uint64(info.Size())
	}
	if total == 0 {
		total = 1 << 20
	}
	return total + total/5 + (1 << 20), nil
}

func verifySnapshot(path string) error {
	db, err := sql.Open("sqlite", path+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("升级前快照 integrity_check 失败：%s", result)
	}
	return nil
}

func pruneBackups(root string) error {
	dir := filepath.Join(root, backupsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var snaps []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "library-v") || !strings.HasSuffix(name, ".db") {
			continue
		}
		snaps = append(snaps, name)
	}
	sort.Strings(snaps)
	if len(snaps) <= keepBackups {
		return nil
	}
	for _, name := range snaps[:len(snaps)-keepBackups] {
		_ = os.Remove(filepath.Join(dir, name))
	}
	return nil
}

func restoreSnapshot(root, snapshot string) error {
	dbPath := filepath.Join(root, dbFile)
	in, err := os.Open(snapshot)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dbPath + ".restore"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	dropWAL(root)
	if err := os.Rename(tmp, dbPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	dropWAL(root)
	return nil
}

func dropWAL(root string) {
	_ = os.Remove(filepath.Join(root, dbFile+"-wal"))
	_ = os.Remove(filepath.Join(root, dbFile+"-shm"))
}

func upgradeIfNeeded(root string, db *sql.DB, migs []migration, target int) error {
	dbVersion, err := currentSchemaVersion(db)
	if err != nil {
		return wrap(ErrCorrupt, root, "缺少 schema_version")
	}
	if dbVersion > target {
		return wrap(ErrUnsupported, root, "这些数据由更新版本的 Pinbox 创建，请升级 Pinbox 后再打开")
	}
	if err := verifyAppliedMigrations(db, migs, dbVersion); err != nil {
		return err
	}
	if dbVersion == target {
		return nil
	}
	snapshot, err := snapshotBeforeUpgrade(root, db, dbVersion)
	if err != nil {
		return wrap(ErrCorrupt, root, "升级前备份失败："+err.Error())
	}
	if err := applyPending(db, migs, dbVersion, target); err != nil {
		_ = db.Close()
		if restoreErr := restoreSnapshot(root, snapshot); restoreErr != nil {
			return wrap(ErrCorrupt, root, "升级未完成，且无法恢复升级前的数据")
		}
		return wrap(ErrCorrupt, root, "升级未完成，已恢复到升级前的数据")
	}
	if err := pruneBackups(root); err != nil {
		return err
	}
	storeID, _ := metaValue(db, storeIDKey)
	_ = writeManifest(root, Manifest{
		Format:            formatValue,
		SchemaVersion:     target,
		StoreID:           storeID,
		CreatedAppVersion: version.String(),
	})
	return nil
}

func metaValue(db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&value)
	return value, err
}

func initFreshSchema(db *sql.DB, migs []migration) error {
	if len(migs) == 0 || migs[0].Version != 1 {
		return fmt.Errorf("缺少 0001 初始化迁移")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(migs[0].SQL); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	storeID := shortID()
	if _, err := tx.Exec(`INSERT INTO meta(key, value) VALUES(?, ?), (?, ?), (?, ?), (?, ?)`,
		formatKey, formatValue,
		schemaKey, "1",
		storeIDKey, storeID,
		createdAtKey, now,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`
INSERT INTO schema_migrations(version, name, checksum, applied_at, app_version)
VALUES (?, ?, ?, ?, ?)`, migs[0].Version, migs[0].Name, migs[0].Checksum, now, version.String()); err != nil {
		return err
	}
	if _, err := tx.Exec(`PRAGMA user_version = 1`); err != nil {
		return err
	}
	return tx.Commit()
}
