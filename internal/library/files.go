package library

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

type storedFile struct {
	RelPath      string
	OriginalName string
	Size         int64
	Hash         string
}

// StoreFile copies r into files/<asset-id>/ and returns the relative path.
func (l *Library) StoreFile(assetID, filename string, r io.Reader) (storedFile, error) {
	if l == nil || l.db == nil {
		return storedFile{}, ErrClosed
	}
	assetID = strings.TrimSpace(assetID)
	if assetID == "" {
		return storedFile{}, fmt.Errorf("缺少资产编号")
	}
	base := sanitizeFilename(filename)
	if base == "" {
		base = "asset"
	}
	rel := path.Join(filesDir, assetID, base)
	abs, err := joinRoot(l.root, rel)
	if err != nil {
		return storedFile{}, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return storedFile{}, err
	}
	f, err := os.OpenFile(abs, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return storedFile{}, err
	}
	defer f.Close()
	hasher := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hasher), r)
	if err != nil {
		_ = os.Remove(abs)
		_ = os.Remove(filepath.Dir(abs))
		return storedFile{}, err
	}
	return storedFile{
		RelPath:      rel,
		OriginalName: base,
		Size:         n,
		Hash:         hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSpace(name)
	if name == "." || name == ".." || name == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == '/' || r == '\\' || r == 0:
			b.WriteByte('_')
		case unicode.IsControl(r):
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func shortID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%d", os.Getpid())
	}
	return hex.EncodeToString(buf[:])
}
