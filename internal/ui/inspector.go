package ui

import (
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

func inspectorSlot(sess *Session, chrome *InspectorChrome, occ *myui.Animated) {
	width := chromeWidth(chrome)
	myui.Column().
		Style(
			s.Width(func() float32 {
				if occ == nil {
					return width
				}
				return occ.Get()
			}),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Overflow(s.Clip),
		).
		Children(func() {
			myui.Row().Style(
				s.Width(func() float32 {
					if occ == nil {
						return width
					}
					return occ.Get()
				}),
				s.Height(s.Fill),
				s.Justify(s.End),
				s.Overflow(s.Clip),
			).Children(func() {
				myui.Show(func() bool { return chrome != nil && chrome.Open.Get() }, func() {
					inspector(sess, chrome)
				})
			})
		})
}

func inspector(sess *Session, chrome *InspectorChrome) {
	width := chromeWidth(chrome)
	style := []s.Attr{
		s.Width(width),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
		s.BorderWidth(theme.PanelBorder),
		s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
		s.Radius(theme.PanelRadius),
		s.Padding(10),
		s.Gap(8),
		s.Overflow(s.Clip),
	}
	style = append(style, inspectorMotion()...)
	myui.Column().
		Label("inspector-slot").
		Style(style...).
		Children(func() {
			myui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				myui.Text(func() string {
					title := strings.TrimSpace(sess.InspectorAsset.Get().Title)
					if title == "" {
						return "检视器"
					}
					return title
				}).Style(s.Grow(1), s.FontWeight(s.Medium), s.MaxLines(2), s.MinWidth(0))
				myui.Button("关闭检视器").OnClick(sess.CloseInspector)
			})
			myui.Show(func() bool { return sess.SelectedID.Get() == "" }, func() {
				myui.Text("点一张卡片，在这里查看预览、主色、标签和备注。").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
			}, func() {
				myui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(10)).Children(func() {
					myui.Dynamic(func() {
						inspectorBody(sess, sess.InspectorAsset.Get())
					})
				})
			})
		})
}

func inspectorBody(sess *Session, a library.Asset) {
	inspectorPreview(sess, a)
	if a.Kind == library.KindPrompt {
		inspectorPrompt(sess, a)
	}
	inspectorMeta(a)
	inspectorPalette(sess, a)
	inspectorTags(sess, a)
	inspectorNotes(sess)
	if a.Kind == library.KindText {
		myui.Text("正文").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		myui.Text(a.Body).Style(s.FontSize(13), s.MaxLines(12))
	}
	myui.Show(func() bool { return sess.InspectorHint.Get() != "" }, func() {
		myui.Text(sess.InspectorHint).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
	})
}

func inspectorPreview(sess *Session, a library.Asset) {
	myui.Box().
		Label("inspector-preview").
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(168),
			s.Radius(8),
			s.Overflow(s.Clip),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Select }),
			s.Align(s.Center),
			s.Justify(s.Center),
		).
		Children(func() {
			switch a.Kind {
			case library.KindVideo:
				inspectorVideo(sess, a)
			case library.KindImage, library.KindDesign:
				if bmp := inspectorBitmap(sess, a); bmp != nil {
					myui.Image(bmp).Fit(myui.Contain).Label("inspector-image").Style(s.Width(s.Fill), s.Height(s.Fill))
					return
				}
				myui.Text("无法读取这张图片。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			default:
				excerpt := strings.TrimSpace(a.Body)
				if excerpt == "" {
					excerpt = kindLabel(a.Kind)
				}
				myui.Text(excerpt).Style(s.FontSize(13), s.Padding(10), s.MaxLines(8))
			}
		})
}

func inspectorMeta(a library.Asset) {
	myui.Text("信息").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	metaLine("类型", kindLabel(a.Kind))
	space := strings.TrimSpace(a.SpaceName)
	if space == "" {
		space = "未分空间"
	}
	metaLine("空间", space)
	path := strings.TrimSpace(a.RelPath)
	if path == "" {
		path = "无文件"
	}
	metaLine("文件", path)
	if dim := library.FormatDimensions(a.Width, a.Height); dim != "" {
		metaLine("尺寸", dim)
	}
	if dur := library.FormatDurationMS(a.DurationMS); dur != "" {
		metaLine("时长", dur)
	}
}

func metaLine(label, value string) {
	myui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
		myui.Text(label).Style(s.Width(40), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		myui.Text(value).Style(s.Grow(1), s.FontSize(12), s.MaxLines(3), s.MinWidth(0))
	})
}

