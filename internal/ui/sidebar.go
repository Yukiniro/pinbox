package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

const (
	collectionSpace = "space"
	collectionTag   = "tag"
)

// collectionFacet is one row in the flat 集合 list. Spaces come first,
// then tags, so a space and a tag that share a name stay distinct.
type collectionFacet struct {
	Source string
	library.FacetCount
}

var (
	spaceIcon = myui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></svg>`))
	tagIcon   = myui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12.586 2.586A2 2 0 0 0 11.172 2H4a2 2 0 0 0-2 2v7.172a2 2 0 0 0 .586 1.414l8.704 8.704a2.426 2.426 0 0 0 3.42 0l6.58-6.58a2.426 2.426 0 0 0 0-3.42z"/><circle cx="7.5" cy="7.5" r=".5" fill="currentColor"/></svg>`))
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
					myui.For(func() []library.FacetCount { return visibleKindFacets(sess) }, facetKey, func(item library.FacetCount) {
						navItem(item.Label, item.Count, func() bool { return sess.Kind.Get() == item.Value }, func() {
							sess.SelectKind(item.Value)
						}, compact)
					})

					collectionSection(sess, compact)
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

func collectionSection(sess *Session, compact func() bool) {
	myui.Show(func() bool { return len(visibleCollectionFacets(sess)) > 0 }, func() {
		myui.Row().
			Label("集合").
			OnClick(func() { sess.CollectionsOpen.Set(!sess.CollectionsOpen.Peek()) }).
			Style(
				s.Width(s.Fill),
				s.Height(24),
				s.Padding(func() s.Edges {
					if compact() {
						return s.Pad(4, 4, 0, 4)
					}
					return s.Pad(8, 4, 0, 4)
				}),
				s.Gap(6),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				s.SnapAlign(s.Start),
			).
			Children(func() {
				myui.Text("集合").Style(
					s.Grow(1),
					s.FontSize(11),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.TextMuted),
				)
				myui.Text(func() string {
					if sess.CollectionsOpen.Get() {
						return "▾"
					}
					return "▸"
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			})
		myui.Show(func() bool { return sess.CollectionsOpen.Get() }, func() {
			myui.For(func() []collectionFacet { return visibleCollectionFacets(sess) }, collectionKey, func(item collectionFacet) {
				collectionNavItem(item, sess, compact)
			})
		})
	})
}

func navItem(label string, count int, selected func() bool, onClick func(), compact func() bool) {
	navRow(label, label, nil, count, selected, onClick, compact)
}

func collectionNavItem(item collectionFacet, sess *Session, compact func() bool) {
	icon := spaceIcon
	selected := func() bool { return sess.Space.Get() == item.Value }
	onClick := func() { sess.SelectSpace(item.Value) }
	if item.Source == collectionTag {
		icon = tagIcon
		selected = func() bool { return sess.Tag.Get() == item.Value }
		onClick = func() { sess.SelectTag(item.Value) }
	}
	navRow(collectionLabel(item), item.Label, icon, item.Count, selected, onClick, compact)
}

func navRow(label, title string, icon *myui.SVG, count int, selected func() bool, onClick func(), compact func() bool) {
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
		if icon != nil {
			myui.Icon(icon).Style(
				s.Width(12),
				s.Height(12),
				s.TextColor(s.Palette.TextMuted),
				s.NoShrink(true),
			)
		}
		myui.Text(title).Style(s.Grow(1), s.MaxLines(1), s.FontSize(func() float32 {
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

func collectionKey(item collectionFacet) string {
	return item.Source + ":" + item.Value
}

func collectionLabel(item collectionFacet) string {
	return item.Source + ":" + item.Label
}

// visibleKindFacets hides unselected types that would return no assets.
// 「全部」stays while the current search and collection still match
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

// visibleCollectionFacets keeps spaces first, then tags, and hides
// unselected rows whose current count is 0.
func visibleCollectionFacets(sess *Session) []collectionFacet {
	facets := sess.Facets.Get()
	space := sess.Space.Get()
	tag := sess.Tag.Get()
	out := make([]collectionFacet, 0, len(facets.Spaces)+len(facets.Tags))
	for _, item := range facets.Spaces {
		if item.Count > 0 || item.Value == space {
			out = append(out, collectionFacet{Source: collectionSpace, FacetCount: item})
		}
	}
	for _, item := range facets.Tags {
		if item.Count > 0 || item.Value == tag {
			out = append(out, collectionFacet{Source: collectionTag, FacetCount: item})
		}
	}
	return out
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
