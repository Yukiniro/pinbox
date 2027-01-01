package library

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableCopyKeepsMetadataAndRelativeFiles(t *testing.T) {
	src := filepath.Join(t.TempDir(), "source-lib")
	lib, err := Create(src)
	if err != nil {
		t.Fatal(err)
	}

	pngBytes := tinyPNG(t)
	rel, err := lib.StoreFile("saifo-icon.png", bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(rel) || strings.Contains(rel, src) {
		t.Fatalf("stored path %q is not relative", rel)
	}
	if !strings.HasPrefix(rel, "files/") {
		t.Fatalf("stored path %q, want files/ prefix", rel)
	}

	inserted, err := lib.InsertAsset(Asset{
		Kind:      KindDesign,
		Title:     "Saifo App 图标",
		Notes:     "真实测试资产",
		RelPath:   rel,
		SpaceName: "品牌",
		Tags:      []Tag{{Name: "图标"}, {Name: "Saifo"}},
		MIME:      "image/png",
		Width:     2,
		Height:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	assertNoAbsolutePaths(t, src)

	dst := filepath.Join(t.TempDir(), "copied-lib")
	if err := copyDir(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}

	moved, err := Open(dst)
	if err != nil {
		t.Fatalf("open copied library: %v", err)
	}
	t.Cleanup(func() { _ = moved.Close() })

	got, err := moved.GetAsset(inserted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Saifo App 图标" || got.Notes != "真实测试资产" || got.SpaceName != "品牌" {
		t.Fatalf("copied metadata = %+v", got)
	}
	if got.RelPath != rel {
		t.Fatalf("rel path = %q, want %q", got.RelPath, rel)
	}
	if len(got.Tags) != 2 {
		t.Fatalf("tags = %#v", got.Tags)
	}
	abs, err := moved.AbsPath(got.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(abs, dst) {
		t.Fatalf("resolved path %q not under copied root %q", abs, dst)
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		t.Fatalf("open copied file: %v", err)
	}
	if !bytes.Equal(data, pngBytes) {
		t.Fatal("copied file bytes changed")
	}
}

func TestInsertRejectsAbsoluteRelPath(t *testing.T) {
	lib, err := Create(filepath.Join(t.TempDir(), "lib"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	_, err = lib.InsertAsset(Asset{
		Kind:    KindImage,
		Title:   "bad",
		RelPath: filepath.Join(lib.Root(), "files", "x.png"),
	})
	if err == nil || !strings.Contains(err.Error(), "相对路径") {
		t.Fatalf("absolute path error = %v", err)
	}
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 20, G: 20, B: 24, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func copyDir(src, dst string) error {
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
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func assertNoAbsolutePaths(t *testing.T, root string) {
	t.Helper()
	lib, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	assets, err := lib.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assets {
		if a.RelPath == "" {
			continue
		}
		if filepath.IsAbs(a.RelPath) || strings.Contains(a.RelPath, root) {
			t.Fatalf("asset %s stored absolute path %q", a.ID, a.RelPath)
		}
	}
}
