package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestColumnCountBandsNeverOneOrFive(t *testing.T) {
	for w := float32(0); w <= 2400; w += 10 {
		cols := ColumnCount(w)
		if cols < MinColumns || cols > MaxColumns {
			t.Fatalf("width %.0f -> %d columns, want 2..4", w, cols)
		}
	}
	if ColumnCount(0) != 2 || ColumnCount(719) != 2 {
		t.Fatalf("narrow center width should stay at 2 columns")
	}
	if ColumnCount(720) != 3 || ColumnCount(1079) != 3 {
		t.Fatalf("typical center width should be 3 columns")
	}
	if ColumnCount(1080) != 4 || ColumnCount(2000) != 4 {
		t.Fatalf("wide center width should stay at 4 columns")
	}
}

func TestColumnCountUsesCenterPanelNotWindow(t *testing.T) {
	// Same window, inspector closed vs open: column count follows leftover
	// center width, not the raw window size.
	window := float32(1200)
	wide := CenterPanelWidth(window, false, DefaultInspectorWidth)
	narrow := CenterPanelWidth(window, true, DefaultInspectorWidth)
	if wide <= narrow {
		t.Fatalf("inspector should shrink center: closed=%.1f open=%.1f", wide, narrow)
	}
	if ColumnCount(wide) != 3 {
		t.Fatalf("1200-wide window without inspector: center %.1f -> %d, want 3", wide, ColumnCount(wide))
	}
	if ColumnCount(narrow) != 2 {
		t.Fatalf("1200-wide window with inspector: center %.1f -> %d, want 2", narrow, ColumnCount(narrow))
	}

	if got := ColumnCount(CenterPanelWidth(880, false, 0)); got != 2 {
		t.Fatalf("min window center -> %d, want 2", got)
	}
	if got := ColumnCount(CenterPanelWidth(1680, false, 0)); got != 4 {
		t.Fatalf("wide window center -> %d, want 4", got)
	}
}

func TestShortestColumnKeepsPortraitAndLandscapeApart(t *testing.T) {
	assets := []library.Asset{
		{ID: "p1", Title: "竖图甲", Kind: library.KindImage, Width: 600, Height: 1200},
		{ID: "l1", Title: "横图甲", Kind: library.KindImage, Width: 1600, Height: 900},
		{ID: "p2", Title: "竖图乙", Kind: library.KindDesign, Width: 800, Height: 1400},
		{ID: "l2", Title: "横图乙", Kind: library.KindVideo, Width: 1920, Height: 1080},
		{ID: "t1", Title: "提示词", Kind: library.KindPrompt, Body: "原文提示词"},
	}
	inner := InnerCanvasWidth(CenterPanelWidth(1200, false, 0))
	placed := LayoutMasonry(assets, inner, 3)
	if len(placed) != len(assets) {
		t.Fatalf("placed %d, want %d", len(placed), len(assets))
	}

	// First three cards occupy the three columns; the next landscape card
	// must land under the currently shortest column, not wait for a full row.
	if placed[0].Column != 0 || placed[1].Column != 1 || placed[2].Column != 2 {
		t.Fatalf("first row columns = %d %d %d", placed[0].Column, placed[1].Column, placed[2].Column)
	}
	shortest := 0
	for c := 1; c < 3; c++ {
		if placed[c].H < placed[shortest].H {
			shortest = c
		}
	}
	if placed[3].Column != shortest {
		t.Fatalf("fourth card went to column %d, shortest after first row is %d", placed[3].Column, shortest)
	}
	if placed[3].Y >= placed[0].H && placed[3].Y >= placed[1].H && placed[3].Y >= placed[2].H {
		t.Fatal("fourth card aligned to a full row instead of the shortest column")
	}

	for i := range placed {
		for j := i + 1; j < len(placed); j++ {
			if boxesOverlap(placed[i], placed[j]) {
				t.Fatalf("cards %d and %d overlap: %+v %+v", i, j, placed[i], placed[j])
			}
		}
		if placed[i].X < -0.01 || placed[i].X+placed[i].W > inner+0.5 {
			t.Fatalf("card %d overflows inner width %.1f: %+v", i, inner, placed[i])
		}
	}

	portrait := EstimateCardHeight(assets[0], ColumnWidth(inner, 3))
	landscape := EstimateCardHeight(assets[1], ColumnWidth(inner, 3))
	if portrait <= landscape {
		t.Fatalf("portrait height %.1f should exceed landscape %.1f", portrait, landscape)
	}
}

