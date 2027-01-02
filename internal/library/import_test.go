package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportImageVideoAndText(t *testing.T) {
	lib := newImportLib(t)
	src := t.TempDir()

	img := writeTemp(t, src, "shot.png", tinyPNG(t))
	vid := writeTemp(t, src, "clip.mp4", []byte("fake-mp4"))
	txt := writeTemp(t, src, "storyboard.txt", []byte("宣传片分镜\n第二行"))
	icon := writeTemp(t, src, "icon.png", tinyPNG(t))

	imageAsset, err := lib.ImportFile(img, ImportOptions{Tags: []Tag{{Name: "截图"}}})
	if err != nil {
		t.Fatal(err)
	}
	videoAsset, err := lib.ImportFile(vid, ImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	textAsset, err := lib.ImportFile(txt, ImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	iconAsset, err := lib.ImportFile(icon, ImportOptions{Kind: KindImage, Tags: []Tag{{Name: "图标"}, {Name: "设计"}}})
	if err != nil {
		t.Fatal(err)
	}

	if imageAsset.Kind != KindImage || videoAsset.Kind != KindVideo || textAsset.Kind != KindText || iconAsset.Kind != KindImage {
		t.Fatalf("kinds = %s %s %s %s", imageAsset.Kind, videoAsset.Kind, textAsset.Kind, iconAsset.Kind)
	}
	for _, a := range []Asset{imageAsset, videoAsset, textAsset, iconAsset} {
		if a.RelPath == "" || filepath.IsAbs(a.RelPath) || !strings.HasPrefix(a.RelPath, "files/"+a.ID+"/") {
			t.Fatalf("rel path = %q", a.RelPath)
		}
		if a.ContentHash == "" || a.FileSize == 0 || a.OriginalName == "" || a.MIME == "" {
			t.Fatalf("fingerprint missing: %+v", a)
		}
		abs, err := lib.AbsPath(a.RelPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(abs); err != nil {
			t.Fatalf("copied file missing: %v", err)
		}
	}
	if textAsset.Body != "宣传片分镜\n第二行" {
		t.Fatalf("text body = %q", textAsset.Body)
	}
	if imageAsset.Width != 2 || imageAsset.Height != 2 {
		t.Fatalf("image size = %dx%d", imageAsset.Width, imageAsset.Height)
	}
	if len(imageAsset.Tags) != 1 {
		t.Fatalf("tags = %+v", imageAsset)
	}

	got, err := lib.Search("宣传片分镜")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != textAsset.ID {
		t.Fatalf("FTS after import = %#v", got)
	}

	n, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Fatalf("count = %d", n)
	}
}

func TestImportUnsupportedLeavesLibraryUntouched(t *testing.T) {
	lib := newImportLib(t)
	kept, err := lib.CreateText(TextDraft{Title: "已有文本", Body: "原来的内容"})
	if err != nil {
		t.Fatal(err)
	}
	before, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}

	bad := writeTemp(t, t.TempDir(), "notes.pdf", []byte("%PDF"))
	_, err = lib.ImportFile(bad, ImportOptions{})
	if err == nil || !strings.Contains(err.Error(), "没有收进来") {
		t.Fatalf("unsupported error = %v", err)
	}

	after, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("count changed from %d to %d", before, after)
	}
	got, err := lib.GetAsset(kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "已有文本" {
		t.Fatalf("existing asset changed: %+v", got)
	}
	entries, err := os.ReadDir(lib.FilesDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unsupported import left files: %v", entries)
	}
}

func TestImportFailureIsAtomic(t *testing.T) {
	lib := newImportLib(t)
	src := writeTemp(t, t.TempDir(), "broken.txt", []byte{0xff, 0xfe, 0xfd})
	_, err := lib.ImportFile(src, ImportOptions{})
	if err == nil {
		t.Fatal("invalid utf-8 should fail")
	}
	n, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("failed import wrote %d records", n)
	}
	entries, err := os.ReadDir(lib.FilesDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed import left orphaned files: %v", entries)
	}
}

func TestCreateTextSnippetWithoutFile(t *testing.T) {
	lib := newImportLib(t)
	asset, err := lib.CreateText(TextDraft{
		Title:  "组件说明",
		Body:   "今日最高气温来自桌面组件。",
		Source: "晒否组件备注",
		Tags:   ParseTagList("组件，文案"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if asset.Kind != KindText || asset.RelPath != "" || asset.Source() != "晒否组件备注" {
		t.Fatalf("text snippet = %+v source=%q", asset, asset.Source())
	}
	if len(asset.Tags) != 2 {
		t.Fatalf("tags = %#v", asset.Tags)
	}
	got, err := lib.Search("今日最高")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("search snippet = %#v", got)
	}
}

func TestImportImageKindRejectsText(t *testing.T) {
	lib := newImportLib(t)
	txt := writeTemp(t, t.TempDir(), "note.txt", []byte("hello"))
	_, err := lib.ImportFile(txt, ImportOptions{Kind: KindImage})
	if err == nil || !strings.Contains(err.Error(), "不是图片") {
		t.Fatalf("image mismatch = %v", err)
	}
	n, _ := lib.Count()
	if n != 0 {
		t.Fatalf("count = %d", n)
	}
}

func newImportLib(t *testing.T) *Library {
	t.Helper()
	lib, err := Create(filepath.Join(t.TempDir(), "lib"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	return lib
}

func writeTemp(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
