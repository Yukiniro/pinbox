package library

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNormalizeHexAndDominantColors(t *testing.T) {
	if got := NormalizeHex(" #aabbcc "); got != "#AABBCC" {
		t.Fatalf("NormalizeHex = %q", got)
	}
	if NormalizeHex("red") != "" || NormalizeHex("#abc") != "" {
		t.Fatal("invalid hex should be empty")
	}

	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if x < 28 {
				img.Set(x, y, color.RGBA{R: 0x22, G: 0x44, B: 0xAA, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 0xEE, G: 0xCC, B: 0x33, A: 255})
			}
		}
	}
	colors := DominantColorsFromImage(img, 5)
	if len(colors) < 2 {
		t.Fatalf("colors = %#v", colors)
	}
	if colors[0] != "#2244AA" {
		t.Fatalf("dominant = %q, want #2244AA from %#v", colors[0], colors)
	}
	foundGold := false
	for _, c := range colors {
		if c == "#EECC33" {
			foundGold = true
		}
		if NormalizeHex(c) != c {
			t.Fatalf("color %q is not normalized", c)
		}
	}
	if !foundGold {
		t.Fatalf("missing second color in %#v", colors)
	}
}

func TestImportPersistsImageColorsForSidebarFilter(t *testing.T) {
	lib := newImportLib(t)
	src := filepath.Join(t.TempDir(), "palette.png")
	writeSolidPNG(t, src, 32, 24, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 255})

	asset, err := lib.ImportFile(src, ImportOptions{Kind: KindImage, Tags: []Tag{{Name: "截图"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(asset.DominantColors) == 0 {
		t.Fatal("imported image has no dominant colors")
	}
	if asset.DominantColors[0] != "#112233" {
		t.Fatalf("dominant = %#v", asset.DominantColors)
	}

	matched, err := lib.FilterAssets(Filter{Color: "#112233"})
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) != 1 || matched[0].ID != asset.ID {
		t.Fatalf("color filter = %#v", matched)
	}

	facets, err := lib.FacetCounts(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range facets.Colors {
		if item.Value == "#112233" && item.Count == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("sidebar colors = %#v", facets.Colors)
	}
}

func TestEnsureVisualsBackfillsMissingColors(t *testing.T) {
	lib := newImportLib(t)
	rel := "files/later.png"
	writeSolidPNG(t, filepath.Join(lib.Root(), filepath.FromSlash(rel)), 20, 20, color.RGBA{R: 0xAA, G: 0xBB, B: 0xCC, A: 255})
	inserted, err := lib.InsertAsset(Asset{
		Kind:    KindDesign,
		Title:   "后补颜色",
		RelPath: rel,
		Width:   20,
		Height:  20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(inserted.DominantColors) != 0 {
		t.Fatalf("seeded colors = %#v", inserted.DominantColors)
	}
	got, err := lib.EnsureVisuals(inserted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.DominantColors) == 0 || got.DominantColors[0] != "#AABBCC" {
		t.Fatalf("backfilled colors = %#v", got.DominantColors)
	}
	matched, err := lib.FilterAssets(Filter{Color: got.DominantColors[0]})
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) != 1 {
		t.Fatalf("filter after backfill = %#v", matched)
	}
}

func TestExtractVideoColorsWhenPlayable(t *testing.T) {
	path := writeTestMP4(t, color.RGBA{R: 0xCC, G: 0x33, B: 0x44, A: 255})
	colors, err := ExtractVideoColors(path)
	if err != nil {
		t.Skipf("video reader unavailable: %v", err)
	}
	if len(colors) == 0 {
		t.Fatal("video frame produced no colors")
	}
	if NormalizeHex(colors[0]) != colors[0] {
		t.Fatalf("video color %q", colors[0])
	}
}

func writeSolidPNG(t *testing.T, path string, w, h int, c color.RGBA) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeTestMP4(t *testing.T, c color.RGBA) string {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is required to write a test mp4")
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	hex := NormalizeHex(colorHex(c))
	cmd := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i",
		"color=c=0x"+hex[1:]+":s=160x90:d=1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-t", "1", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v\n%s", err, out)
	}
	return path
}

func colorHex(c color.RGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}