func TestWorkbenchColumnsFollowWindowAndInspector(t *testing.T) {
	root := seedMasonryLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	tt := myui.NewTester(View(sess), 880, 720)
	t.Cleanup(tt.Close)
	assertVisibleCards(t, tt, masonryTitles())
	if got := visibleColumnCount(t, tt, masonryTitles()); got != 2 {
		t.Fatalf("880-wide window columns = %d, want 2; texts=%q", got, tt.Texts())
	}
	assertNoOverlapOrOverflow(t, tt, masonryTitles(), 880)

	tt.Resize(1200, 780)
	if got := visibleColumnCount(t, tt, masonryTitles()); got != 3 {
		t.Fatalf("1200-wide window columns = %d, want 3", got)
	}
	assertNoOverlapOrOverflow(t, tt, masonryTitles(), 1200)

	tt.Resize(1680, 900)
	if got := visibleColumnCount(t, tt, masonryTitles()); got != 4 {
		t.Fatalf("1680-wide window columns = %d, want 4", got)
	}
	assertNoOverlapOrOverflow(t, tt, masonryTitles(), 1680)

	tt.Resize(1200, 780)
	InspectorOf(sess).Open.Set(true)
	tt.Frame()
	settleMotion(tt)
	if !tt.HasText("竖屏界面") {
		t.Fatalf("cards missing after inspector open, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("inspector-slot"); !ok {
		t.Fatal("inspector slot missing after open")
	}
	if got := visibleColumnCount(t, tt, masonryTitles()); got != 2 {
		t.Fatalf("inspector open at 1200 columns = %d, want 2", got)
	}
	assertNoOverlapOrOverflow(t, tt, masonryTitles(), 1200)

	InspectorOf(sess).Open.Set(false)
	tt.Frame()
	settleMotion(tt)
	if got := visibleColumnCount(t, tt, masonryTitles()); got != 3 {
		t.Fatalf("inspector closed at 1200 columns = %d, want 3", got)
	}
}

func TestFilteredSubsetKeepsActiveColumnCount(t *testing.T) {
	root := seedMasonryLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	all := sess.Assets.Get()
	if len(all) < 6 {
		t.Fatalf("seeded %d assets", len(all))
	}
	subset := []library.Asset{all[0], all[2], all[4], all[5]}
	sess.Assets.Set(subset)
	tt.Frame()
	settleMotion(tt)

	if tt.HasText(all[1].Title) {
		t.Fatalf("filtered-out card still visible: %s", all[1].Title)
	}
	titles := []string{subset[0].Title, subset[1].Title, subset[2].Title, subset[3].Title}
	assertVisibleCards(t, tt, titles)
	if got := visibleColumnCount(t, tt, titles); got != 3 {
		t.Fatalf("filtered subset columns = %d, want 3", got)
	}
	if !tt.HasText("4 条资产") {
		t.Fatalf("filtered count missing, texts=%q", tt.Texts())
	}
	assertNoOverlapOrOverflow(t, tt, titles, 1200)
}

func TestWaterfallLightAndDarkThemes(t *testing.T) {
	root := seedMasonryLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	light := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(light.Close)
	assertVisibleCards(t, light, masonryTitles())
	if light.Image() == nil {
		t.Fatal("light theme image is nil")
	}

	dark := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(dark.Close)
	dark.SetDark(true)
	assertVisibleCards(t, dark, masonryTitles())
	if dark.Image() == nil {
		t.Fatal("dark theme image is nil")
	}
	if got := visibleColumnCount(t, dark, masonryTitles()); got != 3 {
		t.Fatalf("dark theme columns = %d, want 3", got)
	}
}

func TestWaterfallScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := seedMasonryLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	shots := []struct {
		name          string
		w, h          float32
		dark          bool
		inspectorOpen bool
	}{
		{"waterfall-2col-light.png", 880, 720, false, false},
		{"waterfall-2col-dark.png", 880, 720, true, false},
		{"waterfall-3col-light.png", 1200, 780, false, false},
		{"waterfall-3col-dark.png", 1200, 780, true, false},
		{"waterfall-4col-light.png", 1680, 900, false, false},
		{"waterfall-4col-dark.png", 1680, 900, true, false},
		{"waterfall-inspector-light.png", 1200, 780, false, true},
		{"waterfall-inspector-dark.png", 1200, 780, true, true},
	}
	for _, shot := range shots {
		InspectorOf(sess).Open.Set(shot.inspectorOpen)
		saveShotSize(t, View(sess), filepath.Join(dir, shot.name), shot.dark, shot.w, shot.h)
	}
	InspectorOf(sess).Open.Set(false)
}

