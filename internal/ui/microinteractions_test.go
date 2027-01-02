package ui

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func TestCopyHexShowsToastAndKeepsClipboard(t *testing.T) {
	root := seedCopyColorLibrary(t, "#004BE2")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:主色样本"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("swatch:#004BE2"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "#004BE2" {
		t.Fatalf("clipboard = %q, want #004BE2", got)
	}
	if !tt.HasText("已复制 #004BE2") {
		t.Fatalf("missing copy toast, texts=%q", tt.Texts())
	}
}

func TestCopyPromptButtonAndShortcutShowToast(t *testing.T) {
	root := seedPromptLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:组件今日最高提示词"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("复制全文"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Keep the original Saifo widget title." {
		t.Fatalf("copy button clipboard = %q", got)
	}
	if !tt.HasText("已复制提示词全文") {
		t.Fatalf("missing prompt toast, texts=%q", tt.Texts())
	}

	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("")
	tt.Key(myui.Cmd|myui.Shift, myui.KeyC)
	if got := tt.Clipboard(); got != "Keep the original Saifo widget title." {
		t.Fatalf("shortcut clipboard = %q", got)
	}
	if !tt.HasText("已复制提示词全文") {
		t.Fatalf("shortcut did not refresh the toast, texts=%q", tt.Texts())
	}
}

func TestCopyToastAutoDismissesWithoutBlocking(t *testing.T) {
	root := seedCopyColorLibrary(t, "#004BE2")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:主色样本"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("swatch:#004BE2"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已复制 #004BE2") {
		t.Fatalf("toast missing before dismiss, texts=%q", tt.Texts())
	}

	if err := tt.Click("card:另一张卡片"); err != nil {
		t.Fatal(err)
	}
	if sess.InspectorAsset.Peek().Title != "另一张卡片" {
		t.Fatalf("toast blocked the next card click, title=%q", sess.InspectorAsset.Peek().Title)
	}

	tt.Key(myui.Cmd, myui.KeyF)
	if !tt.Focused("搜索资产") {
		t.Fatal("toast blocked Cmd/Ctrl+F")
	}

	tt.Advance(2 * time.Second)
	if tt.HasText("已复制 #004BE2") {
		t.Fatalf("toast stayed after auto-dismiss, texts=%q", tt.Texts())
	}
}

