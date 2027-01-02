package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

const compactWindowHeight = 820

func sidebar(sess *Session, windowHeight func() float32) {
	compact := func() bool {
		h := windowHeight()
		return h > 0 && h <= compactWindowHeight
	}
	myui.Column().Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Padding(func() float32 {
			if compact() {
				return 4
			}
			return 8
		}),
		s.Gap(func() float32 {
			if compact() {
				return 4
			}
			return 10
		}),
		s.Overflow(s.Clip),
	).Children(func() {
		myui.Text("Pinbox").Style(s.FontSize(16), s.FontWeight(s.Bold), s.NoShrink(true))
		myui.Show(sess.HasLibrary, func() {
			myui.Column().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
				myui.Text(sess.LibraryName).Style(s.FontWeight(s.Medium), s.MaxLines(1))
				myui.Text(sess.LibraryPath).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(func() int {
						if compact() {
							return 1
						}
						return 3
					}),
				)
			})
		}, func() {
			myui.Text("尚未打开资料库").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		})

		myui.Button("新建资料库").OnClick(sess.CreateFromPicker)
		myui.Button("打开资料库").OnClick(sess.OpenFromPicker)

		myui.Show(sess.HasLibrary, func() {
			myui.ScrollView().
				Label("侧栏筛选").
				Style(
					s.Grow(1),
					s.MinHeight(0),
					s.MaxHeight(func() float32 { return facetScrollHeight(windowHeight(), compact()) }),
					s.Gap(func() float32 {
						if compact() {
							return 0
						}
						return 2
					}),
				).
				ScrollSnap(s.SnapMandatory).
				Children(func() {
					navSection("类型", compact)
					myui.For(func() []library.FacetCount { return sess.Facets.Get().Kinds }, facetKey, func(item library.FacetCount) {
						navItem(item.Label, item.Count, func() bool { return sess.Kind.Get() == item.Value }, func() {
							sess.SelectKind(item.Value)
						}, compact)
					})

					navSection("空间", compact)
					myui.Show(func() bool { return len(sess.Facets.Get().Spaces) == 0 }, func() {
						myui.Text("导入后显示空间").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Height(navRowHeight(compact)))
					}, func() {
						myui.For(func() []library.FacetCount { return sess.Facets.Get().Spaces }, facetKey, func(item library.FacetCount) {
							navItem(item.Label, item.Count, func() bool { return sess.Space.Get() == item.Value }, func() {
								sess.SelectSpace(item.Value)
							}, compact)
						})
					})

					navSection("标签", compact)
					myui.Show(func() bool { return len(sess.Facets.Get().Tags) == 0 }, func() {
						myui.Text("导入后显示标签").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Height(navRowHeight(compact)))
					}, func() {
						myui.For(func() []library.FacetCount { return sess.Facets.Get().Tags }, facetKey, func(item library.FacetCount) {
							navItem(item.Label, item.Count, func() bool { return sess.Tag.Get() == item.Value }, func() {
								sess.SelectTag(item.Value)
							}, compact)
						})
					})

					navSection("颜色", compact)
					myui.Show(func() bool { return len(sess.Facets.Get().Colors) == 0 }, func() {
						myui.Text("导入后显示颜色").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Height(navRowHeight(compact)))
					}, func() {
						myui.For(func() []library.FacetCount { return sess.Facets.Get().Colors }, facetKey, func(item library.FacetCount) {
							navItem(item.Label, item.Count, func() bool { return sess.Color.Get() == item.Value }, func() {
								sess.SelectColor(item.Value)
							}, compact)
						})
					})
				})
		})

		myui.Show(func() bool { return !sess.HasLibrary.Get() }, func() {
			myui.Box().Style(s.Grow(1), s.MinHeight(0))
		})
		themeToggle(sess)
		settingsGear(sess)
	})
}

func navSection(title string, compact func() bool) {
	myui.Text(title).Style(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(func() s.Edges {
			if compact() {
				return s.Pad(4, 4, 0, 4)
			}
			return s.Pad(8, 4, 0, 4)
		}),
		s.NoShrink(true),
		s.Height(24),
		s.SnapAlign(s.Start),
	)
}

func navItem(label string, count int, selected func() bool, onClick func(), compact func() bool) {
	myui.Row().
		Label(label).
		OnClick(onClick).
		Style(
			s.Width(s.Fill),
			s.Height(navRowHeight(compact)),
			s.Padding(func() s.Edges {
				if compact() {
					return s.Pad(2, 8)
				}
				return s.Pad(6, 10)
			}),
			s.Gap(8),
			s.Radius(8),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Cursor(s.CursorPointer),
			s.SnapAlign(s.Start),
			s.Background(func() s.Color {
				if !selected() {
					return s.RGBA(0, 0, 0, 0)
				}
				return theme.Of(myui.Current().Theme()).Select
			}),
		).Children(func() {
		myui.Text(label).Style(s.Grow(1), s.MaxLines(1), s.FontSize(func() float32 {
			if compact() {
				return 12
			}
			return 13
		}))
		myui.Text(fmt.Sprintf("%d", count)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	})
}

func navRowHeight(compact func() bool) func() float32 {
	return func() float32 {
		if compact() {
			return 24
		}
		return 30
	}
}

func facetKey(item library.FacetCount) string {
	if item.Value != "" {
		return item.Value
	}
	return item.Label
}

func facetScrollHeight(windowH float32, compact bool) float32 {
	slot := float32(32)
	top := float32(188)
	bottom := float32(124)
	if compact {
		slot = 24
		top = 156
		bottom = 116
	}
	avail := windowH - top - bottom
	if avail < slot {
		return slot
	}
	n := int(avail / slot)
	if n < 1 {
		n = 1
	}
	return float32(n) * slot
}
