package library

import (
	"path"
	"path/filepath"
	"strings"
)

const filesDir = "files"

// NormalizeRelPath stores paths with forward slashes and rejects anything
// that would not survive copying the library folder to another machine.
func NormalizeRelPath(rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", nil
	}
	if filepath.IsAbs(rel) || path.IsAbs(rel) || strings.Contains(rel, ":") {
		return "", wrap(ErrAbsPath, rel, "请只保存 files/ 下的相对路径")
	}
	cleaned := path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", wrap(ErrPathEscape, rel, "")
	}
	if cleaned != filesDir && !strings.HasPrefix(cleaned, filesDir+"/") {
		return "", wrap(ErrPathEscape, rel, "文件必须放在 files/ 目录中")
	}
	return cleaned, nil
}

func joinRoot(root, rel string) (string, error) {
	norm, err := NormalizeRelPath(rel)
	if err != nil {
		return "", err
	}
	if norm == "" {
		return "", wrap(ErrPathEscape, rel, "缺少相对路径")
	}
	abs := filepath.Join(root, filepath.FromSlash(norm))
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
		return "", wrap(ErrPathEscape, rel, "")
	}
	return abs, nil
}
