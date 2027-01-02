package ui

import (
	"sync"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

var searchFieldBySession sync.Map

func searchBar(sess *Session) {
	myui.Show(sess.HasLibrary, func() {
		myui.Column().Style(s.Width(s.Fill), s.Gap(8), s.NoShrink(true)).Children(func() {
			field := myui.SearchField(sess.Query)
			field.Label("搜索资产")
			field.Placeholder("搜索标题、正文、空间或标签")
			field.Style(s.Width(s.Fill))
			field.OnChange(func() { sess.ApplyLiveQuery(sess.Query.Peek()) })
			rememberSearchField(sess, field)
			myui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				myui.Text(sess.Summary).Style(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				myui.Show(sess.HasFilter, func() {
					myui.Button("清除筛选").OnClick(sess.ClearFilters)
				})
			})
		})
	})
}

func rememberSearchField(sess *Session, field *myui.TextInputElement) {
	if sess == nil || field == nil {
		return
	}
	searchFieldBySession.Store(sess, field)
}

// FocusSearchBar puts the keyboard in the top search field so Cmd/Ctrl+F
// can type immediately. It does nothing until a library is open.
func FocusSearchBar(sess *Session) {
	if sess == nil || !sess.HasLibrary.Peek() {
		return
	}
	v, ok := searchFieldBySession.Load(sess)
	if !ok {
		return
	}
	field, _ := v.(*myui.TextInputElement)
	if field == nil {
		return
	}
	field.Focus()
}

func noMatch(sess *Session) {
	myui.Column().Style(
		s.Grow(1),
		s.Height(s.Fill),
		s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
		s.BorderWidth(theme.PanelBorder),
		s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
		s.Radius(theme.PanelRadius),
		s.Padding(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(10),
	).Children(func() {
		myui.Text("没有匹配的资产").Style(s.FontSize(20), s.FontWeight(s.Bold))
		myui.Text("当前筛选或搜索没有留下任何资产。清除后会回到全部资产。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		myui.Button("清除筛选").OnClick(sess.ClearFilters)
	})
}
