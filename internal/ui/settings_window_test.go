package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func TestSettingsViewShowsAppearanceAndLibraryReadOnly(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "设置库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	sess.ChooseTheme(config.ThemeLight)

	tt := myui.NewTester(SettingsView(sess), 520, 400)
	t.Cleanup(tt.Close)

	if !tt.HasText("外观") || !tt.HasText("资料库") {
		t.Fatalf("settings sections missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("跟随系统") || !tt.HasText("浅色") || !tt.HasText("暗色") {
		t.Fatalf("appearance choices missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("设置库") {
		t.Fatalf("library name missing, texts=%q", tt.Texts())
	}
	for _, stub := range []string{"切换资料库", "新建资料库", "在访达中显示", "打开资料库"} {
		if tt.HasText(stub) {
			t.Fatalf("settings showed unfinished control %q, texts=%q", stub, tt.Texts())
		}
	}
}

func TestSettingsViewShowsEmptyLibraryAndDarkAppearance(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	sess, _ := newTestSession(t, nil)
	sess.ChooseTheme(config.ThemeDark)

	tt := myui.NewTester(SettingsView(sess), 520, 400)
	t.Cleanup(tt.Close)

	if !tt.HasText("暗色") {
		t.Fatalf("dark appearance missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("尚未打开资料库") {
		t.Fatalf("empty library copy missing, texts=%q", tt.Texts())
	}
	assertChromeColor(t, tt, theme.DarkChrome)
	dark, synced := TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("settings dark view did not sync titlebar: dark:%v synced:%v", dark, synced)
	}
}

func TestSettingsViewFollowsLightTheme(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	sess, _ := newTestSession(t, nil)
	sess.ChooseTheme(config.ThemeLight)
	tt := myui.NewTester(SettingsView(sess), 520, 400)
	t.Cleanup(tt.Close)

	assertChromeColor(t, tt, theme.LightChrome)
	dark, synced := TitlebarSyncedDark()
	if !synced || dark {
		t.Fatalf("settings light view did not sync titlebar: dark:%v synced:%v", dark, synced)
	}
}

func TestSidebarGearOpensSingletonSettings(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "齿轮库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if _, ok := tt.Find("设置"); !ok {
		t.Fatalf("sidebar settings gear missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if !SettingsIsOpen() {
		t.Fatal("sidebar gear did not open settings")
	}
	if settingsCreates != 1 {
		t.Fatalf("first gear click created %d settings windows", settingsCreates)
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if settingsCreates != 1 {
		t.Fatalf("repeat gear click spawned another settings window, creates=%d", settingsCreates)
	}
	if settingsFocuses != 1 {
		t.Fatalf("repeat gear click did not focus existing settings, focuses=%d", settingsFocuses)
	}
}

func TestCmdCommaOpensAndRefocusesSettings(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "快捷键设置库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	tt.Key(myui.Cmd, myui.KeyComma)
	if !SettingsIsOpen() {
		t.Fatal("Cmd/Ctrl+, did not open settings")
	}
	tt.Key(myui.Cmd, myui.KeyComma)
	if settingsCreates != 1 {
		t.Fatalf("repeat Cmd/Ctrl+, spawned another settings window, creates=%d", settingsCreates)
	}
	if settingsFocuses != 1 {
		t.Fatalf("repeat Cmd/Ctrl+, did not focus existing settings, focuses=%d", settingsFocuses)
	}
}

func TestSettingsMenuItemOpensSettings(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	sess, _ := newTestSession(t, nil)
	BindSettings(sess)
	InstallAppMenu()

	menu := mygo.App.Menu()
	if menu == nil {
		t.Fatal("application menu was not installed")
	}
	item := menu.ItemByID(settingsMenuID)
	if item == nil {
		t.Fatal("settings menu item missing")
	}
	if item.Label != settingsMenuLabel {
		t.Fatalf("settings menu label = %q", item.Label)
	}
	if item.Accelerator != "CmdOrCtrl+," {
		t.Fatalf("settings menu accelerator = %q", item.Accelerator)
	}
	if item.Click == nil {
		t.Fatal("settings menu item has no click handler")
	}
	item.Click(item, nil)
	if !SettingsIsOpen() {
		t.Fatal("settings menu item did not open settings")
	}
	item.Click(item, nil)
	if settingsCreates != 1 {
		t.Fatalf("repeat menu click spawned another settings window, creates=%d", settingsCreates)
	}
}

func TestAppMenuKeepsStandardRoles(t *testing.T) {
	InstallAppMenu()
	menu := mygo.App.Menu()
	if menu == nil {
		t.Fatal("application menu was not installed")
	}
	roles := map[mygo.MenuRole]bool{}
	for _, item := range menu.Items() {
		roles[item.Role] = true
	}
	for _, role := range []mygo.MenuRole{
		mygo.RoleAppMenu,
		mygo.RoleFileMenu,
		mygo.RoleEditMenu,
		mygo.RoleViewMenu,
		mygo.RoleWindowMenu,
	} {
		if !roles[role] {
			t.Fatalf("application menu missing role %s, items=%v", role, menu.Items())
		}
	}
}

func TestClosingSettingsPreservesWorkbenchState(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedFilterUILibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("晒")
	tt.Type("否")
	if sess.Query.Peek() != "晒否" {
		t.Fatalf("query = %q", sess.Query.Peek())
	}
	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if sess.Kind.Peek() != string(library.KindImage) {
		t.Fatalf("kind = %q", sess.Kind.Peek())
	}

	assets := sess.Assets.Peek()
	if len(assets) == 0 {
		t.Fatal("filtered assets missing")
	}
	if err := tt.Click("card:" + assets[0].Title); err != nil {
		t.Fatal(err)
	}
	selected := sess.SelectedID.Peek()
	if selected == "" || !InspectorOf(sess).Open.Peek() {
		t.Fatal("inspector did not open before settings")
	}

	tt.Key(myui.Cmd, myui.KeyComma)
	if !SettingsIsOpen() {
		t.Fatal("settings did not open")
	}

	settings := myui.NewTester(SettingsView(sess), 520, 400)
	settings.Key(0, myui.KeyEscape)
	settings.Close()
	if SettingsIsOpen() {
		t.Fatal("Esc did not close settings")
	}

	if sess.Query.Peek() != "晒否" {
		t.Fatalf("closing settings cleared query %q", sess.Query.Peek())
	}
	if sess.Kind.Peek() != string(library.KindImage) {
		t.Fatalf("closing settings cleared kind %q", sess.Kind.Peek())
	}
	if sess.SelectedID.Peek() != selected {
		t.Fatalf("closing settings changed selection %q -> %q", selected, sess.SelectedID.Peek())
	}
	if !InspectorOf(sess).Open.Peek() {
		t.Fatal("closing settings closed the inspector")
	}
	if _, ok := tt.Find("inspector-slot"); !ok {
		t.Fatal("inspector slot missing after closing settings")
	}
	if !tt.HasText("搜索资产") {
		t.Fatalf("workbench missing after settings, texts=%q", tt.Texts())
	}
}

func TestSettingsWindowScreenshots(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	root := seedLibrary(t, "截图设置库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	sess.ChooseTheme(config.ThemeLight)
	workbench := myui.NewTester(View(sess), 1200, 780)
	writeTesterShot(t, workbench, filepath.Join(dir, "settings-sidebar-gear-light.png"))
	workbench.Close()

	light := myui.NewTester(SettingsView(sess), 520, 400)
	writeTesterShot(t, light, filepath.Join(dir, "settings-window-light.png"))
	light.Close()

	sess.ChooseTheme(config.ThemeDark)
	dark := myui.NewTester(SettingsView(sess), 520, 400)
	writeTesterShot(t, dark, filepath.Join(dir, "settings-window-dark.png"))
	dark.Close()
}
