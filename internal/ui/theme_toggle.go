package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func themeToggle(sess *Session) {
	myui.Column().
		Label("外观切换").
		Style(s.Width(s.Fill), s.Gap(6), s.NoShrink(true), s.Padding(4, 0, 0, 0)).
		Children(func() {
			myui.Text("外观").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
			myui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				themeChoice(sess, "浅色", config.ThemeLight, "浅色外观")
				themeChoice(sess, "暗色", config.ThemeDark, "暗色外观")
			})
		})
}

func themeChoice(sess *Session, label, value, access string) {
	myui.Row().
		Label(access).
		OnClick(func() { sess.ChooseTheme(value) }).
		Style(
			s.Grow(1),
			s.Height(28),
			s.Padding(4, 8),
			s.Radius(8),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if themeSelected(sess, value) {
					return theme.Of(myui.Current().Theme()).Select
				}
				return s.RGBA(0, 0, 0, 0)
			}),
		).
		Children(func() {
			myui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium))
		})
}

func themeSelected(sess *Session, value string) bool {
	chosen := config.NormalizeTheme(sess.Theme.Get())
	if chosen != "" {
		return chosen == value
	}
	dark := myui.Current().Theme() != nil && myui.Current().Theme().Dark
	if value == config.ThemeDark {
		return dark
	}
	return !dark
}

// bindAppearance applies the saved light or dark theme and keeps the
// native titlebar in step when the sidebar toggle changes it.
func bindAppearance(sess *Session) {
	applySessionAppearance(sess)
	myui.Watch(func() string { return sess.Theme.Get() }, func(string, string) {
		applySessionAppearance(sess)
	})
}

func applySessionAppearance(sess *Session) {
	c := myui.Current()
	switch config.NormalizeTheme(sess.Theme.Peek()) {
	case config.ThemeDark:
		c.SetTheme(theme.Dark())
		SyncTitlebarAppearance(true)
	case config.ThemeLight:
		c.SetTheme(theme.Light())
		SyncTitlebarAppearance(false)
	default:
		c.SetThemes(theme.Light(), theme.Dark())
		if c.Theme() != nil {
			SyncTitlebarAppearance(c.Theme().Dark)
		}
	}
}
