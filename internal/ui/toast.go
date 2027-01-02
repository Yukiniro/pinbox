package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

const (
	copyToastID      = "pinbox-copy"
	copyToastTimeout = 1500 * time.Millisecond
)

var copyToastMotion = &myui.Transition{
	Animation: myui.Animation{Duration: 180 * time.Millisecond, Ease: myui.EaseOut},
	Opacity:   true,
	Colors:    true,
}

// bindCopyToast places the lightweight copy toast over the workbench.
// Call it in the view before any copy action can fire.
func bindCopyToast() {
	myui.ToastViewportBase(func(v myui.Element) {
		v.PassThrough(true).Style(
			s.Position(s.Absolute),
			s.Left(16),
			s.Right(16),
			s.Bottom(16),
			s.Align(s.Center),
			s.Gap(8),
		)
	}, func(t myui.ToastParts) {
		t.Root.PassThrough(true).Style(
			s.Padding(8, 14),
			s.Radius(8),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, 0.12)}),
			myui.Animate(copyToastMotion),
			s.Enter(s.Opacity(0), s.Y(6)),
			s.Exit(s.Opacity(0), s.Y(4)),
		)
		myui.Text(t.Title).Style(s.FontSize(13), s.FontWeight(s.Medium))
	})
}

func copiedHexMessage(hex string) string {
	return "已复制 " + hex
}

func copiedPromptMessage(raw bool, hasVars bool) string {
	if raw {
		if !hasVars {
			return "已复制提示词全文"
		}
		return "已复制原始模板"
	}
	return "已复制填好的提示词"
}

// showCopyToast floats a short Orbit toast. It never takes focus and the
// area around it lets later clicks and shortcuts through.
func showCopyToast(message string) {
	if message == "" {
		return
	}
	defer func() { _ = recover() }()
	myui.Current().AddToast(myui.Toast{
		ID:      copyToastID,
		Title:   message,
		Timeout: copyToastTimeout,
	})
}
