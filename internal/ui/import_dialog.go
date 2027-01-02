package ui

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

func importDialogs(sess *Session) {
	myui.Dialog(sess.ImportOpen, func(panel myui.Element) {
		panel.Label("导入文件")
		panel.Style(s.Width(520), s.Padding(20), s.Gap(10), s.Background(func() s.Color {
			return theme.Of(myui.Current().Theme()).Panel
		}))
		applyDialogMotion(panel)
		myui.Text("导入文件").Style(s.FontSize(16), s.FontWeight(s.Bold))
		myui.Text("标明类型，并可放入空间、加上标签。设计资产按图片收取，只是类型不同。").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		myui.Text(func() string {
			files := sess.PendingFiles.Get()
			if len(files) == 0 {
				return "没有待导入的文件"
			}
			names := make([]string, 0, len(files))
			for _, path := range files {
				names = append(names, filepath.Base(path))
			}
			return "待导入：" + joinComma(names)
		}).Style(s.FontSize(12), s.MaxLines(3))

		myui.Text("类型").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		myui.RadioGroup(func() {
			myui.Radio(sess.ImportKind, importKindAuto, importKindAuto)
			myui.Radio(sess.ImportKind, importKindImage, importKindImage)
			myui.Radio(sess.ImportKind, importKindVideo, importKindVideo)
			myui.Radio(sess.ImportKind, importKindText, importKindText)
			myui.Radio(sess.ImportKind, importKindDesign, importKindDesign)
		}).Style(s.Gap(8))

		myui.Text("空间").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		myui.TextInput(sess.ImportSpace).Placeholder("可选空间").Label("导入空间").Style(s.Width(s.Fill))
		myui.Text("标签").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		myui.TextInput(sess.ImportTags).Placeholder("多个标签用逗号分隔").Label("导入标签").Style(s.Width(s.Fill))

		myui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			myui.Button("取消导入").OnClick(sess.CancelImport)
			myui.PrimaryButton("导入到资料库").OnClick(sess.ConfirmImport)
		})
	})

	myui.Dialog(sess.TextOpen, func(panel myui.Element) {
		panel.Label("新建文本")
		panel.Style(s.Width(520), s.Padding(20), s.Gap(10), s.Background(func() s.Color {
			return theme.Of(myui.Current().Theme()).Panel
		}))
		applyDialogMotion(panel)
		myui.Text("新建文本").Style(s.FontSize(16), s.FontWeight(s.Bold))
		myui.Text("直接写下或粘贴一段文字，不必先存成文件。可以附一句出处。").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		myui.TextInput(sess.TextTitle).Placeholder("标题").Label("文本标题").Style(s.Width(s.Fill))
		myui.TextArea(sess.TextBody).Placeholder("正文").Label("文本正文").Style(s.Width(s.Fill), s.MinHeight(120))
		myui.TextInput(sess.TextSource).Placeholder("可选出处").Label("文本出处").Style(s.Width(s.Fill))
		myui.TextInput(sess.TextSpace).Placeholder("可选空间").Label("文本空间").Style(s.Width(s.Fill))
		myui.TextInput(sess.TextTags).Placeholder("多个标签用逗号分隔").Label("文本标签").Style(s.Width(s.Fill))
		myui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			myui.Button("取消文本").OnClick(func() { sess.TextOpen.Set(false) })
			myui.PrimaryButton("保存文本").OnClick(sess.SaveTextDraft)
		})
	})
}

func joinComma(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, part := range parts[1:] {
		out += "、" + part
	}
	return out
}
