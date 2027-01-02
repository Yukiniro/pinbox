package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelocateCopiesAuthoritativeDataAndKeepsSource(t *testing.T) {
	src := filepath.Join(t.TempDir(), "source-store")
	lib, err := Create(src)
	if err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(t.TempDir(), "icon.png")
	if err := os.WriteFile(img, []byte("png-bytes-for-relocate"), 0o644); err != nil {
		t.Fatal(err)
	}
	asset, err := lib.ImportFile(img, ImportOptions{Title: "搬家图标"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.CreatePrompt(PromptDraft{
		Title: "搬家提示词",
		Body:  "把 {{产品名}} 收进 Pinbox。",
		Tags:  []Tag{{Name: "提示词"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, cacheDir, thumbsDir, "skip-me"), []byte("cache"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(t.TempDir(), "moved-store")
	if err := Relocate(src, dst); err != nil {
		t.Fatalf("Relocate: %v", err)
	}

	if _, err := os.Stat(src); err != nil {
		t.Fatalf("source storage was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, cacheDir, thumbsDir, "skip-me")); !os.IsNotExist(err) {
		t.Fatal("relocate copied cache/")
	}
	if _, err := os.Stat(filepath.Join(dst, manifestFile)); err != nil {
		t.Fatalf("manifest.json missing after relocate: %v", err)
	}

	moved, err := Open(dst)
	if err != nil {
		t.Fatalf("open relocated storage: %v", err)
	}
	t.Cleanup(func() { _ = moved.Close() })

	n, err := moved.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("relocated count = %d, want 2", n)
	}
	got, err := moved.GetAsset(asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ContentHash != asset.ContentHash || got.FileSize != asset.FileSize {
		t.Fatalf("relocated file metadata = %#v, want hash %s size %d", got, asset.ContentHash, asset.FileSize)
	}
	abs, err := moved.AbsPath(got.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("relocated file missing: %v", err)
	}

	original, err := Open(src)
	if err != nil {
		t.Fatalf("source storage no longer opens: %v", err)
	}
	t.Cleanup(func() { _ = original.Close() })
	srcCount, err := original.Count()
	if err != nil {
		t.Fatal(err)
	}
	if srcCount != 2 {
		t.Fatalf("source count after relocate = %d", srcCount)
	}
}

func TestRelocateRejectsNonEmptyAndSubdirectoryDestinations(t *testing.T) {
	src := filepath.Join(t.TempDir(), "source-store")
	lib, err := Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	occupied := t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "keep.txt"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Relocate(src, occupied); err == nil || !strings.Contains(err.Error(), "不是空的") {
		t.Fatalf("non-empty dest error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(occupied, "keep.txt")); err != nil {
		t.Fatal("rejected relocate touched the destination files")
	}

	nested := filepath.Join(src, "nested-copy")
	if err := Relocate(src, nested); err == nil || !strings.Contains(err.Error(), "子目录") {
		t.Fatalf("subdirectory dest error = %v", err)
	}
	if _, err := os.Stat(nested); !os.IsNotExist(err) {
		t.Fatal("subdirectory relocate created a nested folder")
	}

	if err := Relocate(src, src); err == nil || !strings.Contains(err.Error(), "相同") {
		t.Fatalf("same dest error = %v", err)
	}
}

func TestRelocateRollsBackWhenVerificationFails(t *testing.T) {
	src := filepath.Join(t.TempDir(), "source-store")
	lib, err := Create(src)
	if err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(t.TempDir(), "photo.png")
	if err := os.WriteFile(img, []byte("original-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.ImportFile(img, ImportOptions{Title: "回滚图"}); err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	relocateAfterCopy = func(tmpDir string) error {
		return os.WriteFile(filepath.Join(tmpDir, dbFile), []byte("not a database"), 0o644)
	}
	t.Cleanup(func() { relocateAfterCopy = nil })

	dst := filepath.Join(t.TempDir(), "broken-dest")
	if err := Relocate(src, dst); err == nil {
		t.Fatal("expected relocate verification to fail")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("failed relocate left the destination behind")
	}
	tmp := filepath.Join(filepath.Dir(dst), "."+filepath.Base(dst)+".pinbox-relocate")
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatal("failed relocate left the temporary directory behind")
	}

	original, err := Open(src)
	if err != nil {
		t.Fatalf("source storage unusable after rollback: %v", err)
	}
	t.Cleanup(func() { _ = original.Close() })
	n, err := original.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("source count after rollback = %d", n)
	}
}
