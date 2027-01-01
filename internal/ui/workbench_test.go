package ui

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/library"
)

func TestOnboardingWhenNoLibrary(t *testing.T) {
	sess, _ := newTestSession(t, nil)
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if !tt.HasText("还没有打开资料库") {
		t.Fatalf("missing onboarding title, texts=%q", tt.Texts())
	}
	if !tt.HasText("新建资料库") || !tt.HasText("打开资料库") {
		t.Fatalf("missing library actions, texts=%q", tt.Texts())
	}
	for _, fake := range []string{"日落", "森林", "示例卡片"} {
		if tt.HasText(fake) {
			t.Fatalf("onboarding showed fake sample %q", fake)
		}
	}
}

func TestCreateLibraryShowsEmptyWorkbench(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "新建库")
	sess, picker := newTestSession(t, []string{dir})
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if err := tt.Click("新建资料库"); err != nil {
		t.Fatal(err)
	}
	if sess.Library() == nil {
		t.Fatal("library was not created")
	}
	if picker.Paths != nil && len(picker.Paths) != 0 {
		t.Fatalf("picker leftover = %v", picker.Paths)
	}
	if !tt.HasText("这个资料库还是空的") {
		t.Fatalf("empty state missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("新建库") {
		t.Fatalf("library name missing, texts=%q", tt.Texts())
	}
	n, err := sess.Library().Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("created library has %d assets", n)
	}
	if tt.HasText("日落") || tt.HasText("森林") {
		t.Fatal("empty library showed fake samples")
	}
}

func TestSwitchLibraryShowsOnlyThatLibrary(t *testing.T) {
	first := seedLibrary(t, "库甲", "资产甲")
	second := seedLibrary(t, "库乙", "资产乙")
	sess, _ := newTestSession(t, []string{second})
	if err := sess.OpenAt(first); err != nil {
		t.Fatal(err)
	}

	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)
	if !tt.HasText("资产甲") {
		t.Fatalf("first library assets missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("打开资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("资产乙") {
		t.Fatalf("second library assets missing, texts=%q", tt.Texts())
	}
	if tt.HasText("资产甲") {
		t.Fatalf("switched library still shows previous assets, texts=%q", tt.Texts())
	}
	if !tt.HasText("库乙") {
		t.Fatalf("switched library name missing, texts=%q", tt.Texts())
	}
}

func TestOpenInvalidLibraryKeepsCurrent(t *testing.T) {
	current := seedLibrary(t, "当前库", "仍在的资产")
	missing := filepath.Join(t.TempDir(), "不存在")
	sess, _ := newTestSession(t, []string{missing})
	if err := sess.OpenAt(current); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if err := tt.Click("打开资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("仍在的资产") {
		t.Fatalf("current library was cleared, texts=%q", tt.Texts())
	}
	if !tt.HasText("找不到资料库文件夹") {
		t.Fatalf("missing Chinese error, texts=%q", tt.Texts())
	}
}

func TestLibraryWithAssetsShowsList(t *testing.T) {
	root := seedLibrary(t, "验收库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if !tt.HasText("Saifo App 图标") {
		t.Fatalf("asset title missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("1 条资产") {
		t.Fatalf("asset count missing, texts=%q", tt.Texts())
	}
	if tt.HasText("这个资料库还是空的") {
		t.Fatal("library with assets still shows empty state")
	}
}

func TestRestoreMissingLibraryShowsNotice(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RememberLibrary(filepath.Join(t.TempDir(), "gone")); err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	sess.Restore("")
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if sess.Library() != nil {
		t.Fatal("missing last library should not open")
	}
	if !tt.HasText("上次打开的资料库已找不到") {
		t.Fatalf("missing restore notice, texts=%q", tt.Texts())
	}
}

func TestWorkbenchScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	emptySess, _ := newTestSession(t, nil)
	saveShot(t, View(emptySess), filepath.Join(dir, "library-onboarding-light.png"), false)

	root := seedLibrary(t, "截图库", "Saifo App 图标")
	fullSess, _ := newTestSession(t, nil)
	if err := fullSess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	saveShot(t, View(fullSess), filepath.Join(dir, "library-assets-light.png"), false)
	saveShot(t, View(fullSess), filepath.Join(dir, "library-assets-dark.png"), true)
}

func newTestSession(t *testing.T, paths []string) (*Session, *ScriptedPicker) {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	picker := &ScriptedPicker{Paths: append([]string{}, paths...)}
	sess := NewSession(store, picker)
	t.Cleanup(func() { _ = sess.Close() })
	return sess, picker
}

func seedLibrary(t *testing.T, name, title string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.InsertAsset(library.Asset{
		Kind:    library.KindDesign,
		Title:   title,
		RelPath: "",
		Notes:   "测试资产",
	}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func saveShot(t *testing.T, view func(), path string, dark bool) {
	t.Helper()
	tt := myui.NewTester(view, 1200, 780)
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