func inspectorPalette(sess *Session, a library.Asset) {
	myui.Text("主色").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	if len(a.DominantColors) == 0 {
		myui.Text("这条资产还没有可提取的主色。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		return
	}
	myui.Column().Style(s.Gap(6)).Children(func() {
		for _, hex := range a.DominantColors {
			color := hex
			myui.Row().
				Label("swatch:"+color).
				OnClick(func() { sess.CopyInspectorHex(color) }).
				Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Padding(4, 2), s.Radius(6)).
				Children(func() {
					myui.Box().Style(
						s.Width(18),
						s.Height(18),
						s.Radius(4),
						s.NoShrink(true),
						s.Background(s.Hex(color)),
						s.BorderWidth(1),
						s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
					)
					myui.Text(color).Style(s.FontSize(12), s.Grow(1))
				})
		}
	})
}

func inspectorTags(sess *Session, a library.Asset) {
	myui.Text("标签").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	if len(a.Tags) == 0 {
		myui.Text("还没有标签。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	} else {
		myui.Column().Style(s.Gap(4)).Children(func() {
			for _, tag := range a.Tags {
				name := tag.Name
				myui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					myui.Text(name).Style(s.Grow(1), s.FontSize(12), s.MaxLines(1))
					myui.Button("去掉 " + name).OnClick(func() { sess.RemoveInspectorTag(name) })
				})
			}
		})
	}
	myui.TextInput(sess.InspectorTagDraft).Placeholder("新标签").Label("新标签").Style(s.Width(s.Fill))
	myui.Button("添加标签").OnClick(sess.AddInspectorTag)
}

func inspectorNotes(sess *Session) {
	myui.Text("备注").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	myui.TextArea(sess.InspectorNotes).
		Placeholder("写下备注").
		Label("检视备注").
		OnChange(sess.SaveInspectorNotes).
		Style(s.Width(s.Fill), s.MinHeight(56), s.MaxHeight(88))
	myui.Button("保存备注").OnClick(func() {
		sess.SaveInspectorNotes()
		sess.InspectorHint.Set("已保存备注。")
		_ = sess.ReloadAssets()
	})
}

func inspectorPrompt(sess *Session, a library.Asset) {
	p := library.AsPrompt(a)
	myui.Text("提示词").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	myui.Text(p.Body).Style(s.FontSize(13), s.MaxLines(8))
	if len(p.Variables) == 0 {
		myui.Button("复制全文").OnClick(func() { sess.copyInspectorPrompt(true) })
		return
	}
	myui.Text("填写变量").Style(s.FontWeight(s.Medium), s.FontSize(12))
	for _, name := range p.Variables {
		varName := name
		myui.Text(varName).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		myui.TextInput(sess.InspectorPromptVarSignal(varName)).
			Placeholder(varName).
			Label("检视变量" + varName).
			Style(s.Width(s.Fill))
	}
	myui.Row().Style(s.Gap(8)).Children(func() {
		myui.Button("复制填好的结果").OnClick(func() { sess.copyInspectorPrompt(false) })
		myui.Button("复制原始模板").OnClick(func() { sess.copyInspectorPrompt(true) })
	})
}

func inspectorBitmap(sess *Session, a library.Asset) *myui.Bitmap {
	if sess == nil || a.RelPath == "" {
		return nil
	}
	lib := sess.Library()
	if lib == nil {
		return nil
	}
	abs := filepath.Join(lib.Root(), filepath.FromSlash(a.RelPath))
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil
	}
	bmp, err := myui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return bmp
}

func inspectorSizeLabel(a library.Asset) string {
	parts := make([]string, 0, 2)
	if dim := library.FormatDimensions(a.Width, a.Height); dim != "" {
		parts = append(parts, dim)
	}
	if dur := library.FormatDurationMS(a.DurationMS); dur != "" {
		parts = append(parts, dur)
	}
	return strings.Join(parts, " · ")
}

func inspectorVideoCaption(sess *Session, a library.Asset) string {
	if err := sess.InspectorVideoErr.Get(); err != "" {
		return err
	}
	if caption := inspectorSizeLabel(a); caption != "" {
		return caption
	}
	if p := sess.videoPlayer; p != nil {
		w, h := p.Size()
		if dim := library.FormatDimensions(w, h); dim != "" {
			if d := p.Duration(); d > 0 {
				return dim + " · " + library.FormatDurationMS(int(d.Milliseconds()))
			}
			return dim
		}
	}
	return "正在打开视频…"
}
