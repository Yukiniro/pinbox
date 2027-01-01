package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func promptDialogs(sess *Session) {
	myui.Dialog(sess.PromptPickOpen, func(panel myui.Element) {
		panel.Label("打开提示词")
		panel.Style(s.Width(480), s.Padding(20), s.Gap(10), s.Background(func() s.Color {
			return theme.Of(myui.Current().Theme()).Panel
		}))
		myui.Text("打开提示词").Style(s.FontSize(16), s.FontWeight(s.Bold))
		myui.Show(func() bool { return len(sess.PromptItems.Get()) == 0 }, func() {
			myui.Text("还没有提示词。可以先新建一条。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}, func() {
			myui.ScrollView().Style(s.MaxHeight(280), s.Gap(6)).Children(func() {
				myui.For(sess.PromptItems, func(p library.Prompt) string { return p.ID }, func(p library.Prompt) {
					title := p.Title
					if title == "" {
						title = "未命名提示词"
					}
					myui.Button(title).OnClick(func() { sess.OpenPrompt(p.ID) })
				})
			})
		})
		myui.Row().Style(s.Justify(s.End)).Children(func() {
			myui.Button("关闭提示词列表").OnClick(func() { sess.PromptPickOpen.Set(false) })
		})
	})

	myui.Dialog(sess.PromptOpen, func(panel myui.Element) {
		panel.Label("提示词编辑")
		panel.Style(s.Width(560), s.Padding(20), s.Gap(10), s.Background(func() s.Color {
			return theme.Of(myui.Current().Theme()).Panel
		}))
		myui.Text(func() string {
			if sess.PromptID.Get() == "" {
				return "新建提示词"
			}
			return "编辑提示词"
		}).Style(s.FontSize(16), s.FontWeight(s.Bold))
		myui.Text("变量用双层花括号标出，例如 {{产品名}}。没有变量的原文会按原样保存。").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))

		myui.ScrollView().Style(s.MaxHeight(520), s.Gap(8)).Children(func() {
			myui.TextInput(sess.PromptTitle).Placeholder("标题").Label("提示词标题").Style(s.Width(s.Fill))
			myui.TextArea(sess.PromptBody).Placeholder("正文").Label("提示词正文").Style(s.Width(s.Fill), s.MinHeight(120))
			myui.TextInput(sess.PromptSpace).Placeholder("可选空间").Label("提示词空间").Style(s.Width(s.Fill))
			myui.TextInput(sess.PromptTags).Placeholder("多个标签用逗号分隔").Label("提示词标签").Style(s.Width(s.Fill))

			myui.Show(func() bool { return len(library.ParseVariables(sess.PromptBody.Get())) > 0 }, func() {
				myui.Text("填写变量").Style(s.FontWeight(s.Medium))
				myui.For(func() []string { return library.ParseVariables(sess.PromptBody.Get()) }, func(name string) string { return name }, func(name string) {
					myui.Text(name).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					myui.TextInput(sess.PromptVarSignal(name)).Placeholder(name).Label("变量" + name).Style(s.Width(s.Fill))
				})
				myui.Row().Style(s.Gap(8)).Children(func() {
					myui.Button("复制填好的结果").OnClick(func() { copyPrompt(sess, false) })
					myui.Button("复制原始模板").OnClick(func() { copyPrompt(sess, true) })
				})
			}, func() {
				myui.Button("复制全文").OnClick(func() { copyPrompt(sess, true) })
			})
		})

		myui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			myui.Button("关闭提示词").OnClick(func() { sess.PromptOpen.Set(false) })
			myui.PrimaryButton("保存提示词").OnClick(sess.SavePrompt)
		})
	})
}

// copyPrompt writes the reusable fill/copy result to the clipboard.
// Wave 3 inspector can call the same helper with library.PromptCopyText.
func copyPrompt(sess *Session, raw bool) {
	text := sess.PromptClipboardText(raw)
	myui.Current().WriteClipboard(text)
	if raw {
		if len(sess.CurrentPrompt().Variables) == 0 {
			sess.Notice.Set("已复制提示词全文。")
		} else {
			sess.Notice.Set("已复制原始模板。")
		}
		return
	}
	sess.Notice.Set("已复制填好的提示词。")
}
