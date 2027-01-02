package ui

import (
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func TestSidebarFooterKeepsOnlySettingsGear(t *testing.T) {
	root := seedLibrary(t, "侧栏齿轮库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if _, ok := tt.Find("设置"); !ok {
		t.Fatalf("sidebar settings gear missing, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"外观", "外观切换", "浅色", "暗色", "跟随系统", "浅色外观", "暗色外观"} {
		if tt.HasText(gone) {
			t.Fatalf("sidebar still shows %q, texts=%q", gone, tt.Texts())
		}
	}
}

func TestSettingsAppearanceChoicesSwitchImmediately(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "外观设置库", "Saifo App 图标")
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = sess.Close() })
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	if err := workbench.Click("card:Saifo App 图标"); err != nil {
		t.Fatal(err)
	}

	settings := myui.NewTester(SettingsView(sess), 520, 400)
	t.Cleanup(settings.Close)

	if !settings.HasText("跟随系统") || !settings.HasText("浅色") || !settings.HasText("暗色") {
		t.Fatalf("appearance choices missing, texts=%q", settings.Texts())
	}
	if sess.Theme.Peek() != config.ThemeSystem {
		t.Fatalf("new session theme = %q, want system", sess.Theme.Peek())
	}

	if err := settings.Click("暗色外观"); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	if sess.Theme.Peek() != config.ThemeDark {
		t.Fatalf("theme after dark choice = %q", sess.Theme.Peek())
	}
	assertChromeColor(t, settings, theme.DarkChrome)
	assertChromeColor(t, workbench, theme.DarkChrome)
	assertInspectorPanelColor(t, workbench, theme.DarkPanel)
	dark, synced := TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("dark choice did not sync titlebar: dark:%v synced:%v", dark, synced)
	}
	assertSavedTheme(t, store, config.ThemeDark)

	if err := settings.Click("浅色外观"); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	if sess.Theme.Peek() != config.ThemeLight {
		t.Fatalf("theme after light choice = %q", sess.Theme.Peek())
	}
	assertChromeColor(t, settings, theme.LightChrome)
	assertChromeColor(t, workbench, theme.LightChrome)
	assertInspectorPanelColor(t, workbench, theme.LightPanel)
	dark, synced = TitlebarSyncedDark()
	if !synced || dark {
		t.Fatalf("light choice did not sync titlebar: dark:%v synced:%v", dark, synced)
	}
	assertSavedTheme(t, store, config.ThemeLight)

	if err := settings.Click("跟随系统外观"); err != nil {
		t.Fatal(err)
	}
	workbench.Frame()
	if sess.Theme.Peek() != config.ThemeSystem {
		t.Fatalf("theme after system choice = %q", sess.Theme.Peek())
	}
	assertSavedTheme(t, store, config.ThemeSystem)
}

