package ui

import (
	"runtime"
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/theme"
)

const (
	settingsWindowTitle  = "设置"
	settingsWindowWidth  = 520
	settingsWindowHeight = 400
	settingsMenuID       = "settings"
	settingsMenuLabel    = "设置…"
	settingsGearLabel    = "设置"
)

var settingsGearIcon = myui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9c.3.6.9 1 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/></svg>`))

var (
	settingsMu      sync.Mutex
	settingsSess    *Session
	settingsWin     *mygo.Window
	settingsOpen    bool
	settingsCreates int
	settingsFocuses int
)

// BindSettings remembers the session that Settings reads and writes.
func BindSettings(sess *Session) {
	settingsMu.Lock()
	settingsSess = sess
	settingsMu.Unlock()
}

// BindMainWindow closes Settings when the workbench window closes, so a
// leftover Settings window cannot keep the process alive.
func BindMainWindow(win *mygo.Window) {
	if win == nil {
		return
	}
	win.OnClosed(func() { CloseSettings() })
}

// InstallAppMenu sets the standard App/File/Edit/View/Window menus and
// the 「设置…」 item bound to CmdOrCtrl+,.
func InstallAppMenu() {
	mygo.App.SetMenu(appMenu())
}

// OpenSettings shows the singleton Settings window, or brings the
// existing one to the front.
func OpenSettings() {
	OpenSettingsFor(currentSettingsSession())
}

// OpenSettingsFor opens Settings for sess. Repeat calls focus the same
// window instead of creating another.
func OpenSettingsFor(sess *Session) {
	if sess != nil {
		BindSettings(sess)
	}
	sess = currentSettingsSession()
	if sess == nil {
		return
	}

	settingsMu.Lock()
	if settingsOpen && settingsWindowAliveLocked() {
		settingsFocuses++
		win := settingsWin
		settingsMu.Unlock()
		focusSettingsWindow(win)
		return
	}
	settingsOpen = true
	settingsCreates++
	settingsMu.Unlock()

	if !mygo.App.IsReady() {
		return
	}
	openNativeSettingsWindow(sess)
}

// CloseSettings closes the Settings window if it is open. The workbench
// session is left untouched.
func CloseSettings() {
	settingsMu.Lock()
	win := settingsWin
	settingsWin = nil
	wasOpen := settingsOpen
	settingsOpen = false
	settingsMu.Unlock()
	if !wasOpen {
		return
	}
	if win != nil && !win.IsDestroyed() {
		win.Close()
	}
}

// SettingsIsOpen reports whether the singleton Settings window is open.
func SettingsIsOpen() bool {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settingsOpen && settingsWindowAliveLocked()
}

// SettingsView is the Settings window content: an 外观 mode picker and a
// 资料库 section that follow the current Orbit theme.
func SettingsView(sess *Session) func() {
	return func() {
		if sess != nil {
			BindSettings(sess)
		}
		bindAppearance(sess)
		myui.Shortcut(myui.Cmd, myui.KeyComma, func() { OpenSettingsFor(sess) })
		myui.Shortcut(0, myui.KeyEscape, CloseSettings)
		settingsContent(sess)
	}
}

func settingsContent(sess *Session) {
	myui.Themed(func() *myui.Theme { return myui.Current().Theme() }).
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		Children(func() {
			myui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(20),
				s.Gap(16),
				s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Chrome }),
			).Children(func() {
				myui.Text("设置").Style(s.FontSize(18), s.FontWeight(s.Bold), s.NoShrink(true))
				settingsAppearanceSection(sess)
				settingsSection("资料库", func() string { return libraryModeLabel(sess) })
			})
		})
}

func settingsSection(title string, value func() string) {
	myui.Column().
		Label(title).
		Style(
			s.Width(s.Fill),
			s.Padding(14),
			s.Gap(6),
			s.Radius(theme.PanelRadius),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
			s.BorderWidth(theme.PanelBorder),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
			s.NoShrink(true),
		).
		Children(func() {
			myui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
			myui.Text(value).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
		})
}

func settingsGear(sess *Session) {
	myui.Button("").
		Label(settingsGearLabel).
		Tooltip("设置").
		OnClick(func() { OpenSettingsFor(sess) }).
		Style(
			s.Width(28),
			s.Height(28),
			s.Padding(6),
			s.Radius(8),
			s.NoShrink(true),
			s.Background(s.RGBA(0, 0, 0, 0)),
			s.BorderWidth(0),
		).
		Children(func() {
			myui.Icon(settingsGearIcon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
}

func settingsAppearanceSection(sess *Session) {
	myui.Column().
		Label("外观").
		Style(
			s.Width(s.Fill),
			s.Padding(14),
			s.Gap(10),
			s.Radius(theme.PanelRadius),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
			s.BorderWidth(theme.PanelBorder),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
			s.NoShrink(true),
		).
		Children(func() {
			myui.Text("外观").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
			myui.Row().
				Label("外观选项").
				Style(s.Width(s.Fill), s.Gap(6)).
				Children(func() {
					appearanceChoice(sess, "跟随系统", config.ThemeSystem, "跟随系统外观")
					appearanceChoice(sess, "浅色", config.ThemeLight, "浅色外观")
					appearanceChoice(sess, "暗色", config.ThemeDark, "暗色外观")
				})
		})
}

func libraryModeLabel(sess *Session) string {
	if sess == nil || !sess.HasLibrary.Get() {
		return "尚未打开资料库"
	}
	name := sess.LibraryName.Get()
	if name == "" {
		return "尚未打开资料库"
	}
	return name
}

func appMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: appMenuItems()},
		{Role: mygo.RoleFileMenu, Submenu: fileMenuItems()},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	})
}

func appMenuItems() []*mygo.MenuItem {
	items := []*mygo.MenuItem{
		{Role: mygo.RoleAbout},
		mygo.Separator(),
	}
	if runtime.GOOS == "darwin" {
		items = append(items, settingsMenuItem(), mygo.Separator())
	}
	return append(items,
		&mygo.MenuItem{Role: mygo.RoleServices},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleHide},
		&mygo.MenuItem{Role: mygo.RoleHideOthers},
		&mygo.MenuItem{Role: mygo.RoleUnhide},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
}

func fileMenuItems() []*mygo.MenuItem {
	items := make([]*mygo.MenuItem, 0, 4)
	if runtime.GOOS != "darwin" {
		items = append(items, settingsMenuItem(), mygo.Separator())
	}
	if runtime.GOOS == "darwin" {
		return append(items, &mygo.MenuItem{Role: mygo.RoleClose})
	}
	return append(items, &mygo.MenuItem{Role: mygo.RoleQuit})
}

func settingsMenuItem() *mygo.MenuItem {
	return &mygo.MenuItem{
		ID:          settingsMenuID,
		Label:       settingsMenuLabel,
		Accelerator: "CmdOrCtrl+,",
		Click:       func(*mygo.MenuItem, *mygo.Window) { OpenSettings() },
	}
}

func currentSettingsSession() *Session {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settingsSess
}

func settingsWindowAliveLocked() bool {
	if settingsWin == nil {
		return settingsOpen && !mygo.App.IsReady()
	}
	return !settingsWin.IsDestroyed()
}

func openNativeSettingsWindow(sess *Session) {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:     settingsWindowTitle,
		Width:     settingsWindowWidth,
		Height:    settingsWindowHeight,
		MinWidth:  420,
		MinHeight: 320,
		StateKey:  "settings",
		Content:   myui.View(SettingsView(sess)),
	})
	settingsMu.Lock()
	settingsWin = win
	settingsMu.Unlock()
	win.OnClosed(func() {
		settingsMu.Lock()
		if settingsWin == win {
			settingsWin = nil
			settingsOpen = false
		}
		settingsMu.Unlock()
	})
	focusSettingsWindow(win)
}

func focusSettingsWindow(win *mygo.Window) {
	if win == nil || win.IsDestroyed() {
		return
	}
	win.Show()
	win.Focus()
}

func resetSettingsForTest() {
	settingsMu.Lock()
	settingsSess = nil
	settingsWin = nil
	settingsOpen = false
	settingsCreates = 0
	settingsFocuses = 0
	settingsMu.Unlock()
}
