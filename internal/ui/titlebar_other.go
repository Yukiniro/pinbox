//go:build !darwin

package ui

import "github.com/egoist/mygo"

// applyTitlebarAppearance keeps Linux and Windows chrome in step when a
// native window exists. Headless testers have no window, so they only
// record the request.
func applyTitlebarAppearance(dark bool) {
	if mygo.CurrentWindow() == nil {
		return
	}
	applyNativeAppearance(dark)
}

func applyNativeAppearance(dark bool) {
	if dark {
		applyNativeThemeSource("dark")
		return
	}
	applyNativeThemeSource("light")
}
