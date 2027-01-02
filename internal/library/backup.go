package library

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	preRestorePrefix = "pre-restore-"
	restoreTempMark  = ".pinbox-restore-"
	restoreOldMark   = ".pinbox-pre-restore-"
)

// ExportBackup checkpoints WAL and writes a portable zip of the library's
// authoritative data: library.db, files/ and manifest.json. cache/, backups/
// and SQLite sidecar files are left out. The archive is written to a temp
// file and renamed into place.
func (l *Library) ExportBackup(destArchivePath string) error {
	if l == nil || l.db == nil {
		return ErrClosed
	}
	destArchivePath = strings.TrimSpace(destArchivePath)
	if destArchivePath == "" {
		return fmt.Errorf("请指定备份文件路径")
	}
	dest, err := filepath.Abs(destArchivePath)
	if err != nil {
		return err
	}
	if info, err := os.Stat(dest); err == nil && info.IsDir() {
		return fmt.Errorf("请指定备份文件路径，而不是文件夹：%s", dest)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if _, err := l.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return wrap(ErrCorrupt, l.root, "无法把资料库写入 library.db")
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".pinbox-backup-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()

	if err := writeBackupZip(l, tmp, dest); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := replaceFile(tmpName, dest); err != nil {
		return err
	}
	ok = true
	return nil
}

// RestoreBackup validates archivePath and replaces targetDir with the
// extracted library. Existing data is snapshotted into backups/ first.
// Any failure leaves targetDir unchanged.
func RestoreBackup(archivePath, targetDir string) error {
	archivePath = strings.TrimSpace(archivePath)
	targetDir = strings.TrimSpace(targetDir)
	if archivePath == "" {
		return fmt.Errorf("请指定备份文件")
	}
	if targetDir == "" {
		return fmt.Errorf("请指定恢复目标文件夹")
	}
	archiveAbs, err := filepath.Abs(archivePath)
	if err != nil {
		return err
	}
	targetAbs, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}
	if _, err := os.Stat(archiveAbs); err != nil {
		if os.IsNotExist(err) {
			return wrap(ErrNotFound, archiveAbs, "找不到备份文件")
		}
		return err
	}

	parent := filepath.Dir(targetAbs)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	extractDir, err := os.MkdirTemp(parent, restoreTempMark)
	if err != nil {
		return err
	}
	extractLive := true
	defer func() {
		if extractLive {
			_ = os.RemoveAll(extractDir)
		}
	}()

	if err := extractBackupZip(archiveAbs, extractDir); err != nil {
		return err
	}
	if err := validateExtractedLibrary(extractDir); err != nil {
		return err
	}
	if err := ensureLayout(extractDir); err != nil {
		return err
	}

	existing, err := inspectRestoreTarget(targetAbs)
	if err != nil {
		return err
	}

	var snapshotDir string
	snapshotLive := false
	if existing {
		snapshotDir, err = snapshotLibraryForRestore(targetAbs)
		if err != nil {
			return err
		}
		snapshotLive = true
		defer func() {
			if snapshotLive {
				_ = os.RemoveAll(snapshotDir)
			}
		}()
	}

	if err := swapRestoredLibrary(extractDir, targetAbs, existing); err != nil {
		return err
	}
	extractLive = false

	if snapshotLive {
		dest := filepath.Join(targetAbs, backupsDir, preRestorePrefix+backupStamp())
		if err := os.Rename(snapshotDir, dest); err != nil {
			if copyErr := copyTree(snapshotDir, dest); copyErr != nil {
				return fmt.Errorf("资料库已恢复，但恢复前快照未能写入 backups/：%v", copyErr)
			}
			_ = os.RemoveAll(snapshotDir)
		}
		snapshotLive = false
	}
	return ensureLayout(targetAbs)
}

