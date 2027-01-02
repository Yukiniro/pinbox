package ui

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

var bitmapCache sync.Map

func assetCard(sess *Session, a library.Asset) {
	title := strings.TrimSpace(a.Title)
	if title == "" {
		title = "未命名资产"
	}
	aspect := AssetAspect(a)
	myui.Column().
		Label("card:"+title).
		OnClick(func() {
			if sess != nil {
				sess.SelectAsset(a.ID)
			}
		}).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(cardPad),
			s.Gap(6),
			s.Radius(10),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if sess != nil && sess.SelectedID.Get() == a.ID {
					return theme.Of(myui.Current().Theme()).Select
				}
				return theme.Of(myui.Current().Theme()).Card
			}),
			s.BorderWidth(cardBorder),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
			s.Overflow(s.Clip),
		).
		Children(func() {
			myui.Box().
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.AspectRatio(aspect),
					s.Radius(8),
					s.Overflow(s.Clip),
					s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Select }),
				).
				Children(func() {
					if bmp := assetBitmap(sess, a); bmp != nil {
						myui.Image(bmp).Fit(myui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						return
					}
					myui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Padding(8),
						s.Gap(4),
					).Children(func() {
						myui.Text(kindLabel(a.Kind)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						if excerpt := cardExcerpt(a); excerpt != "" {
							myui.Text(excerpt).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(4))
						}
					})
				})
			myui.Text(title).Style(s.FontWeight(s.Medium), s.MaxLines(2), s.MinWidth(0))
			myui.Text(kindLabel(a.Kind)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			if a.Notes != "" {
				myui.Text(a.Notes).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
		})
}

func cardExcerpt(a library.Asset) string {
	if a.Kind != library.KindText && a.Kind != library.KindPrompt {
		return ""
	}
	body := strings.TrimSpace(a.Body)
	if body == "" {
		return ""
	}
	return body
}

func assetBitmap(sess *Session, a library.Asset) *myui.Bitmap {
	if a.Kind != library.KindImage && a.Kind != library.KindDesign && a.Kind != library.KindVideo {
		return nil
	}
	if sess == nil || a.RelPath == "" {
		return nil
	}
	lib := sess.Library()
	if lib == nil {
		return nil
	}
	abs := filepath.Join(lib.Root(), filepath.FromSlash(a.RelPath))
	if cached, ok := bitmapCache.Load(abs); ok {
		bmp, _ := cached.(*myui.Bitmap)
		return bmp
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		bitmapCache.Store(abs, (*myui.Bitmap)(nil))
		return nil
	}
	bmp, err := myui.DecodeBitmap(data)
	if err != nil {
		bitmapCache.Store(abs, (*myui.Bitmap)(nil))
		return nil
	}
	bitmapCache.Store(abs, bmp)
	return bmp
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
