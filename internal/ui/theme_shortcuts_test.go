package ui

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func TestLiveThemeToggleUpdatesWorkbenchAndKeepsSoftGraySelection(t *testing.T) {
	root := seedLibrary(t, "主题切换库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasText("浅色") || !tt.HasText("暗色") {
		t.Fatalf("theme toggle missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("设计资产"); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("暗色外观"); err != nil {
		t.Fatal(err)
	}
	if sess.Theme.Peek() != config.ThemeDark {
		t.Fatalf("theme after dark click = %q", sess.Theme.Peek())
	}
	if !myuiThemeDark(tt) {
		t.Fatal("workbench did not switch to dark without restart")
	}
	assertChromeColor(t, tt, theme.DarkChrome)
	assertSoftGraySelection(t)
	dark, synced := TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("dark toggle did not sync titlebar: dark:%v synced:%v", dark, synced)
	}

	if err := tt.Click("浅色外观"); err != nil {
		t.Fatal(err)
	}
	if sess.Theme.Peek() != config.ThemeLight {
		t.Fatalf("theme after light click = %q", sess.Theme.Peek())
	}
	if myuiThemeDark(tt) {
		t.Fatal("workbench stayed dark after switching to light")
	}
	assertChromeColor(t, tt, theme.LightChrome)
	assertSoftGraySelection(t)
	dark, synced = TitlebarSyncedDark()
	if !synced || dark {
		t.Fatalf("light toggle did not sync titlebar: dark:%v synced:%v", dark, synced)
	}
	if !tt.HasText("Saifo App 图标") || !tt.HasText("搜索资产") {
		t.Fatalf("toggle lost workbench content, texts=%q", tt.Texts())
	}
}

func TestLiveThemeToggleUpdatesOpenInspector(t *testing.T) {
	root := seedLibrary(t, "检视换肤库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:Saifo App 图标"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("inspector-slot"); !ok {
		t.Fatal("inspector did not open before theme toggle")
	}

	if err := tt.Click("暗色外观"); err != nil {
		t.Fatal(err)
	}
	if !InspectorOf(sess).Open.Peek() || sess.SelectedID.Peek() == "" {
		t.Fatal("dark toggle closed the open inspector")
	}
	if _, ok := tt.Find("inspector-slot"); !ok || !tt.HasText("关闭检视器") {
		t.Fatalf("dark inspector missing, texts=%q", tt.Texts())
	}
	assertChromeColor(t, tt, theme.DarkChrome)
	assertInspectorPanelColor(t, tt, theme.DarkPanel)

	if err := tt.Click("浅色外观"); err != nil {
		t.Fatal(err)
	}
	if !InspectorOf(sess).Open.Peek() || sess.SelectedID.Peek() == "" {
		t.Fatal("light toggle closed the open inspector")
	}
	if _, ok := tt.Find("inspector-slot"); !ok || !tt.HasText("关闭检视器") {
		t.Fatalf("light inspector missing, texts=%q", tt.Texts())
	}
	assertChromeColor(t, tt, theme.LightChrome)
	assertInspectorPanelColor(t, tt, theme.LightPanel)
}

func TestThemePreferenceRestoresAcrossReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	root := seedLibrary(t, "重开库", "Saifo App 图标")

	store, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sess := NewSession(store, &ScriptedPicker{})
	t.Cleanup(func() { _ = sess.Close() })
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	sess.ChooseTheme(config.ThemeDark)

	reloadedStore, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	reloaded := NewSession(reloadedStore, &ScriptedPicker{})
	t.Cleanup(func() { _ = reloaded.Close() })
	reloaded.Restore("")
	if reloaded.Theme.Peek() != config.ThemeDark {
		t.Fatalf("reloaded theme = %q, want dark", reloaded.Theme.Peek())
	}
	if reloaded.Library() == nil {
		t.Fatal("reloaded session lost the last library")
	}

	dark := myui.NewTester(View(reloaded), 1200, 780)
	t.Cleanup(dark.Close)
	if !myuiThemeDark(dark) {
		t.Fatal("reopened workbench was not dark")
	}
	assertChromeColor(t, dark, theme.DarkChrome)

	reloaded.ChooseTheme(config.ThemeLight)
	againStore, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	again := NewSession(againStore, &ScriptedPicker{})
	t.Cleanup(func() { _ = again.Close() })
	again.Restore("")
	if again.Theme.Peek() != config.ThemeLight {
		t.Fatalf("second reload theme = %q, want light", again.Theme.Peek())
	}
	light := myui.NewTester(View(again), 1200, 780)
	t.Cleanup(light.Close)
	if myuiThemeDark(light) {
		t.Fatal("reopened workbench was not light")
	}
	assertChromeColor(t, light, theme.LightChrome)
}

func TestThemeAndShortcutScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := seedLibrary(t, "截图主题库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	light := myui.NewTester(View(sess), 1200, 780)
	if err := light.Click("浅色外观"); err != nil {
		light.Close()
		t.Fatal(err)
	}
	if err := light.Click("card:Saifo App 图标"); err != nil {
		light.Close()
		t.Fatal(err)
	}
	writeTesterShot(t, light, filepath.Join(dir, "theme-toggle-light.png"))
	light.Close()

	sess.ChooseTheme(config.ThemeDark)
	if sess.Theme.Peek() != config.ThemeDark {
		t.Fatal("could not switch to dark for screenshot")
	}
	dark := myui.NewTester(View(sess), 1200, 780)
	if err := dark.Click("card:Saifo App 图标"); err != nil {
		dark.Close()
		t.Fatal(err)
	}
	writeTesterShot(t, dark, filepath.Join(dir, "theme-toggle-dark.png"))
	dark.Close()
}

func myuiThemeDark(tt *myui.Tester) bool {
	img := tt.Image()
	if img == nil {
		return false
	}
	c := img.RGBAAt(2, 2)
	return c.R < 40 && c.G < 40 && c.B < 40
}

func assertChromeColor(t *testing.T, tt *myui.Tester, hex string) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("tester image is nil")
	}
	want := parseHexColor(t, hex)
	got := img.RGBAAt(2, 2)
	if !nearColor(got, want, 8) {
		t.Fatalf("chrome pixel = %#v, want %s", got, hex)
	}
}

func assertInspectorPanelColor(t *testing.T, tt *myui.Tester, hex string) {
	t.Helper()
	slot, ok := tt.Find("inspector-slot")
	if !ok {
		t.Fatal("inspector slot missing while checking theme")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("tester image is nil")
	}
	x := int(slot.X + 16)
	y := int(slot.Y + 16)
	if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		t.Fatalf("inspector sample point out of bounds: %d,%d slot=%+v", x, y, slot)
	}
	want := parseHexColor(t, hex)
	got := img.RGBAAt(x, y)
	if !nearColor(got, want, 12) {
		t.Fatalf("inspector panel pixel = %#v, want %s at %d,%d", got, hex, x, y)
	}
}

func assertSoftGraySelection(t *testing.T) {
	t.Helper()
	if theme.LightSelect != "#E4E4E7" || theme.DarkSelect != "#2A2A30" {
		t.Fatal("selection tokens drifted from soft gray")
	}
}

func parseHexColor(t *testing.T, hex string) color.RGBA {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("bad hex %q", hex)
	}
	var rgb [3]uint8
	for i := 0; i < 3; i++ {
		rgb[i] = unhex(hex[1+i*2])<<4 | unhex(hex[2+i*2])
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
}

func unhex(b byte) uint8 {
	switch {
	case b >= '0' && b <= '9':
		return b - '0'
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10
	default:
		return 0
	}
}

func nearColor(got color.RGBA, want color.RGBA, slack uint8) bool {
	return absDiff(got.R, want.R) <= slack && absDiff(got.G, want.G) <= slack && absDiff(got.B, want.B) <= slack
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func writeTesterShot(t *testing.T, tt *myui.Tester, path string) {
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
