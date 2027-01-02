package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"
)

// Restrained macOS-native timings. Curves use EaseOut and never overshoot.
// Smooth's default spring is 500ms, longer than this budget, so panel
// occupancy uses a bounce-0 Smooth spring whose period stays near 240ms.
const (
	MotionQuick  = 160 * time.Millisecond
	MotionDialog = 180 * time.Millisecond
	MotionPanel  = 200 * time.Millisecond
	MotionList   = 180 * time.Millisecond

	inspectorSlide float32 = 16
	dialogScale    float32 = 0.96
	dialogLift     float32 = 6
)

var (
	// PanelEase is the inspector and collection curve: 200ms EaseOut.
	PanelEase = myui.Animation{Duration: MotionPanel, Ease: myui.EaseOut}
	// DialogEase is the overlay curve: 180ms EaseOut.
	DialogEase = myui.Animation{Duration: MotionDialog, Ease: myui.EaseOut}
	// ListEase is the sidebar row and masonry card curve: 180ms EaseOut.
	ListEase = myui.Animation{Duration: MotionList, Ease: myui.EaseOut}
	// QuickFade is the reduced-motion-friendly opacity curve: 160ms EaseOut.
	QuickFade = myui.Animation{Duration: MotionQuick, Ease: myui.EaseOut}
	// SmoothPanel is Smooth with no bounce. The period is shortened so a
	// retargeted inspector width still settles inside the 150–240ms window
	// after the spring's extra rest time.
	SmoothPanel = myui.Animation{Spring: myui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0}}
	// SmoothMotion is MyGo's built-in Smooth spring, kept for callers that
	// want the stock critically damped preset.
	SmoothMotion = myui.Smooth

	inspectorTransition = &myui.Transition{
		Animation: PanelEase,
		Opacity:   true,
		Pose:      true,
	}
	dialogTransition = &myui.Transition{
		Animation: DialogEase,
		Opacity:   true,
		Pose:      true,
	}
	listTransition = &myui.Transition{
		Animation: ListEase,
		Opacity:   true,
		Position:  true,
		Pose:      true,
	}
	cardTransition = &myui.Transition{
		Animation: ListEase,
		Opacity:   true,
		Position:  true,
	}
	collectionTransition = &myui.Transition{
		Animation: PanelEase,
		Opacity:   true,
		Height:    true,
		Position:  true,
	}
)

// DisableLaunchMotion skips the first restored frame so the window opens
// without sliding panels or fading chrome. Later interactions animate.
func DisableLaunchMotion() {
	myui.Current().DisableAnimations()
}

func inspectorOccupancy(chrome *InspectorChrome) *myui.Animated {
	return myui.AnimateTo(func() float32 {
		if chrome != nil && chrome.Open.Get() {
			return chromeWidth(chrome)
		}
		return 0
	}, SmoothPanel)
}

func chromeWidth(chrome *InspectorChrome) float32 {
	if chrome == nil || chrome.Width <= 0 {
		return DefaultInspectorWidth
	}
	return chrome.Width
}

func inspectorSlotVisible(chrome *InspectorChrome, occ *myui.Animated) bool {
	if chrome != nil && chrome.Open.Get() {
		return true
	}
	return occ != nil && occ.Get() > 0.5
}

func inspectorMotion() []s.Attr {
	return []s.Attr{
		myui.Animate(inspectorTransition),
		s.Enter(s.Opacity(0), s.X(inspectorSlide)),
		s.Exit(s.Opacity(0), s.X(inspectorSlide)),
	}
}

func dialogMotion() []s.Attr {
	return []s.Attr{
		myui.Animate(dialogTransition),
		s.Enter(s.Opacity(0), s.Scale(dialogScale), s.Y(dialogLift)),
		s.Exit(s.Opacity(0), s.Scale(dialogScale), s.Y(dialogLift)),
	}
}

func applyDialogMotion(panel myui.Element) {
	panel.Style(dialogMotion()...)
}

func listMotion() []s.Attr {
	return []s.Attr{
		myui.Animate(listTransition),
		s.Enter(s.Opacity(0), s.Y(-4)),
		s.Exit(s.Opacity(0), s.Y(-4)),
	}
}

func cardMotion() []s.Attr {
	return []s.Attr{
		myui.Animate(cardTransition),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	}
}

func collectionMotion() []s.Attr {
	return []s.Attr{
		myui.Animate(collectionTransition),
		s.Enter(s.Collapse(true), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
	}
}
