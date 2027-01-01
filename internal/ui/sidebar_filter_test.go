package ui

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestSidebarTypeSpaceTagColorIntersection(t *testing.T) {
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if !tt.HasText("全部资产") || !tt.HasText("4 条") {
		t.Fatalf("missing scope summary, texts=%q", tt.Texts())
	}
	if err := tt.Click("视频"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("中文宣传片") {
		t.Fatalf("video missing after type filter, texts=%q", tt.Texts())
	}
	if tt.HasText("晒否官网首页") || tt.HasText("Saifo App 图标") {
		t.Fatalf("type filter kept other kinds, texts=%q", tt.Texts())
	}

	if err := tt.Click("官网"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("宣传"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("中文宣传片") {
		t.Fatalf("intersection lost the matching video, texts=%q", tt.Texts())
	}
	if sess.Kind.Peek() != string(library.KindVideo) || sess.Space.Peek() != "官网" || sess.Tag.Peek() != "宣传" {
		t.Fatalf("filter state = kind %q space %q tag %q", sess.Kind.Peek(), sess.Space.Peek(), sess.Tag.Peek())
	}

	if err := tt.Click("#445566"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("中文宣传片") || len(sess.Assets.Get()) != 1 {
		t.Fatalf("color intersection = %#v texts=%q", sess.Assets.Get(), tt.Texts())
	}
}

func TestClearFiltersRestoresAllAssets(t *testing.T) {
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("#112233"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("中文宣传片") {
		t.Fatalf("filters did not hide video, texts=%q", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("中文宣传片") || !tt.HasText("晒否官网首页") || !tt.HasText("Saifo App 图标") {
		t.Fatalf("clear filters did not restore library, texts=%q", tt.Texts())
	}
	if sess.HasFilter.Peek() {
		t.Fatal("filters still active after clear")
	}
}

func TestLiveChineseAndEnglishSearch(t *testing.T) {
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("晒")
	tt.Type("否")
	if sess.Query.Peek() != "晒否" {
		t.Fatalf("live query = %q", sess.Query.Peek())
	}
	if !tt.HasText("晒否官网首页") {
		t.Fatalf("Chinese live search missed asset, texts=%q", tt.Texts())
	}
	if tt.HasText("Icon background prompt") {
		t.Fatalf("Chinese search kept unrelated prompt, texts=%q", tt.Texts())
	}

	sess.ClearFilters()
	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("saifo")
	if !tt.HasText("Icon background prompt") {
		t.Fatalf("English live search missed prompt, texts=%q", tt.Texts())
	}
}

func TestNoMatchShowsChineseEmptyState(t *testing.T) {
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("没有这个词xyz")
	if !tt.HasText("没有匹配的资产") {
		t.Fatalf("missing no-match copy, texts=%q", tt.Texts())
	}
	if tt.HasText("这个资料库还是空的") {
		t.Fatal("no-match used the empty-library message")
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("晒否官网首页") {
		t.Fatalf("clear from no-match failed, texts=%q", tt.Texts())
	}
}

func TestCompactSidebarAt780DoesNotClipTagRows(t *testing.T) {
	root := seedManyTagLibrary(t, 18)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	view, ok := tt.Find("侧栏筛选")
	if !ok || view.H < 24 {
		t.Fatalf("sidebar scroll missing: %+v ok=%v", view, ok)
	}
	full, ok := tt.Find("全部")
	if !ok || full.H < 20 {
		t.Fatalf("type row missing or too small: %+v ok=%v texts=%q", full, ok, tt.Texts())
	}

	visible := 0
	var lastVisible string
	for i := 1; i <= 18; i++ {
		label := fmt.Sprintf("标签%02d", i)
		r, found := tt.Find(label)
		if !found {
			continue
		}
		top := r.Y
		if view.Y > top {
			top = view.Y
		}
		bottom := r.Y + r.H
		if view.Y+view.H < bottom {
			bottom = view.Y + view.H
		}
		vis := bottom - top
		if vis <= 0.75 {
			continue
		}
		visible++
		lastVisible = label
		if vis+0.75 < r.H {
			t.Fatalf("tag row %q half-clipped: visible=%.2f full=%.2f row=%+v view=%+v", label, vis, r.H, r, view)
		}
		if r.Y+r.H > 780+0.75 && vis+0.75 < r.H {
			t.Fatalf("tag row %q extends past window: %+v", label, r)
		}
	}
	if visible == 0 {
		t.Fatalf("no tag rows visible at 780px, texts=%q", tt.Texts())
	}
	if lastVisible == "" {
		t.Fatal("no fully visible tag row")
	}
	if err := tt.Click(lastVisible); err != nil {
		t.Fatalf("lowest visible tag %q not clickable: %v", lastVisible, err)
	}
}

func TestFilterSearchLightAndDark(t *testing.T) {
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	light := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(light.Close)
	if !light.HasText("类型") || !light.HasText("颜色") || !light.HasText("搜索资产") {
		t.Fatalf("light sidebar incomplete, texts=%q", light.Texts())
	}

	darkSess, _ := newTestSession(t, nil)
	if err := darkSess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	dark := myui.NewTester(View(darkSess), 1200, 780)
	t.Cleanup(dark.Close)
	dark.SetDark(true)
	if !dark.HasText("类型") || !dark.HasText("全部资产") {
		t.Fatalf("dark workbench incomplete, texts=%q", dark.Texts())
	}
}

func TestFilterSearchScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	saveShotSize(t, View(sess), filepath.Join(dir, "filter-search-light.png"), false, 1200, 780)
	saveShotSize(t, View(sess), filepath.Join(dir, "filter-search-dark.png"), true, 1200, 780)

	tall := seedManyTagLibrary(t, 18)
	compactSess, _ := newTestSession(t, nil)
	if err := compactSess.OpenAt(tall); err != nil {
		t.Fatal(err)
	}
	saveShotSize(t, View(compactSess), filepath.Join(dir, "filter-search-780.png"), false, 1100, 780)
}

func seedFilterUILibrary(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "筛选库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	assets := []library.Asset{
		{Kind: library.KindImage, Title: "晒否官网首页", Body: "晒否界面截图", SpaceName: "官网", Tags: []library.Tag{{Name: "截图"}}, DominantColors: []string{"#112233"}},
		{Kind: library.KindVideo, Title: "中文宣传片", Body: "宣传片分镜说明", SpaceName: "官网", Tags: []library.Tag{{Name: "宣传"}}, DominantColors: []string{"#445566"}},
		{Kind: library.KindPrompt, Title: "Icon background prompt", Body: "saifo icon background, keep the original wording", Tags: []library.Tag{{Name: "prompt"}}, DominantColors: []string{"#112233"}},
		{Kind: library.KindDesign, Title: "Saifo App 图标", SpaceName: "品牌", Tags: []library.Tag{{Name: "图标"}}, DominantColors: []string{"#AABBCC"}},
	}
	for _, a := range assets {
		if _, err := lib.InsertAsset(a); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func seedManyTagLibrary(t *testing.T, n int) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "多标签库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		if _, err := lib.InsertAsset(library.Asset{
			Kind:           library.KindImage,
			Title:          fmt.Sprintf("资产%02d", i),
			SpaceName:      "验收",
			Tags:           []library.Tag{{Name: fmt.Sprintf("标签%02d", i)}},
			DominantColors: []string{"#112233"},
		}); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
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
