package library

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

// StoreFile copies r into files/ and returns the relative path to persist.
// The original name is sanitized; collisions get a short suffix.
func (l *Library) StoreFile(filename string, r io.Reader) (string, error) {
	if l == nil || l.db == nil {
		return "", ErrClosed
	}
	base := sanitizeFilename(filename)
	if base == "" {
		base = "asset"
	}
	rel := path.Join(filesDir, base)
	abs, err := joinRoot(l.root, rel)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err == nil {
		ext := path.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		rel = path.Join(filesDir, stem+"-"+shortID()[:8]+ext)
		abs, err = joinRoot(l.root, rel)
		if err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(abs, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		_ = os.Remove(abs)
		return "", err
	}
	return rel, nil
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
