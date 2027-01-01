package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

func sidebar(sess *Session) {
	myui.Column().Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Padding(8),
		s.Gap(10),
	).Children(func() {
		myui.Text("Pinbox").Style(s.FontSize(16), s.FontWeight(s.Bold))
		myui.Show(sess.HasLibrary, func() {
			myui.Column().Style(s.Gap(2)).Children(func() {
				myui.Text(sess.LibraryName).Style(s.FontWeight(s.Medium))
				myui.Text(sess.LibraryPath).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(3),
				)
			})
		}, func() {
			myui.Text("尚未打开资料库").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})

		myui.Button("新建资料库").OnClick(sess.CreateFromPicker)
		myui.Button("打开资料库").OnClick(sess.OpenFromPicker)

		myui.Show(sess.HasLibrary, func() {
			navSection("类型")
			navItem("全部", true)
			navSection("空间")
			myui.Text("导入后显示空间").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			navSection("标签")
			myui.Text("导入后显示标签").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func navSection(title string) {
	myui.Text(title).Style(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(8, 4, 0, 4),
	)
}

func navItem(label string, selected bool) {
	myui.Text(label).Style(
		s.Padding(6, 10),
		s.Radius(8),
		s.Background(func() s.Color {
			if !selected {
				return s.RGBA(0, 0, 0, 0)
			}
			return theme.Of(myui.Current().Theme()).Select
		}),
	)
}
