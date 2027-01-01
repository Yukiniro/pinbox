package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func canvas(sess *Session) {
	myui.Column().Style(
		s.Grow(1),
		s.Height(s.Fill),
		s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
		s.BorderWidth(theme.PanelBorder),
		s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
		s.Radius(theme.PanelRadius),
		s.Padding(16),
		s.Gap(12),
	).Children(func() {
		myui.Show(func() bool { return !sess.HasLibrary.Get() }, func() {
			onboarding(sess)
		}, func() {
			myui.Show(func() bool { return len(sess.Assets.Get()) == 0 }, func() {
				emptyLibrary()
			}, func() {
				assetList(sess)
			})
		})
	})
}

func assetList(sess *Session) {
	myui.Text(func() string {
		return fmt.Sprintf("%d 条资产", len(sess.Assets.Get()))
	}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	myui.ScrollView().Style(s.Grow(1), s.Gap(8)).Children(func() {
		myui.For(sess.Assets, func(a library.Asset) string { return a.ID }, func(a library.Asset) {
			assetCard(a)
		})
	})
}

func assetCard(a library.Asset) {
	myui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(4),
		s.Radius(10),
		s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Card }),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
	).Children(func() {
		title := a.Title
		if title == "" {
			title = "未命名资产"
		}
		myui.Text(title).Style(s.FontWeight(s.Medium))
		myui.Text(kindLabel(a.Kind)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		if a.RelPath != "" {
			myui.Text(a.RelPath).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
		if a.Notes != "" {
			myui.Text(a.Notes).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		}
	})
}

func kindLabel(k library.Kind) string {
	switch k {
	case library.KindImage:
		return "图片"
	case library.KindVideo:
		return "视频"
	case library.KindText:
		return "文本"
	case library.KindDesign:
		return "设计资产"
	case library.KindPrompt:
		return "提示词"
	default:
		return string(k)
	}
}
