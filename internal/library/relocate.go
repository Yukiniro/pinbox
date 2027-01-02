package library

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const relocateSafetyFloor = 1 << 20

// relocateAfterCopy is a test hook that can force verification to fail
// after the temporary copy is written.
var relocateAfterCopy func(tmpDir string) error

// Relocate copies authoritative storage from srcDir to dstDir.
// The source library should already be closed so WAL is checkpointed.
// On success the destination holds a verified copy and the source stays
// intact. On failure any temporary directory is removed.
func Relocate(srcDir, dstDir string) error {
	src, dst, err := resolveRelocatePaths(srcDir, dstDir)
	if err != nil {
		return err
	}
	if err := preflightRelocate(src, dst); err != nil {
		return err
	}
	if err := checkpointStorage(src); err != nil {
		return fmt.Errorf("无法暂停写入并整理存储：%w", err)
	}

	tmp, err := relocateTempDir(dst)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmp)
		}
	}()

	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return fmt.Errorf("无法创建临时存储目录：%w", err)
	}
	if err := copyAuthoritative(src, tmp); err != nil {
		return fmt.Errorf("无法复制存储数据：%w", err)
	}
	if relocateAfterCopy != nil {
		if err := relocateAfterCopy(tmp); err != nil {
			return err
		}
	}
	if err := verifyRelocatedCopy(src, tmp); err != nil {
		return err
	}
	if err := publishRelocate(tmp, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func resolveRelocatePaths(srcDir, dstDir string) (string, string, error) {
	src, err := filepath.Abs(strings.TrimSpace(srcDir))
	if err != nil {
		return "", "", err
	}
	dst, err := filepath.Abs(strings.TrimSpace(dstDir))
	if err != nil {
		return "", "", err
	}
	if src == "" || dst == "" {
		return "", "", fmt.Errorf("存储位置不能为空")
	}
	return src, dst, nil
}

func preflightRelocate(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return wrap(ErrNotFound, src, "当前存储位置无法访问")
		}
		return err
	}
	if !srcInfo.IsDir() {
		return wrap(ErrNotDir, src, "当前存储位置不是文件夹")
	}
	if _, err := os.Stat(filepath.Join(src, dbFile)); err != nil {
		return wrap(ErrNotLibrary, src, "当前存储缺少 library.db")
	}

	if samePath(src, dst) {
		return fmt.Errorf("目标位置与当前存储位置相同")
	}
	if isInside(src, dst) {
		return fmt.Errorf("目标位置不能是当前存储位置的子目录")
	}
	if isInside(dst, src) {
		return fmt.Errorf("目标位置不能包含当前存储位置")
	}

	dstInfo, err := os.Stat(dst)
	switch {
	case err == nil && !dstInfo.IsDir():
		return wrap(ErrNotDir, dst, "请选择一个文件夹")
	case err == nil:
		empty, emptyErr := dirEmpty(dst)
		if emptyErr != nil {
			return emptyErr
		}
		if !empty {
			return fmt.Errorf("目标文件夹不是空的：%s", dst)
		}
		if err := dirWritable(dst); err != nil {
			return fmt.Errorf("目标位置不可写：%s", dst)
		}
	case os.IsNotExist(err):
		parent := filepath.Dir(dst)
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return fmt.Errorf("无法创建目标位置：%w", err)
		}
		if err := dirWritable(parent); err != nil {
			return fmt.Errorf("目标位置不可写：%s", dst)
		}
	default:
		return err
	}

	need, err := relocateNeed(src)
	if err != nil {
		return err
	}
	freePath := dst
	if _, err := os.Stat(dst); err != nil {
		freePath = filepath.Dir(dst)
	}
	free, err := diskFree(freePath)
	if err != nil {
		return fmt.Errorf("无法检查目标磁盘空间：%w", err)
	}
	if free < need {
		return fmt.Errorf("磁盘空间不足，无法更改存储位置")
	}
	return nil
}

