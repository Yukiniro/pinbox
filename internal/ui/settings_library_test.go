package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/library"
)

func TestSidebarHeaderShowsFixedPinboxTitle(t *testing.T) {
	root := seedLibrary(t, "saifo-library", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("Pinbox") {
		t.Fatalf("fixed Pinbox title missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("saifo-library") {
		t.Fatalf("sidebar still shows folder name, texts=%q", tt.Texts())
	}
	if tt.HasText(root) || tt.HasText(sess.LibraryPath.Peek()) {
		t.Fatalf("workbench still shows raw storage path, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"新建资料库", "打开资料库", "切换资料库…", "新建资料库…"} {
		if tt.HasExactText(gone) {
			t.Fatalf("workbench still shows library action %q, texts=%q", gone, tt.Texts())
		}
	}
}

func TestSidebarHeaderKeepsPinboxWhenStorageUnavailable(t *testing.T) {
	sess, _ := newTestSession(t, nil)
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("Pinbox") {
		t.Fatalf("unavailable sidebar lost Pinbox title, texts=%q", tt.Texts())
	}
	if tt.HasExactText("尚未打开资料库") {
		t.Fatalf("sidebar still shows library onboarding copy, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("重新连接") || !tt.HasExactText("选择已有存储…") {
		t.Fatalf("reconnect actions missing, texts=%q", tt.Texts())
	}
}

func TestSettingsStorageSectionShowsPathAndActions(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "设置存储", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	tt := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("存储位置") {
		t.Fatalf("storage section missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("资料库") {
		t.Fatalf("settings still shows 资料库, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("1 条资产") {
		t.Fatalf("settings asset count missing, texts=%q", tt.Texts())
	}
	if !tt.HasText(root) {
		t.Fatalf("settings storage path missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText(revealLibraryLabel()) {
		t.Fatalf("reveal action missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText(changeStorageLabel) {
		t.Fatalf("change storage action missing, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"切换资料库…", "新建资料库…"} {
		if tt.HasExactText(gone) {
			t.Fatalf("settings still shows %q, texts=%q", gone, tt.Texts())
		}
	}
}

func TestSettingsStorageSectionUnavailableKeepsPath(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	gone := filepath.Join(t.TempDir(), "missing-store")
	sess, _ := newTestSession(t, nil)
	sess.LibraryPath.Set(gone)
	sess.StorageUnavailable.Set(true)

	tt := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("存储位置") {
		t.Fatalf("storage section missing, texts=%q", tt.Texts())
	}
	if !tt.HasText(gone) {
		t.Fatalf("unavailable settings lost storage path, texts=%q", tt.Texts())
	}
	if tt.HasExactText(changeStorageLabel) {
		t.Fatalf("change storage showed without an open store, texts=%q", tt.Texts())
	}
}

func TestSettingsRevealStorageFolder(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "揭示库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	var revealed string
	revealInFileManager = func(path string) error {
		revealed = path
		return nil
	}

	tt := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(tt.Close)
	if err := tt.Click(revealLibraryLabel()); err != nil {
		t.Fatal(err)
	}
	if revealed != root {
		t.Fatalf("revealed path = %q, want %q", revealed, root)
	}
}

func TestSettingsRelocateStorageRefreshesWorkbench(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	src := seedLibrary(t, "原存储", "资产甲")
	dst := filepath.Join(t.TempDir(), "新存储")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	sess, store, picker := newSettingsLibrarySession(t, []string{dst})
	if err := sess.OpenAt(src); err != nil {
		t.Fatal(err)
	}
	sess.SelectKind(string(library.KindImage))
	if !sess.HasFilter.Peek() {
		t.Fatal("expected a filter before relocating")
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(settings.Close)

	if err := settings.Click(changeStorageLabel); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	settings.Frame()

	if picker.Paths != nil && len(picker.Paths) != 0 {
		t.Fatalf("picker leftover = %v", picker.Paths)
	}
	if sess.Library() == nil || sess.Library().Root() != dst {
		t.Fatalf("relocated storage = %v", sess.Library())
	}
	if sess.HasFilter.Peek() || sess.Kind.Peek() != "" || sess.Query.Peek() != "" {
		t.Fatalf("filters survived relocate: kind=%q query=%q", sess.Kind.Peek(), sess.Query.Peek())
	}
	if !workbench.HasText("资产甲") {
		t.Fatalf("workbench lost assets after relocate, texts=%q", workbench.Texts())
	}
	if !workbench.HasExactText("Pinbox") || workbench.HasText(dst) {
		t.Fatalf("sidebar after relocate = %q", workbench.Texts())
	}
	if !settings.HasText(dst) || !settings.HasExactText("1 条资产") {
		t.Fatalf("settings storage section stale after relocate, texts=%q", settings.Texts())
	}

	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.StoragePath != dst {
		t.Fatalf("StoragePath = %q, want %q", prefs.StoragePath, dst)
	}
	if _, err := os.Stat(filepath.Join(src, "library.db")); err != nil {
		t.Fatal("relocate deleted the original storage")
	}

	restored := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = restored.Close() })
	restored.Restore("")
	if restored.Library() == nil || restored.Library().Root() != dst {
		t.Fatalf("restore after relocate opened %v", restored.Library())
	}
}

func TestSettingsRelocateRejectsOccupiedFolder(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	current := seedLibrary(t, "当前存储", "仍在的资产")
	occupied := t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "keep.txt"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	sess, _, _ := newSettingsLibrarySession(t, []string{occupied})
	if err := sess.OpenAt(current); err != nil {
		t.Fatal(err)
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(settings.Close)

	if err := settings.Click(changeStorageLabel); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	settings.Frame()

	if sess.Library() == nil || sess.Library().Root() != current {
		t.Fatal("failed relocate cleared the current storage")
	}
	if !workbench.HasText("仍在的资产") {
		t.Fatalf("workbench lost current assets, texts=%q", workbench.Texts())
	}
	if !settings.HasText("不是空的") {
		t.Fatalf("settings missing Chinese error, texts=%q", settings.Texts())
	}
}

func TestSettingsStorageScreenshots(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	root := seedManagedWorkbench(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	sess.ChooseTheme(config.ThemeLight)
	workbench := myui.NewTester(View(sess), 1200, 780)
	writeTesterShot(t, workbench, filepath.Join(dir, "managed-storage-workbench-light.png"))
	workbench.Close()

	light := myui.NewTester(SettingsView(sess), 520, 460)
	writeTesterShot(t, light, filepath.Join(dir, "settings-storage-light.png"))
	light.Close()

	sess.ChooseTheme(config.ThemeDark)
	darkWorkbench := myui.NewTester(View(sess), 1200, 780)
	darkWorkbench.SetDark(true)
	writeTesterShot(t, darkWorkbench, filepath.Join(dir, "managed-storage-workbench-dark.png"))
	darkWorkbench.Close()

	dark := myui.NewTester(SettingsView(sess), 520, 460)
	writeTesterShot(t, dark, filepath.Join(dir, "settings-storage-dark.png"))
	dark.Close()
}

func newSettingsLibrarySession(t *testing.T, paths []string) (*Session, *config.Store, *ScriptedPicker) {
	t.Helper()
	t.Setenv("PINBOX_STORAGE", filepath.Join(t.TempDir(), "Library"))
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	picker := &ScriptedPicker{Paths: append([]string{}, paths...)}
	sess := NewSession(store, picker)
	t.Cleanup(func() { _ = sess.Close() })
	return sess, store, picker
}

func TestRevealLibraryLabelMatchesPlatform(t *testing.T) {
	got := revealLibraryLabel()
	switch {
	case strings.Contains(got, "访达"), strings.Contains(got, "文件资源管理器"), strings.Contains(got, "文件管理器"):
	default:
		t.Fatalf("unexpected reveal label %q", got)
	}
}

func seedManagedWorkbench(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "saifo-library")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	assets := []library.Asset{
		{Kind: library.KindImage, Title: "Saifo App 图标", Tags: []library.Tag{{Name: "图标"}}},
		{Kind: library.KindVideo, Title: "演示视频", Tags: []library.Tag{{Name: "设计"}}},
		{Kind: library.KindText, Title: "图标提示词", Body: "把 {{产品名}} 做成圆角图标。", Tags: []library.Tag{{Name: "提示词"}}},
	}
	for _, asset := range assets {
		if _, err := lib.InsertAsset(asset); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}