func TestFollowSystemTracksTesterAppearance(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	root := seedLibrary(t, "跟随系统库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	sess.ChooseTheme(config.ThemeSystem)

	workbench := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(workbench.Close)
	settings := myui.NewTester(SettingsView(sess), 520, 400)
	t.Cleanup(settings.Close)

	workbench.SetDark(true)
	settings.SetDark(true)
	assertChromeColor(t, workbench, theme.DarkChrome)
	assertChromeColor(t, settings, theme.DarkChrome)

	workbench.SetDark(false)
	settings.SetDark(false)
	assertChromeColor(t, workbench, theme.LightChrome)
	assertChromeColor(t, settings, theme.LightChrome)

	sess.ChooseTheme(config.ThemeLight)
	workbench.Frame()
	settings.Frame()
	workbench.SetDark(true)
	settings.SetDark(true)
	if myuiThemeDark(workbench) || myuiThemeDark(settings) {
		t.Fatal("light override followed the tester appearance")
	}
	assertChromeColor(t, workbench, theme.LightChrome)
	assertChromeColor(t, settings, theme.LightChrome)
}

func TestAppearancePreferenceRestoresSystemLightAndDark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	root := seedLibrary(t, "外观重开库", "Saifo App 图标")

	store, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = sess.Close() })
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	for _, themeName := range []string{config.ThemeDark, config.ThemeLight, config.ThemeSystem} {
		sess.ChooseTheme(themeName)
		reloadedStore, err := config.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		reloaded := NewSession(reloadedStore, &ScriptedPicker{})
		reloaded.Restore("")
		if reloaded.Theme.Peek() != themeName {
			_ = reloaded.Close()
			t.Fatalf("reloaded theme = %q, want %q", reloaded.Theme.Peek(), themeName)
		}
		view := myui.NewTester(View(reloaded), 1200, 780)
		switch themeName {
		case config.ThemeDark:
			if !myuiThemeDark(view) {
				view.Close()
				_ = reloaded.Close()
				t.Fatal("reopened workbench was not dark")
			}
			assertChromeColor(t, view, theme.DarkChrome)
		case config.ThemeLight:
			if myuiThemeDark(view) {
				view.Close()
				_ = reloaded.Close()
				t.Fatal("reopened workbench was not light")
			}
			assertChromeColor(t, view, theme.LightChrome)
		default:
			view.SetDark(true)
			assertChromeColor(t, view, theme.DarkChrome)
			view.SetDark(false)
			assertChromeColor(t, view, theme.LightChrome)
		}
		view.Close()
		_ = reloaded.Close()
	}
}

func TestLegacyLightAndDarkConfigsStayCompatible(t *testing.T) {
	root := seedLibrary(t, "旧配置库", "Saifo App 图标")
	for _, themeName := range []string{config.ThemeLight, config.ThemeDark} {
		path := filepath.Join(t.TempDir(), themeName+"-config.json")
		if err := os.WriteFile(path, []byte("{\n  \"lastLibraryPath\": \""+root+"\",\n  \"theme\": \""+themeName+"\"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		store, err := config.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		sess := NewSession(store, &ScriptedPicker{})
		sess.Restore("")
		if sess.Theme.Peek() != themeName {
			_ = sess.Close()
			t.Fatalf("legacy %s config restored as %q", themeName, sess.Theme.Peek())
		}
		view := myui.NewTester(View(sess), 1200, 780)
		if themeName == config.ThemeDark {
			assertChromeColor(t, view, theme.DarkChrome)
		} else {
			assertChromeColor(t, view, theme.LightChrome)
		}
		view.Close()
		_ = sess.Close()
	}
}

func TestSettingsAppearanceScreenshots(t *testing.T) {
	resetSettingsForTest()
	t.Cleanup(resetSettingsForTest)

	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	root := seedLibrary(t, "外观截图库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	sess.ChooseTheme(config.ThemeLight)
	workbench := myui.NewTester(View(sess), 1200, 780)
	writeTesterShot(t, workbench, filepath.Join(dir, "settings-appearance-sidebar-gear-light.png"))
	workbench.Close()

	sess.ChooseTheme(config.ThemeDark)
	darkWorkbench := myui.NewTester(View(sess), 1200, 780)
	writeTesterShot(t, darkWorkbench, filepath.Join(dir, "settings-appearance-sidebar-gear-dark.png"))
	darkWorkbench.Close()
	sess.ChooseTheme(config.ThemeLight)

	light := myui.NewTester(SettingsView(sess), 520, 400)
	writeTesterShot(t, light, filepath.Join(dir, "settings-appearance-light.png"))
	light.Close()

	sess.ChooseTheme(config.ThemeDark)
	dark := myui.NewTester(SettingsView(sess), 520, 400)
	writeTesterShot(t, dark, filepath.Join(dir, "settings-appearance-dark.png"))
	dark.Close()

	sess.ChooseTheme(config.ThemeSystem)
	system := myui.NewTester(SettingsView(sess), 520, 400)
	writeTesterShot(t, system, filepath.Join(dir, "settings-appearance-system.png"))
	system.Close()
}

func assertSavedTheme(t *testing.T, store *config.Store, want string) {
	t.Helper()
	if store == nil {
		t.Fatal("config store missing")
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Theme != want {
		t.Fatalf("saved theme = %q, want %q", prefs.Theme, want)
	}
}
