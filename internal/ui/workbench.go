package ui

import (
	"sync"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

// DefaultInspectorWidth is the right-side inspector reserved by Wave 3 (#6).
const DefaultInspectorWidth float32 = 320

// InspectorChrome is the right inspector occupancy. Issue #6 sets Open and
// may change Width; the waterfall only reads the leftover center width.
type InspectorChrome struct {
	Open  *myui.Signal[bool]
	Width float32
}

var inspectorBySession sync.Map

// InspectorOf returns the inspector hook for sess, creating a closed one
// on first use so tests and #6 can open it without changing Session.
func InspectorOf(sess *Session) *InspectorChrome {
	if sess == nil {
		return &InspectorChrome{Open: myui.NewSignal(false), Width: DefaultInspectorWidth}
	}
	if v, ok := inspectorBySession.Load(sess); ok {
		return v.(*InspectorChrome)
	}
	chrome := &InspectorChrome{Open: myui.NewSignal(false), Width: DefaultInspectorWidth}
	actual, _ := inspectorBySession.LoadOrStore(sess, chrome)
	return actual.(*InspectorChrome)
}

// View is the window content. The workbench follows the system appearance
// with the Orbit light and dark palettes.
func View(sess *Session) func() {
	return func() {
		c := myui.Current()
		c.SetThemes(theme.Light(), theme.Dark())
		myui.Watch(func() string { return sess.Query.Get() }, func(q, _ string) {
			sess.ApplyLiveQuery(q)
		})
		workbench(sess)
	}
}

func workbench(sess *Session) {
	c := myui.Current()
	size := c.Size()
	chrome := InspectorOf(sess)
	myui.Themed(func() *myui.Theme { return myui.Current().Theme() }).
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		OnFileDragOver(sess.DropHint.Set).
		OnFileDrop(sess.HandleDrop).
		Children(func() {
			myui.Row().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Chrome }),
				s.Padding(WorkbenchPad),
				s.Gap(WorkbenchGap),
				s.Overflow(s.ClipX),
			).Children(func() {
				sidebar(sess, func() float32 { return myui.Current().Size().Get().Height })
				myui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
					searchBar(sess)
					actionsBar(sess)
					statusLine(sess)
					myui.Show(func() bool {
						return sess.HasLibrary.Get() && sess.LibraryCount.Get() > 0 && len(sess.Assets.Get()) == 0
					}, func() {
						noMatch(sess)
					}, func() {
						canvas(sess, func() float32 {
							return CenterPanelWidth(size.Get().Width, chrome.Open.Get(), chrome.Width)
						})
					})
				})
				myui.Show(func() bool { return chrome.Open.Get() }, func() {
					inspectorSlot(chrome)
				})
			})
			importDialogs(sess)
			promptDialogs(sess)
		})
}

func inspectorSlot(chrome *InspectorChrome) {
	width := chrome.Width
	if width <= 0 {
		width = DefaultInspectorWidth
	}
	myui.Column().
		Label("inspector-slot").
		Style(
			s.Width(width),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Background(func() s.Color { return theme.Of(myui.Current().Theme()).Panel }),
			s.BorderWidth(theme.PanelBorder),
			s.BorderColor(func() s.Color { return theme.Of(myui.Current().Theme()).PanelEdge }),
			s.Radius(theme.PanelRadius),
		)
}

func statusLine(sess *Session) {
	myui.Show(func() bool { return sess.Error.Get() != "" }, func() {
		myui.Text(sess.Error).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
	})
	myui.Show(func() bool { return sess.Notice.Get() != "" && sess.Error.Get() == "" }, func() {
		myui.Text(sess.Notice).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
