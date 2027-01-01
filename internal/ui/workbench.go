package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

// View is the window content. The workbench follows the system appearance
// with the Orbit light and dark palettes.
func View(sess *Session) func() {
	return func() {
		c := myui.Current()
		c.SetThemes(theme.Light(), theme.Dark())
		workbench(sess)
	}
}

func workbench(sess *Session) {
	myui.Themed(func() *myui.Theme { return myui.Current().Theme() }).
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		Children(func() {
			myui.Row().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Chrome }),
				s.Padding(12),
				s.Gap(12),
			).Children(func() {
				sidebar(sess)
				myui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(8)).Children(func() {
					statusLine(sess)
					canvas(sess)
				})
			})
		})
}

func statusLine(sess *Session) {
	myui.Show(func() bool { return sess.Error.Get() != "" }, func() {
		myui.Text(sess.Error).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
	})
	myui.Show(func() bool { return sess.Notice.Get() != "" && sess.Error.Get() == "" }, func() {
		myui.Text(sess.Notice).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