func writeBackupZip(l *Library, w io.Writer, destAbs string) error {
	zw := zip.NewWriter(w)
	if err := addFileToZip(zw, l.DBPath(), dbFile); err != nil {
		_ = zw.Close()
		return err
	}
	if err := addManifestToZip(zw, l); err != nil {
		_ = zw.Close()
		return err
	}
	if err := addDirToZip(zw, l.FilesDir(), filesDir, destAbs); err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

func addManifestToZip(zw *zip.Writer, l *Library) error {
	manifestPath := filepath.Join(l.root, manifestFile)
	if _, err := os.Stat(manifestPath); err == nil {
		return addFileToZip(zw, manifestPath, manifestFile)
	} else if !os.IsNotExist(err) {
		return err
	}
	m, err := manifestFromDB(l)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	hdr := &zip.FileHeader{Name: manifestFile, Method: zip.Deflate}
	hdr.SetMode(0o644)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func manifestFromDB(l *Library) (Manifest, error) {
	storeID, err := metaValue(l.db, storeIDKey)
	if err != nil {
		return Manifest{}, wrap(ErrCorrupt, l.root, "缺少 store_id")
	}
	ver, err := currentSchemaVersion(l.db)
	if err != nil {
		return Manifest{}, wrap(ErrCorrupt, l.root, "缺少 schema_version")
	}
	return Manifest{
		Format:        formatValue,
		SchemaVersion: ver,
		StoreID:       storeID,
	}, nil
}

func addDirToZip(zw *zip.Writer, absDir, zipName, skipAbs string) error {
	info, err := os.Stat(absDir)
	if err != nil {
		if os.IsNotExist(err) {
			hdr := &zip.FileHeader{Name: zipName + "/", Method: zip.Store}
			hdr.SetMode(0o755 | os.ModeDir)
			_, err := zw.CreateHeader(hdr)
			return err
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s 不是文件夹", zipName)
	}
	return filepath.Walk(absDir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if skipAbs != "" {
			if abs, absErr := filepath.Abs(p); absErr == nil && abs == skipAbs {
				if fi.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		rel, err := filepath.Rel(absDir, p)
		if err != nil {
			return err
		}
		name := zipName
		if rel != "." {
			name = path.Join(zipName, filepath.ToSlash(rel))
		}
		if fi.IsDir() {
			hdr, err := zip.FileInfoHeader(fi)
			if err != nil {
				return err
			}
			hdr.Name = name + "/"
			hdr.Method = zip.Store
			_, err = zw.CreateHeader(hdr)
			return err
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		return addFileToZip(zw, p, name)
	})
}

func addFileToZip(zw *zip.Writer, abs, name string) error {
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = path.Clean(strings.ReplaceAll(name, "\\", "/"))
	hdr.Method = zip.Deflate
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	f, err := os.Open(abs)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

func extractBackupZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return wrap(ErrCorrupt, archivePath, "备份文件不是有效的 zip 归档")
	}
	defer r.Close()

	seenDB := false
	seenManifest := false
	for _, f := range r.File {
		name, skip, err := safeBackupEntry(f.Name)
		if err != nil {
			return err
		}
		if skip {
			continue
		}
		if name == dbFile {
			seenDB = true
		}
		if name == manifestFile {
			seenManifest = true
		}
		if err := extractZipFile(f, destDir, name); err != nil {
			return err
		}
	}
	if !seenDB {
		return wrap(ErrNotLibrary, archivePath, "备份里缺少 library.db")
	}
	if !seenManifest {
		return wrap(ErrNotLibrary, archivePath, "备份里缺少 manifest.json")
	}
	return nil
}

func safeBackupEntry(raw string) (name string, skip bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", true, nil
	}
	slashed := strings.ReplaceAll(raw, "\\", "/")
	if path.IsAbs(slashed) || filepath.IsAbs(raw) || strings.Contains(slashed, ":") {
		return "", false, wrap(ErrPathEscape, raw, "备份包含不安全路径")
	}
	cleaned := path.Clean(slashed)
	if cleaned == "." {
		return "", true, nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false, wrap(ErrPathEscape, raw, "备份包含不安全路径")
	}
	switch {
	case cleaned == cacheDir || strings.HasPrefix(cleaned, cacheDir+"/"):
		return "", true, nil
	case cleaned == backupsDir || strings.HasPrefix(cleaned, backupsDir+"/"):
		return "", true, nil
	case cleaned == dbFile+"-wal" || cleaned == dbFile+"-shm":
		return "", true, nil
	case cleaned == dbFile || cleaned == manifestFile || cleaned == filesDir || strings.HasPrefix(cleaned, filesDir+"/"):
		return cleaned, false, nil
	default:
		return "", true, nil
	}
}

func extractZipFile(f *zip.File, destDir, name string) error {
	target, err := joinExtract(destDir, name)
	if err != nil {
		return err
	}
	if strings.HasSuffix(f.Name, "/") || f.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, rc)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(target)
		return copyErr
	}
	return closeErr
}

func joinExtract(root, rel string) (string, error) {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	abs, err = filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	sep := string(filepath.Separator)
	if abs != rootAbs && !strings.HasPrefix(abs, rootAbs+sep) {
		return "", wrap(ErrPathEscape, rel, "备份包含不安全路径")
	}
	return abs, nil
}

func validateExtractedLibrary(root string) error {
	manifest, err := readManifest(root)
	if err != nil {
		if os.IsNotExist(err) {
			return wrap(ErrNotLibrary, root, "备份里缺少 manifest.json")
		}
		return wrap(ErrCorrupt, root, "manifest.json 无效")
	}
	if manifest.Format != formatValue {
		return wrap(ErrNotLibrary, root, "manifest.json 不是 Pinbox 资料库")
	}
	if manifest.SchemaVersion < 1 {
		return wrap(ErrCorrupt, root, "schema_version 无效")
	}
	if manifest.SchemaVersion > schemaVersion {
		return wrap(ErrUnsupported, root, "这些数据由更新版本的 Pinbox 创建，请升级 Pinbox 后再打开")
	}

	dbPath := filepath.Join(root, dbFile)
	if !looksLikeSQLite(dbPath) {
		return wrap(ErrCorrupt, dbPath, "library.db 不是有效的 SQLite 数据库")
	}
	db, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		return wrap(ErrCorrupt, dbPath, "无法读取 library.db")
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return wrap(ErrCorrupt, dbPath, "无法读取 library.db")
	}
	if err := checkIntegrity(db); err != nil {
		return wrap(ErrCorrupt, dbPath, err.Error())
	}
	if err := validateFormat(db, root); err != nil {
		return err
	}
	ver, err := currentSchemaVersion(db)
	if err != nil {
		return wrap(ErrCorrupt, dbPath, "缺少 schema_version")
	}
	if ver < 1 {
		return wrap(ErrCorrupt, dbPath, "schema_version 过旧且无法迁移")
	}
	if ver > schemaVersion {
		return wrap(ErrUnsupported, dbPath, "这些数据由更新版本的 Pinbox 创建，请升级 Pinbox 后再打开")
	}
	if ver != manifest.SchemaVersion {
		return wrap(ErrCorrupt, root, "manifest.json 与 library.db 的 schema_version 不一致")
	}
	return nil
}

