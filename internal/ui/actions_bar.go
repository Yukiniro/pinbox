package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

func actionsBar(sess *Session) {
	myui.Show(sess.HasLibrary, func() {
		myui.Row().Style(
			s.Width(s.Fill),
			s.Padding(8, 10),
			s.Gap(8),
			s.Align(s.Center),
			s.Radius(theme.PanelRadius),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
			s.BorderWidth(theme.PanelBorder),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
		).Children(func() {
			myui.PrimaryButton("导入").OnClick(sess.ImportFromPicker)
			myui.Button("新建文本").OnClick(sess.OpenTextDraft)
			myui.Button("新建提示词").OnClick(sess.OpenNewPrompt)
			myui.Button("打开提示词").OnClick(sess.OpenPromptPicker)
			myui.Show(sess.DropHint, func() {
				myui.Text("松开以导入文件").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}, func() {
				myui.Text("可拖入图片、视频或文本，也可直接写下摘录和提示词。").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			})
		})
	})
}