func relocateNeed(src string) (uint64, error) {
	var total uint64
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		if rel == cacheDir || strings.HasPrefix(rel, cacheDir+string(filepath.Separator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() {
			total += uint64(info.Size())
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if total == 0 {
		total = relocateSafetyFloor
	}
	return total + total/5 + relocateSafetyFloor, nil
}

func checkpointStorage(root string) error {
	dbPath := filepath.Join(root, dbFile)
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)&_pragma=wal_checkpoint(TRUNCATE)")
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func relocateTempDir(dst string) (string, error) {
	parent := filepath.Dir(dst)
	base := filepath.Base(dst)
	tmp := filepath.Join(parent, "."+base+".pinbox-relocate")
	if err := os.RemoveAll(tmp); err != nil {
		return "", err
	}
	return tmp, nil
}

func copyAuthoritative(src, dst string) error {
	for _, name := range []string{dbFile, dbFile + "-wal", dbFile + "-shm", manifestFile} {
		from := filepath.Join(src, name)
		if _, err := os.Stat(from); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if err := copyFile(from, filepath.Join(dst, name)); err != nil {
			return err
		}
	}
	files := filepath.Join(src, filesDir)
	if info, err := os.Stat(files); err == nil && info.IsDir() {
		if err := copyTree(files, filepath.Join(dst, filesDir)); err != nil {
			return err
		}
	} else if err != nil && !os.IsNotExist(err) {
		return err
	} else if err := os.MkdirAll(filepath.Join(dst, filesDir), 0o755); err != nil {
		return err
	}
	return nil
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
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

func verifyRelocatedCopy(src, dst string) error {
	srcCount, err := liveAssetCount(src)
	if err != nil {
		return fmt.Errorf("无法读取当前存储的资产数量：%w", err)
	}
	if err := checkCopiedIntegrity(dst); err != nil {
		return fmt.Errorf("搬家后的数据库未通过完整性检查：%w", err)
	}
	dstCount, err := liveAssetCount(dst)
	if err != nil {
		return fmt.Errorf("无法读取目标存储的资产数量：%w", err)
	}
	if srcCount != dstCount {
		return fmt.Errorf("搬家后资产数量不一致：当前 %d，目标 %d", srcCount, dstCount)
	}
	return verifyCopiedFiles(dst)
}

func checkCopiedIntegrity(root string) error {
	db, err := sql.Open("sqlite", filepath.Join(root, dbFile)+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("integrity_check: %s", result)
	}
	return nil
}

func liveAssetCount(root string) (int, error) {
	db, err := sql.Open("sqlite", filepath.Join(root, dbFile)+"?mode=ro")
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`SELECT COUNT(*) FROM assets WHERE deleted_at IS NULL`).Scan(&n)
	return n, err
}

func verifyCopiedFiles(root string) error {
	db, err := sql.Open("sqlite", filepath.Join(root, dbFile)+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT rel_path, file_size, content_hash FROM assets WHERE rel_path != ''`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var rel, hash string
		var size int64
		if err := rows.Scan(&rel, &size, &hash); err != nil {
			return err
		}
		abs, err := joinRoot(root, rel)
		if err != nil {
			return err
		}
		gotSize, gotHash, err := hashFile(abs)
		if err != nil {
			return fmt.Errorf("搬家后缺少文件 %s：%w", rel, err)
		}
		if gotSize != size {
			return fmt.Errorf("搬家后文件大小不一致：%s", rel)
		}
		if !strings.EqualFold(gotHash, hash) {
			return fmt.Errorf("搬家后文件校验失败：%s", rel)
		}
	}
	return rows.Err()
}

func hashFile(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	hasher := sha256.New()
	n, err := io.Copy(hasher, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(hasher.Sum(nil)), nil
}

func publishRelocate(tmp, dst string) error {
	if info, err := os.Stat(dst); err == nil {
		if !info.IsDir() {
			return wrap(ErrNotDir, dst, "请选择一个文件夹")
		}
		empty, emptyErr := dirEmpty(dst)
		if emptyErr != nil {
			return emptyErr
		}
		if !empty {
			return fmt.Errorf("目标文件夹不是空的：%s", dst)
		}
		if err := os.Remove(dst); err != nil {
			return fmt.Errorf("无法替换空的目标文件夹：%w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("无法完成存储位置切换：%w", err)
	}
	return nil
}

func dirWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".pinbox-write-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}

func isInside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	if rel == "." {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
