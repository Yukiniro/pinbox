package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func canvas(sess *Session, centerWidth func() float32) {
	myui.Column().Style(
		s.Grow(1),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
		s.BorderWidth(theme.PanelBorder),
		s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
		s.Radius(theme.PanelRadius),
		s.Padding(CanvasPad),
		s.Gap(12),
		s.Overflow(s.ClipX),
	).Children(func() {
		myui.Show(func() bool { return !sess.HasLibrary.Get() }, func() {
			onboarding(sess)
		}, func() {
			myui.Show(func() bool { return len(canvasAssets(sess)) == 0 }, func() {
				emptyLibrary()
			}, func() {
				assetMasonry(sess, centerWidth)
			})
		})
	})
}

// canvasAssets is the subset the waterfall consumes. Later filter/search
// work writes the narrowed list into sess.Assets.
func canvasAssets(sess *Session) []library.Asset {
	if sess == nil || sess.Assets == nil {
		return nil
	}
	return sess.Assets.Get()
}

func assetMasonry(sess *Session, centerWidth func() float32) {
	myui.Text(func() string {
		return fmt.Sprintf("%d 条资产", len(canvasAssets(sess)))
	}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	myui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Scroll)).Children(func() {
		myui.Dynamic(func() {
			assets := canvasAssets(sess)
			width := float32(0)
			if centerWidth != nil {
				width = centerWidth()
			}
			Waterfall(sess, assets, width)
		})
	})
}
