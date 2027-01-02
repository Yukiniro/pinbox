package ui

import (
	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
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
		myui.Show(sess.HasLibrary, func() {
			myui.Text(sess.LibraryName).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontSize(16),
				s.FontWeight(s.Medium),
				s.MaxLines(1),
				s.NoShrink(true),
			)
		}, func() {
			myui.Text("尚未打开资料库").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.MaxLines(1),
				s.NoShrink(true),
			)
		})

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
					myui.For(func() []string { return visibleKindValues(sess) }, kindNavKey, func(value string) {
						myui.Column().Style(append([]s.Attr{s.Width(s.Fill), s.NoShrink(true)}, listMotion()...)...).Children(func() {
							kindNavItem(value, sess, compact)
						})
					})

					tagSection(sess, compact)
				})
		})

		myui.Show(func() bool { return !sess.HasLibrary.Get() }, func() {
			myui.Box().Style(s.Grow(1), s.MinHeight(0))
		})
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

func tagSection(sess *Session, compact func() bool) {
	myui.Show(func() bool { return len(visibleTagFacets(sess)) > 0 }, func() {
		navSection("标签", compact)
		myui.For(func() []string { return visibleTagValues(sess) }, tagNavKey, func(value string) {
			myui.Column().Style(append([]s.Attr{s.Width(s.Fill), s.NoShrink(true)}, listMotion()...)...).Children(func() {
				tagNavItem(value, sess, compact)
			})
		})
	})
}

func navItem(label string, count func() int, selected func() bool, onClick func(), compact func() bool) {
	navRow(label, count, selected, onClick, compact)
}

func kindNavItem(value string, sess *Session, compact func() bool) {
	label := kindNavLabel(value)
	navItem(label, func() int { return kindFacetCount(sess, value) }, func() bool { return sess.Kind.Get() == value }, func() {
		sess.SelectKind(value)
	}, compact)
}

func tagNavItem(value string, sess *Session, compact func() bool) {
	navItem(value, func() int { return tagFacetCount(sess, value) }, func() bool { return sess.Tag.Get() == value }, func() {
		sess.SelectTag(value)
	}, compact)
}

func navRow(label string, count func() int, selected func() bool, onClick func(), compact func() bool) {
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
		).
		Style(navChrome(selected)...).
		Children(func() {
			myui.Text(label).Style(s.Grow(1), s.MaxLines(1), s.FontSize(func() float32 {
				if compact() {
					return 12
				}
				return 13
			}))
			countLabel(count)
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

func kindNavKey(value string) string {
	if value != "" {
		return value
	}
	return "全部"
}

func tagNavKey(value string) string { return value }

func kindNavLabel(value string) string {
	if value == "" {
		return "全部"
	}
	return kindTitle(library.Kind(value))
}

func visibleKindValues(sess *Session) []string {
	items := visibleKindFacets(sess)
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Value)
	}
	return out
}

func visibleTagValues(sess *Session) []string {
	items := visibleTagFacets(sess)
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Value)
	}
	return out
}

func kindFacetCount(sess *Session, value string) int {
	for _, item := range sess.Facets.Get().Kinds {
		if item.Value == value {
			return item.Count
		}
	}
	return 0
}

func tagFacetCount(sess *Session, value string) int {
	for _, item := range sess.Facets.Get().Tags {
		if item.Value == value {
			return item.Count
		}
	}
	return 0
}

// visibleKindFacets hides unselected types that would return no assets.
// 「全部」stays while the current search and tag still match
// something, and a selected type stays even at count 0 so it can be cleared.
func visibleKindFacets(sess *Session) []library.FacetCount {
	selected := sess.Kind.Get()
	kinds := sess.Facets.Get().Kinds
	out := make([]library.FacetCount, 0, len(kinds))
	for _, item := range kinds {
		if item.Value == "" {
			if item.Count > 0 || selected == "" {
				out = append(out, item)
			}
			continue
		}
		if item.Count > 0 || item.Value == selected {
			out = append(out, item)
		}
	}
	return out
}

// visibleTagFacets lists real tags whose current count is greater than 0.
// Zero-count tags never render, including a previously selected tag.
func visibleTagFacets(sess *Session) []library.FacetCount {
	tags := sess.Facets.Get().Tags
	out := make([]library.FacetCount, 0, len(tags))
	for _, item := range tags {
		if item.Count > 0 {
			out = append(out, item)
		}
	}
	return out
}

func facetScrollHeight(windowH float32, compact bool) float32 {
	slot := float32(32)
	top := float32(72)
	bottom := float32(56)
	if compact {
		slot = 24
		top = 56
		bottom = 48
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