func masonryTitles() []string {
	return []string{"竖屏界面", "横屏官网", "应用图标", "桌面组件", "宣传片", "分镜稿", "背景提示词", "今日最高"}
}

func seedMasonryLibrary(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "瀑布库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	items := []library.Asset{
		{Kind: library.KindImage, Title: "竖屏界面", RelPath: "files/portrait.png", Width: 720, Height: 1440, Notes: "竖图"},
		{Kind: library.KindImage, Title: "横屏官网", RelPath: "files/landscape.png", Width: 1600, Height: 900},
		{Kind: library.KindDesign, Title: "应用图标", RelPath: "files/icon.png", Width: 1024, Height: 1024},
		{Kind: library.KindDesign, Title: "桌面组件", RelPath: "files/widget.png", Width: 800, Height: 800},
		{Kind: library.KindVideo, Title: "宣传片", RelPath: "files/promo.mp4", Width: 1920, Height: 1080},
		{Kind: library.KindText, Title: "分镜稿", Body: "第一镜：图标从深墨背景里升起。", Width: 1200, Height: 800},
		{Kind: library.KindPrompt, Title: "背景提示词", Body: "把图标背景改成暮光蓝，保留原来的高光。"},
		{Kind: library.KindPrompt, Title: "今日最高", Body: "组件标题写成今日最高，数字用等宽。"},
	}
	for _, item := range items {
		if item.RelPath != "" && (item.Kind == library.KindImage || item.Kind == library.KindDesign) {
			writePNG(t, filepath.Join(root, filepath.FromSlash(item.RelPath)), item.Width, item.Height, item.Title)
		}
		if _, err := lib.InsertAsset(item); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func writePNG(t *testing.T, path string, w, h int, seed string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	tone := uint8(80 + len(seed)*12)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: tone, G: uint8(x % 180), B: uint8(y % 180), A: 255})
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

func saveShotSize(t *testing.T, view func(), path string, dark bool, w, h float32) {
	t.Helper()
	tt := myui.NewTester(view, w, h)
	defer tt.Close()
	if dark {
		tt.SetDark(true)
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("tester image is nil")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertVisibleCards(t *testing.T, tt *myui.Tester, titles []string) {
	t.Helper()
	for _, title := range titles {
		if !tt.HasText(title) {
			t.Fatalf("missing card %q, texts=%q", title, tt.Texts())
		}
		if _, ok := tt.Find("card:" + title); !ok {
			t.Fatalf("missing card bounds for %q", title)
		}
	}
}

func visibleColumnCount(t *testing.T, tt *myui.Tester, titles []string) int {
	t.Helper()
	seen := map[int]bool{}
	for _, title := range titles {
		r, ok := tt.Find("card:" + title)
		if !ok {
			t.Fatalf("card %q has no bounds", title)
		}
		seen[int(r.X+0.5)] = true
	}
	return len(seen)
}

func assertNoOverlapOrOverflow(t *testing.T, tt *myui.Tester, titles []string, windowW float32) {
	t.Helper()
	type box struct {
		title      string
		x, y, w, h float32
	}
	boxes := make([]box, 0, len(titles))
	for _, title := range titles {
		r, ok := tt.Find("card:" + title)
		if !ok {
			t.Fatalf("card %q has no bounds", title)
		}
		if r.W <= 8 || r.H <= 8 {
			t.Fatalf("card %q collapsed: %+v", title, r)
		}
		if r.X < -1 || r.X+r.W > windowW+1 {
			t.Fatalf("card %q overflows window %.0f: x=%.1f w=%.1f", title, windowW, r.X, r.W)
		}
		boxes = append(boxes, box{title, r.X, r.Y, r.W, r.H})
	}
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			if a.x < b.x+b.w-1 && a.x+a.w > b.x+1 && a.y < b.y+b.h-1 && a.y+a.h > b.y+1 {
				t.Fatalf("cards %q and %q overlap", a.title, b.title)
			}
		}
	}
}

func boxesOverlap(a, b MasonryItem) bool {
	return a.X < b.X+b.W-0.01 && a.X+a.W > b.X+0.01 && a.Y < b.Y+b.H-0.01 && a.Y+a.H > b.Y+0.01
}
