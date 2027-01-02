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

func TestSidebarHeaderShowsOnlyLibraryName(t *testing.T) {
	root := seedLibrary(t, "干净侧栏库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("干净侧栏库") {
		t.Fatalf("library name missing from sidebar, texts=%q", tt.Texts())
	}
	if tt.HasExactText("Pinbox") {
		t.Fatalf("sidebar still shows duplicate Pinbox heading, texts=%q", tt.Texts())
	}
	if tt.HasText(root) || tt.HasText(sess.LibraryPath.Peek()) {
		t.Fatalf("workbench still shows raw library path, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"新建资料库", "打开资料库", "切换资料库…", "新建资料库…"} {
		if tt.HasExactText(gone) {
			t.Fatalf("workbench still shows library action %q, texts=%q", gone, tt.Texts())
		}
	}
}

func TestSidebarHeaderShowsEmptyLibraryCopy(t *testing.T) {
	sess, _ := newTestSession(t, nil)
	tt := myui.NewTester(View(sess), 1100, 720)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("尚未打开资料库") {
		t.Fatalf("empty sidebar header missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("Pinbox") {
		t.Fatalf("empty sidebar still shows duplicate Pinbox heading, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("新建资料库") || !tt.HasExactText("打开资料库") {
		t.Fatalf("welcome screen lost create/open actions, texts=%q", tt.Texts())
	}
}

func TestSettingsLibrarySectionShowsNameCountAndPath(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "设置资料库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	tt := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("设置资料库") {
		t.Fatalf("settings library name missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("1 条资产") {
		t.Fatalf("settings asset count missing, texts=%q", tt.Texts())
	}
	if !tt.HasText(root) {
		t.Fatalf("settings library path missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText(revealLibraryLabel()) {
		t.Fatalf("reveal action missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText(switchLibraryLabel) || !tt.HasExactText(createLibraryLabel) {
		t.Fatalf("switch/create actions missing, texts=%q", tt.Texts())
	}
}

func TestSettingsLibrarySectionEmptyStateKeepsActions(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	sess, _ := newTestSession(t, nil)
	tt := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("尚未打开资料库") {
		t.Fatalf("empty settings library copy missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText(revealLibraryLabel()) {
		t.Fatalf("reveal action showed without a library, texts=%q", tt.Texts())
	}
	if !tt.HasExactText(switchLibraryLabel) || !tt.HasExactText(createLibraryLabel) {
		t.Fatalf("empty settings lost switch/create actions, texts=%q", tt.Texts())
	}
}

func TestSettingsRevealLibraryFolder(t *testing.T) {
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

func TestSettingsSwitchLibraryRefreshesWorkbench(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	first := seedLibrary(t, "库甲", "资产甲")
	second := seedLibrary(t, "库乙", "资产乙")
	sess, store, picker := newSettingsLibrarySession(t, []string{second})
	if err := sess.OpenAt(first); err != nil {
		t.Fatal(err)
	}
	sess.SelectKind(string(library.KindDesign))
	if !sess.HasFilter.Peek() {
		t.Fatal("expected a filter before switching")
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(settings.Close)

	if err := settings.Click(switchLibraryLabel); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	settings.Frame()

	if picker.Paths != nil && len(picker.Paths) != 0 {
		t.Fatalf("picker leftover = %v", picker.Paths)
	}
	if sess.Library() == nil || sess.Library().Root() != second {
		t.Fatalf("switched library = %v", sess.Library())
	}
	if sess.HasFilter.Peek() || sess.Kind.Peek() != "" || sess.Query.Peek() != "" {
		t.Fatalf("filters survived settings switch: kind=%q query=%q", sess.Kind.Peek(), sess.Query.Peek())
	}
	if !workbench.HasText("资产乙") || workbench.HasText("资产甲") {
		t.Fatalf("workbench did not refresh to the new library, texts=%q", workbench.Texts())
	}
	if !workbench.HasExactText("库乙") || workbench.HasText(second) {
		t.Fatalf("sidebar header after switch = %q", workbench.Texts())
	}
	if !settings.HasExactText("库乙") || !settings.HasText(second) || !settings.HasExactText("1 条资产") {
		t.Fatalf("settings library section stale after switch, texts=%q", settings.Texts())
	}

	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.LastLibraryPath != second {
		t.Fatalf("LastLibraryPath = %q, want %q", prefs.LastLibraryPath, second)
	}

	reopened, err := library.Open(first)
	if err != nil {
		t.Fatalf("previous library was not released: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}

	restored := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = restored.Close() })
	restored.Restore("")
	if restored.Library() == nil || restored.Library().Root() != second {
		t.Fatalf("restore after settings switch opened %v", restored.Library())
	}
}

func TestSettingsCreateLibraryStartsEmpty(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	current := seedLibrary(t, "旧库", "旧资产")
	created := filepath.Join(t.TempDir(), "新建设置库")
	sess, store, _ := newSettingsLibrarySession(t, []string{created})
	if err := sess.OpenAt(current); err != nil {
		t.Fatal(err)
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(settings.Close)

	if err := settings.Click(createLibraryLabel); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	settings.Frame()

	if sess.Library() == nil {
		t.Fatal("settings create did not open a library")
	}
	n, err := sess.Library().Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("created library has %d assets", n)
	}
	if workbench.HasText("旧资产") || workbench.HasText("日落") || workbench.HasText("森林") {
		t.Fatalf("new library kept old or sample assets, texts=%q", workbench.Texts())
	}
	if !workbench.HasText("这个资料库还是空的") {
		t.Fatalf("empty library state missing, texts=%q", workbench.Texts())
	}
	if !workbench.HasExactText("新建设置库") {
		t.Fatalf("sidebar did not show the new library name, texts=%q", workbench.Texts())
	}
	if !settings.HasExactText("新建设置库") || !settings.HasExactText("0 条资产") || !settings.HasText(created) {
		t.Fatalf("settings did not refresh after create, texts=%q", settings.Texts())
	}

	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.LastLibraryPath != sess.Library().Root() {
		t.Fatalf("LastLibraryPath = %q, want %q", prefs.LastLibraryPath, sess.Library().Root())
	}
}

func TestSettingsSwitchInvalidLibraryKeepsCurrent(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	current := seedLibrary(t, "当前设置库", "仍在的资产")
	missing := filepath.Join(t.TempDir(), "不存在")
	sess, _, _ := newSettingsLibrarySession(t, []string{missing})
	if err := sess.OpenAt(current); err != nil {
		t.Fatal(err)
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 460)
	t.Cleanup(settings.Close)

	if err := settings.Click(switchLibraryLabel); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	settings.Frame()

	if sess.Library() == nil || sess.Library().Root() != current {
		t.Fatal("invalid switch cleared the current library")
	}
	if !workbench.HasText("仍在的资产") {
		t.Fatalf("workbench lost current assets, texts=%q", workbench.Texts())
	}
	if !settings.HasText("找不到资料库文件夹") {
		t.Fatalf("settings missing Chinese error, texts=%q", settings.Texts())
	}
}

func TestSettingsLibraryScreenshots(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	root := seedLibrary(t, "截图资料库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	sess.ChooseTheme(config.ThemeLight)
	workbench := myui.NewTester(View(sess), 1200, 780)
	writeTesterShot(t, workbench, filepath.Join(dir, "settings-library-sidebar-light.png"))
	workbench.Close()

	light := myui.NewTester(SettingsView(sess), 520, 460)
	writeTesterShot(t, light, filepath.Join(dir, "settings-library-light.png"))
	light.Close()

	sess.ChooseTheme(config.ThemeDark)
	darkWorkbench := myui.NewTester(View(sess), 1200, 780)
	darkWorkbench.SetDark(true)
	writeTesterShot(t, darkWorkbench, filepath.Join(dir, "settings-library-sidebar-dark.png"))
	darkWorkbench.Close()

	dark := myui.NewTester(SettingsView(sess), 520, 460)
	writeTesterShot(t, dark, filepath.Join(dir, "settings-library-dark.png"))
	dark.Close()
}

func newSettingsLibrarySession(t *testing.T, paths []string) (*Session, *config.Store, *ScriptedPicker) {
	t.Helper()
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
