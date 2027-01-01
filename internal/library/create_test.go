package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateEmptyLibraryHasNoSampleAssets(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "empty-lib")
	lib, err := Create(dir)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	if _, err := os.Stat(filepath.Join(dir, "library.db")); err != nil {
		t.Fatalf("library.db missing: %v", err)
	}
	if info, err := os.Stat(filepath.Join(dir, "files")); err != nil || !info.IsDir() {
		t.Fatalf("files/ missing: %v", err)
	}
	n, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("new library count = %d, want 0", n)
	}
	assets, err := lib.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 0 {
		t.Fatalf("new library assets = %#v, want none", assets)
	}
	for _, fake := range []string{"日落", "森林", "sunset", "forest", "示例"} {
		got, err := lib.Search(fake)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("empty library matched fake query %q: %#v", fake, got)
		}
	}
}

func TestCreateRejectsNonEmptyFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Create(dir)
	if err == nil {
		t.Fatal("expected error for non-empty folder")
	}
	if !strings.Contains(err.Error(), "不是空文件夹") {
		t.Fatalf("error = %q, want Chinese empty-folder hint", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "notes.txt")); statErr != nil {
		t.Fatal("Create must not destroy existing files")
	}
}

func TestOpenRejectsMissingAndInvalidFolders(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")
	_, err := Open(missing)
	if err == nil || !strings.Contains(err.Error(), "找不到资料库文件夹") {
		t.Fatalf("missing folder error = %v", err)
	}

	plain := t.TempDir()
	_, err = Open(plain)
	if err == nil || !strings.Contains(err.Error(), "不是 Pinbox 资料库") {
		t.Fatalf("plain folder error = %v", err)
	}

	corrupt := t.TempDir()
	if err := os.WriteFile(filepath.Join(corrupt, "library.db"), []byte("not a database"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = Open(corrupt)
	if err == nil || !strings.Contains(err.Error(), "损坏") {
		t.Fatalf("corrupt db error = %v", err)
	}
}

func TestOpenDoesNotCreateLibrary(t *testing.T) {
	dir := t.TempDir()
	_, err := Open(dir)
	if err == nil {
		t.Fatal("Open must not create a library")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "library.db")); !os.IsNotExist(statErr) {
		t.Fatal("Open wrote library.db into an invalid folder")
	}
}
