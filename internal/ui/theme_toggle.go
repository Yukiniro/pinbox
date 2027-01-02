package ui

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/theme"
)

var (
	appearancePref     atomic.Value
	nativeAppearanceOn sync.Once
)

func init() {
	appearancePref.Store(config.ThemeSystem)
}

func appearanceChoice(sess *Session, label, value, access string) {
	myui.Row().
		Label(access).
		OnClick(func() { sess.ChooseTheme(value) }).
		Style(
			s.Grow(1),
			s.Height(32),
			s.Padding(4, 8),
			s.Radius(8),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if appearanceSelected(sess, value) {
					return theme.Of(myui.Current().Theme()).Select
				}
				return s.RGBA(0, 0, 0, 0)
			}),
		).
		Children(func() {
			myui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium))
		})
}

func appearanceSelected(sess *Session, value string) bool {
	if sess == nil {
		return config.NormalizeTheme("") == value
	}
	return config.NormalizeTheme(sess.Theme.Get()) == value
}

// bindAppearance applies the saved system, light or dark theme and keeps
// the native titlebar in step when Settings changes the preference.
func bindAppearance(sess *Session) {
	watchNativeAppearance()
	applySessionAppearance(sess)
	if sess == nil {
		return
	}
	myui.Watch(func() string { return sess.Theme.Get() }, func(string, string) {
		applySessionAppearance(sess)
	})
}

func applySessionAppearance(sess *Session) {
	name := config.ThemeSystem
	if sess != nil {
		name = config.NormalizeTheme(sess.Theme.Peek())
	}
	appearancePref.Store(name)
	c := myui.Current()
	switch name {
	case config.ThemeDark:
		c.SetTheme(theme.Dark())
		SyncTitlebarAppearance(true)
		applyNativeThemeSource(config.ThemeDark)
	case config.ThemeLight:
		c.SetTheme(theme.Light())
		SyncTitlebarAppearance(false)
		applyNativeThemeSource(config.ThemeLight)
	default:
		c.SetThemes(theme.Light(), theme.Dark())
		dark := c.Theme() != nil && c.Theme().Dark
		recordTitlebarAppearance(dark)
		applyNativeThemeSource(config.ThemeSystem)
	}
}

func currentAppearancePref() string {
	if v, ok := appearancePref.Load().(string); ok && v != "" {
		return config.NormalizeTheme(v)
	}
	return config.ThemeSystem
}

func watchNativeAppearance() {
	if !nativeAppearance.Load() {
		return
	}
	nativeAppearanceOn.Do(func() {
		mygo.Theme.OnUpdated(syncTitlebarFromNativeAppearance)
	})
}

func syncTitlebarFromNativeAppearance() {
	if currentAppearancePref() != config.ThemeSystem {
		return
	}
	recordTitlebarAppearance(mygo.Theme.IsDark())
}
