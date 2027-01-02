package library

import (
	"image/color"
	"path/filepath"
	"testing"
)

func TestProbeImageAndUpdateNotesTags(t *testing.T) {
	lib := newImportLib(t)
	src := filepath.Join(t.TempDir(), "shot.png")
	writeSolidPNG(t, src, 48, 32, color.RGBA{R: 10, G: 20, B: 30, A: 255})

	w, h, err := ProbeImage(src)
	if err != nil {
		t.Fatal(err)
	}
	if w != 48 || h != 32 {
		t.Fatalf("probe = %dx%d", w, h)
	}

	asset, err := lib.ImportFile(src, ImportOptions{
		SpaceName: "官网",
		Tags:      []Tag{{Name: "旧标签"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if asset.Width != 48 || asset.Height != 32 {
		t.Fatalf("imported size = %dx%d", asset.Width, asset.Height)
	}

	updated, err := lib.UpdateNotes(asset.ID, "右侧备注")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Notes != "右侧备注" {
		t.Fatalf("notes = %q", updated.Notes)
	}
	found, err := lib.Search("右侧备注")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("notes FTS = %#v", found)
	}

	tagged, err := lib.AddTag(asset.ID, "新标签")
	if err != nil {
		t.Fatal(err)
	}
	if !assetHasTag(tagged, "新标签") || !assetHasTag(tagged, "旧标签") {
		t.Fatalf("tags after add = %#v", tagged.Tags)
	}
	found, err = lib.Search("新标签")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("tag FTS = %#v", found)
	}

	trimmed, err := lib.RemoveTag(asset.ID, "旧标签")
	if err != nil {
		t.Fatal(err)
	}
	if assetHasTag(trimmed, "旧标签") || !assetHasTag(trimmed, "新标签") {
		t.Fatalf("tags after remove = %#v", trimmed.Tags)
	}

	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(lib.Root())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	got, err := reopened.GetAsset(asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Notes != "右侧备注" || assetHasTag(got, "旧标签") || !assetHasTag(got, "新标签") {
		t.Fatalf("reopened asset = %+v", got)
	}
}

func TestProbeVideoMetadataOnImport(t *testing.T) {
	path := writeTestMP4(t, color.RGBA{R: 0x22, G: 0x44, B: 0xAA, A: 255})
	w, h, dur, err := ProbeVideo(path)
	if err != nil {
		t.Skipf("video reader unavailable: %v", err)
	}
	if w != 160 || h != 90 {
		t.Fatalf("video size = %dx%d", w, h)
	}
	if dur < 800 || dur > 1500 {
		t.Fatalf("duration_ms = %d", dur)
	}
	if FormatDurationMS(dur) == "" || FormatDimensions(w, h) != "160×90" {
		t.Fatalf("format duration=%q dim=%q", FormatDurationMS(dur), FormatDimensions(w, h))
	}

	lib := newImportLib(t)
	asset, err := lib.ImportFile(path, ImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if asset.Kind != KindVideo {
		t.Fatalf("kind = %s", asset.Kind)
	}
	if asset.Width != 160 || asset.Height != 90 || asset.DurationMS == 0 {
		t.Fatalf("imported video meta = %dx%d %dms", asset.Width, asset.Height, asset.DurationMS)
	}
}

func TestFakeVideoImportStillSucceeds(t *testing.T) {
	lib := newImportLib(t)
	src := writeTemp(t, t.TempDir(), "broken.mp4", []byte("fake-mp4"))
	asset, err := lib.ImportFile(src, ImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if asset.Kind != KindVideo || asset.RelPath == "" {
		t.Fatalf("fake video = %+v", asset)
	}
}