func inspectRestoreTarget(target string) (existingLibrary bool, err error) {
	info, err := os.Stat(target)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if !info.IsDir() {
		return false, wrap(ErrNotDir, target, "恢复目标必须是文件夹")
	}
	if isLibraryDir(target) {
		return true, nil
	}
	empty, err := dirEmpty(target)
	if err != nil {
		return false, err
	}
	if !empty {
		return false, wrap(ErrNotEmpty, target, "请选择空文件夹，或恢复到已有资料库")
	}
	return false, nil
}

func snapshotLibraryForRestore(root string) (string, error) {
	if err := checkpointLibraryFile(filepath.Join(root, dbFile)); err != nil {
		return "", err
	}
	parent := filepath.Dir(root)
	dir, err := os.MkdirTemp(parent, restoreOldMark+"snap-")
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	for _, name := range []string{dbFile, manifestFile} {
		src := filepath.Join(root, name)
		if _, err := os.Stat(src); err != nil {
			if os.IsNotExist(err) && name == manifestFile {
				continue
			}
			return "", err
		}
		if err := copyFile(src, filepath.Join(dir, name)); err != nil {
			return "", err
		}
	}
	if err := copyTree(filepath.Join(root, filesDir), filepath.Join(dir, filesDir)); err != nil {
		return "", err
	}
	ok = true
	return dir, nil
}

func checkpointLibraryFile(dbPath string) error {
	if _, err := os.Stat(dbPath); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)&_journal_mode=WAL")
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func swapRestoredLibrary(extractDir, target string, existing bool) error {
	parent := filepath.Dir(target)
	if !existing {
		if _, err := os.Stat(target); err == nil {
			if err := os.Remove(target); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		return os.Rename(extractDir, target)
	}

	oldDir, err := os.MkdirTemp(parent, restoreOldMark)
	if err != nil {
		return err
	}
	if err := os.Remove(oldDir); err != nil {
		return err
	}
	if err := os.Rename(target, oldDir); err != nil {
		return err
	}
	if err := os.Rename(extractDir, target); err != nil {
		_ = os.Rename(oldDir, target)
		return err
	}
	_ = os.RemoveAll(oldDir)
	return nil
}

func replaceFile(tmp, dest string) error {
	if err := os.Rename(tmp, dest); err == nil {
		return nil
	}
	_ = os.Remove(dest)
	return os.Rename(tmp, dest)
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func copyTree(src, dest string) error {
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(dest, 0o755)
		}
		return err
	}
	if !info.IsDir() {
		return copyFile(src, dest)
	}
	return filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := dest
		if rel != "." {
			target = filepath.Join(dest, rel)
		}
		if fi.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		return copyFile(p, target)
	})
}

func backupStamp() string {
	return time.Now().UTC().Format("20060102T150405Z") + "-" + shortID()[:8]
}