func TestCopyToastHonorsReducedMotion(t *testing.T) {
	root := seedCopyColorLibrary(t, "#004BE2")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)
	tt.SetReduceMotion(true)

	if err := tt.Click("card:主色样本"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("swatch:#004BE2"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已复制 #004BE2") {
		t.Fatalf("reduced motion hid the toast, texts=%q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("已复制 #004BE2") {
		t.Fatalf("reduced motion left the toast on screen, texts=%q", tt.Texts())
	}
}

func TestHoverPressAndSelectionStaySoftGray(t *testing.T) {
	if theme.LightSelect != "#E4E4E7" || theme.DarkSelect != "#2A2A30" {
		t.Fatal("selection tokens drifted from soft gray")
	}
	root := seedLibrary(t, "微交互库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	assertHoverChanges(t, tt, "card:Saifo App 图标")
	assertPressChanges(t, tt, "全部")
	assertHoverChanges(t, tt, "设置")

	if err := tt.Click("设计资产"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	assertSampleNear(t, tt, "设计资产", theme.LightSelect, 18)

	if err := tt.Click("card:Saifo App 图标"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	assertSampleNear(t, tt, "card:Saifo App 图标", theme.LightSelect, 18)
}

func TestHoverPressAndSelectionStaySoftGrayDark(t *testing.T) {
	root := seedLibrary(t, "暗色微交互库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	sess.ChooseTheme(config.ThemeDark)
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	assertHoverChanges(t, tt, "card:Saifo App 图标")
	assertHoverChanges(t, tt, "全部")
	assertHoverChanges(t, tt, "设置")

	if err := tt.Click("设计资产"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	assertSampleNear(t, tt, "设计资产", theme.DarkSelect, 18)
}

func TestFilterCountsUpdateWithoutLosingRows(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasText("全部资产 · 5 条") || !tt.HasText("5 条资产") {
		t.Fatalf("missing initial counts, texts=%q", tt.Texts())
	}
	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("图片 · 1 条") || !tt.HasText("1 条资产") {
		t.Fatalf("filter counts did not settle, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("全部") || !tt.HasExactText("图片") {
		t.Fatalf("count update dropped nav rows, texts=%q", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("全部资产 · 5 条") || !tt.HasText("5 条资产") {
		t.Fatalf("cleared counts did not settle, texts=%q", tt.Texts())
	}
}

func TestMicrointeractionScreenshots(t *testing.T) {
	dir := screenshotDir(t)
	root := seedCopyColorLibrary(t, "#004BE2")
	promptRoot := seedPromptLibrary(t)

	saveWorkbenchShot(t, root, dir, "micro-workbench-light.png", false, "")
	saveWorkbenchShot(t, root, dir, "micro-workbench-dark.png", true, "")
	saveWorkbenchShot(t, root, dir, "micro-toast-hex-light.png", false, "hex")
	saveWorkbenchShot(t, root, dir, "micro-toast-hex-dark.png", true, "hex")
	saveWorkbenchShot(t, promptRoot, dir, "micro-toast-prompt-light.png", false, "prompt")
	saveWorkbenchShot(t, promptRoot, dir, "micro-toast-prompt-dark.png", true, "prompt")
}

func seedCopyColorLibrary(t *testing.T, hex string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "主色库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.InsertAsset(library.Asset{
		Kind:           library.KindDesign,
		Title:          "主色样本",
		DominantColors: []string{hex},
	}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if _, err := lib.InsertAsset(library.Asset{
		Kind:  library.KindDesign,
		Title: "另一张卡片",
	}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func screenshotDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func saveWorkbenchShot(t *testing.T, root, dir, name string, dark bool, toast string) {
	t.Helper()
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	if dark {
		sess.ChooseTheme(config.ThemeDark)
	} else {
		sess.ChooseTheme(config.ThemeLight)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	defer tt.Close()
	switch toast {
	case "hex":
		if err := tt.Click("card:主色样本"); err != nil {
			t.Fatal(err)
		}
		settleMotion(tt)
		if err := tt.Click("swatch:#004BE2"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("已复制 #004BE2") {
			t.Fatalf("screenshot missing hex toast, texts=%q", tt.Texts())
		}
		tt.Advance(200 * time.Millisecond)
	case "prompt":
		if err := tt.Click("card:组件今日最高提示词"); err != nil {
			t.Fatal(err)
		}
		settleMotion(tt)
		if err := tt.Click("复制全文"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("已复制提示词全文") {
			t.Fatalf("screenshot missing prompt toast, texts=%q", tt.Texts())
		}
		tt.Advance(200 * time.Millisecond)
	}
	path := filepath.Join(dir, name)
	writeShot(t, tt, path)
	copyShotToStores(t, path, name)
}

func writeShot(t *testing.T, tt *myui.Tester, path string) {
	t.Helper()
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

func copyShotToStores(t *testing.T, src, name string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"/cursor/stores/agent/artifacts", "/opt/cursor/artifacts", "/cursor/stores/self/artifacts"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			continue
		}
		_ = os.WriteFile(filepath.Join(dir, name), data, 0o644)
	}
}

func assertHoverChanges(t *testing.T, tt *myui.Tester, label string) {
	t.Helper()
	before := sampleLabel(t, tt, label)
	if err := tt.Hover(label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	after := sampleLabel(t, tt, label)
	if nearRGBA(before, after, 2) {
		t.Fatalf("%s hover did not change color: %#v", label, after)
	}
	tt.MoveTo(myui.Point{X: 4, Y: 4})
	tt.Advance(200 * time.Millisecond)
}

func assertPressChanges(t *testing.T, tt *myui.Tester, label string) {
	t.Helper()
	box, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	before := sampleLabel(t, tt, label)
	tt.PressButton(box.Center(), 0, 1)
	tt.Advance(200 * time.Millisecond)
	after := sampleLabel(t, tt, label)
	tt.ReleaseButton(box.Center(), 0)
	if nearRGBA(before, after, 2) {
		t.Fatalf("%s press did not change color: %#v", label, after)
	}
}

func assertSampleNear(t *testing.T, tt *myui.Tester, label, hex string, slack uint8) {
	t.Helper()
	got := sampleLabel(t, tt, label)
	want := parseHexColor(t, hex)
	if !nearColor(got, want, slack) {
		t.Fatalf("%s pixel = %#v, want %s", label, got, hex)
	}
}

func sampleLabel(t *testing.T, tt *myui.Tester, label string) color.RGBA {
	t.Helper()
	box, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("tester image is nil")
	}
	x := int(box.X + 3)
	y := int(box.Y + 3)
	if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		t.Fatalf("%s sample out of bounds %d,%d box=%+v", label, x, y, box)
	}
	return img.RGBAAt(x, y)
}

func nearRGBA(a, b color.RGBA, slack uint8) bool {
	return nearColor(a, b, slack)
}
