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
		myui.Text("找不到存储位置").Style(s.FontSize(20), s.FontWeight(s.Bold))
		myui.Text("已配置的存储位置无法访问。请重新连接，或选择已有的存储。Pinbox 不会在原位置创建空存储。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		myui.Show(func() bool { return sess != nil && sess.LibraryPath.Get() != "" }, func() {
			myui.Text(func() string {
				if sess == nil {
					return ""
				}
				return sess.LibraryPath.Get()
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2)).TruncateMiddle()
		})
		myui.Show(func() bool { return sess != nil && sess.Notice.Get() != "" }, func() {
			myui.Text(sess.Notice).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		})
		myui.Row().Style(s.Gap(8)).Children(func() {
			myui.PrimaryButton("重新连接").OnClick(func() {
				if sess != nil {
					sess.ReconnectStorage()
				}
			})
			myui.Button("选择已有存储…").OnClick(func() {
				if sess != nil {
					sess.OpenExistingStorageFromPicker()
				}
			})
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
		myui.Text("还没有资产").Style(s.FontSize(20), s.FontWeight(s.Bold))
		myui.Text("导入本地图片、视频、文本或提示词后，它们会出现在这里。空存储不会放入示例内容。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
	})
}
