package ui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/theme"
)

// hoverMotion eases Orbit hover, press and selection colors. Pose and
// size stay still so Wave 3 panel motion (#19) owns those transitions.
var hoverMotion = &myui.Transition{
	Animation: myui.Animation{Duration: 120 * time.Millisecond, Ease: myui.EaseOut},
	Colors:    true,
}

// countRoll is the numeric content transition for sidebar and header counts.
var countRoll = myui.ContentTransition{
	Numeric:   true,
	Animation: myui.Animation{Duration: 160 * time.Millisecond, Ease: myui.EaseOut},
}

func themeDark() bool {
	t := myui.Current().Theme()
	return t != nil && t.Dark
}

func cardChrome(selected func() bool) []s.Attr {
	idle := func() bool { return selected == nil || !selected() }
	return []s.Attr{
		myui.Animate(hoverMotion),
		s.When(func() bool { return !themeDark() && idle() }, cardIdleLight),
		s.When(func() bool { return !themeDark() && selected != nil && selected() }, cardSelectedLight),
		s.When(func() bool { return themeDark() && idle() }, cardIdleDark),
		s.When(func() bool { return themeDark() && selected != nil && selected() }, cardSelectedDark),
	}
}

func navChrome(selected func() bool) []s.Attr {
	idle := func() bool { return selected == nil || !selected() }
	return []s.Attr{
		myui.Animate(hoverMotion),
		s.When(func() bool { return !themeDark() && idle() }, navIdleLight),
		s.When(func() bool { return !themeDark() && selected != nil && selected() }, navSelectedLight),
		s.When(func() bool { return themeDark() && idle() }, navIdleDark),
		s.When(func() bool { return themeDark() && selected != nil && selected() }, navSelectedDark),
	}
}

func gearChrome() []s.Attr {
	return []s.Attr{
		myui.Animate(hoverMotion),
		s.When(func() bool { return !themeDark() }, gearIdleLight),
		s.When(themeDark, gearIdleDark),
	}
}

func countLabel(n func() int) {
	myui.Text(func() string { return fmt.Sprintf("%d", n()) }).
		ContentTransition(countRoll).
		Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
}

func summaryLabel(sess *Session) {
	myui.Text(sess.Summary).
		ContentTransition(countRoll).
		Style(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
}

func canvasCountLabel(sess *Session) {
	myui.Text(func() string {
		return fmt.Sprintf("%d 条资产", len(canvasAssets(sess)))
	}).
		ContentTransition(countRoll).
		Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
}

var (
	cardIdleLight = s.Of(
		s.Background(s.Hex(theme.LightCard)),
		s.BorderColor(s.Hex(theme.LightPanelEdge)),
		s.Hover(s.Background(s.Hex(theme.LightHover)), s.BorderColor(s.Hex(theme.LightHoverEdge))),
		s.Pressed(s.Background(s.Hex(theme.LightPressed)), s.BorderColor(s.Hex(theme.LightHoverEdge))),
	)
	cardSelectedLight = s.Of(
		s.Background(s.Hex(theme.LightSelect)),
		s.BorderColor(s.Hex(theme.LightHoverEdge)),
		s.Hover(s.Background(s.Hex(theme.LightSelectHover)), s.BorderColor(s.Hex(theme.LightHoverEdge))),
		s.Pressed(s.Background(s.Hex(theme.LightSelectPressed)), s.BorderColor(s.Hex(theme.LightHoverEdge))),
	)
	cardIdleDark = s.Of(
		s.Background(s.Hex(theme.DarkCard)),
		s.BorderColor(s.Hex(theme.DarkPanelEdge)),
		s.Hover(s.Background(s.Hex(theme.DarkHover)), s.BorderColor(s.Hex(theme.DarkHoverEdge))),
		s.Pressed(s.Background(s.Hex(theme.DarkPressed)), s.BorderColor(s.Hex(theme.DarkHoverEdge))),
	)
	cardSelectedDark = s.Of(
		s.Background(s.Hex(theme.DarkSelect)),
		s.BorderColor(s.Hex(theme.DarkHoverEdge)),
		s.Hover(s.Background(s.Hex(theme.DarkSelectHover)), s.BorderColor(s.Hex(theme.DarkHoverEdge))),
		s.Pressed(s.Background(s.Hex(theme.DarkSelectPressed)), s.BorderColor(s.Hex(theme.DarkHoverEdge))),
	)

	navIdleLight = s.Of(
		s.Background(s.RGBA(0, 0, 0, 0)),
		s.Hover(s.Background(s.Hex(theme.LightHover))),
		s.Pressed(s.Background(s.Hex(theme.LightPressed))),
	)
	navSelectedLight = s.Of(
		s.Background(s.Hex(theme.LightSelect)),
		s.Hover(s.Background(s.Hex(theme.LightSelectHover))),
		s.Pressed(s.Background(s.Hex(theme.LightSelectPressed))),
	)
	navIdleDark = s.Of(
		s.Background(s.RGBA(0, 0, 0, 0)),
		s.Hover(s.Background(s.Hex(theme.DarkHover))),
		s.Pressed(s.Background(s.Hex(theme.DarkPressed))),
	)
	navSelectedDark = s.Of(
		s.Background(s.Hex(theme.DarkSelect)),
		s.Hover(s.Background(s.Hex(theme.DarkSelectHover))),
		s.Pressed(s.Background(s.Hex(theme.DarkSelectPressed))),
	)

	gearIdleLight = s.Of(
		s.Background(s.RGBA(0, 0, 0, 0)),
		s.Hover(s.Background(s.Hex(theme.LightHover))),
		s.Pressed(s.Background(s.Hex(theme.LightPressed))),
	)
	gearIdleDark = s.Of(
		s.Background(s.RGBA(0, 0, 0, 0)),
		s.Hover(s.Background(s.Hex(theme.DarkHover))),
		s.Pressed(s.Background(s.Hex(theme.DarkPressed))),
	)
)
