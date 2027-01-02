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

func TestReconnectWhenStorageUnavailable(t *testing.T) {
	sess, _ := newTestSession(t, nil)
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("Pinbox") {
		t.Fatalf("sidebar title missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("找不到存储位置") {
		t.Fatalf("missing reconnect title, texts=%q", tt.Texts())
	}
	if !tt.HasText("重新连接") || !tt.HasText("选择已有存储…") {
		t.Fatalf("missing reconnect actions, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"新建资料库", "打开资料库", "新建或选择资料库"} {
		if tt.HasText(gone) {
			t.Fatalf("onboarding gate still shows %q, texts=%q", gone, tt.Texts())
		}
	}
	for _, fake := range []string{"日落", "森林", "示例卡片"} {
		if tt.HasText(fake) {
			t.Fatalf("reconnect screen showed fake sample %q", fake)
		}
	}
}

func TestFirstLaunchCreatesDefaultStorage(t *testing.T) {
	storage := filepath.Join(t.TempDir(), "Library")
	t.Setenv("PINBOX_STORAGE", storage)
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = sess.Close() })
	sess.Restore("")

	if sess.Library() == nil {
		t.Fatal("first launch did not open managed storage")
	}
	if sess.Library().Root() != storage {
		t.Fatalf("storage root = %q, want %q", sess.Library().Root(), storage)
	}
	n, err := sess.Library().Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("first launch wrote %d assets", n)
	}
	if _, err := os.Stat(filepath.Join(storage, "library.db")); err != nil {
		t.Fatalf("default storage missing library.db: %v", err)
	}

	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)
	if !tt.HasExactText("Pinbox") {
		t.Fatalf("sidebar title missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("还没有资产") {
		t.Fatalf("empty workbench missing, texts=%q", tt.Texts())
	}
	if tt.HasText("找不到存储位置") || tt.HasText("新建资料库") {
		t.Fatalf("first launch still showed a gate, texts=%q", tt.Texts())
	}
	if tt.HasText("日落") || tt.HasText("森林") {
		t.Fatal("empty storage showed fake samples")
	}
}

func TestOpenStorageShowsEmptyWorkbench(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saifo-library")
	sess, _ := newTestSession(t, nil)
	if err := sess.CreateAt(dir); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if sess.Library() == nil {
		t.Fatal("storage was not opened")
	}
	if !tt.HasText("还没有资产") {
		t.Fatalf("empty state missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("Pinbox") {
		t.Fatalf("sidebar title missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("saifo-library") || tt.HasText(dir) {
		t.Fatalf("workbench showed folder name or path, texts=%q", tt.Texts())
	}
}

func TestSwitchStorageShowsOnlyThatStorage(t *testing.T) {
	first := seedLibrary(t, "库甲", "资产甲")
	second := seedLibrary(t, "库乙", "资产乙")
	sess, _ := newTestSession(t, []string{second})
	if err := sess.OpenAt(first); err != nil {
		t.Fatal(err)
	}

	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)
	if !tt.HasText("资产甲") {
		t.Fatalf("first storage assets missing, texts=%q", tt.Texts())
	}

	sess.OpenFromPicker()
	tt.Frame()
	if !tt.HasText("资产乙") {
		t.Fatalf("second storage assets missing, texts=%q", tt.Texts())
	}
	if tt.HasText("资产甲") {
		t.Fatalf("switched storage still shows previous assets, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("Pinbox") {
		t.Fatalf("sidebar title missing after switch, texts=%q", tt.Texts())
	}
	if tt.HasExactText("库乙") {
		t.Fatalf("sidebar still shows folder name, texts=%q", tt.Texts())
	}
}

func TestOpenInvalidStorageKeepsCurrent(t *testing.T) {
	current := seedLibrary(t, "当前库", "仍在的资产")
	missing := filepath.Join(t.TempDir(), "不存在")
	sess, _ := newTestSession(t, []string{missing})
	if err := sess.OpenAt(current); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	sess.OpenFromPicker()
	tt.Frame()
	if !tt.HasText("仍在的资产") {
		t.Fatalf("current storage was cleared, texts=%q", tt.Texts())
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
	if tt.HasText("还没有资产") {
		t.Fatal("storage with assets still shows empty state")
	}
}

func TestRestoreMissingCustomStorageShowsReconnect(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "gone")
	if err := store.RememberLibrary(gone); err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = sess.Close() })
	sess.Restore("")
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if sess.Library() != nil {
		t.Fatal("missing custom storage should not open")
	}
	if _, err := os.Stat(filepath.Join(gone, "library.db")); !os.IsNotExist(err) {
		t.Fatal("missing custom storage created an empty database")
	}
	if !tt.HasText("已配置的存储位置无法访问") {
		t.Fatalf("missing restore notice, texts=%q", tt.Texts())
	}
	if !tt.HasText("重新连接") {
		t.Fatalf("reconnect action missing, texts=%q", tt.Texts())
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
	saveShot(t, View(emptySess), filepath.Join(dir, "storage-reconnect-light.png"), false)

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
	t.Setenv("PINBOX_STORAGE", filepath.Join(t.TempDir(), "Library"))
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
		Kind:    library.KindImage,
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
