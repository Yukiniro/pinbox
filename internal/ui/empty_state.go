package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"
)

func onboarding(sess *Session) {
	myui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(12),
	).Children(func() {
		myui.Text("还没有打开资料库").Style(s.FontSize(20), s.FontWeight(s.Bold))
		myui.Text("新建一个资料库，或打开已有的资料库文件夹。资料和索引都留在你选的文件夹里。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		myui.Show(func() bool { return sess.Notice.Get() != "" }, func() {
			myui.Text(sess.Notice).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		})
		myui.Row().Style(s.Gap(8)).Children(func() {
			myui.PrimaryButton("新建资料库").OnClick(sess.CreateFromPicker)
			myui.Button("打开资料库").OnClick(sess.OpenFromPicker)
		})
	})
}

func emptyLibrary() {
	myui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(10),
	).Children(func() {
		myui.Text("这个资料库还是空的").Style(s.FontSize(20), s.FontWeight(s.Bold))
		myui.Text("导入本地图片、视频、文本或提示词后，它们会出现在这里。空库不会放入示例内容。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
	})
}
