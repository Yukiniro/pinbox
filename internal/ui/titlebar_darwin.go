//go:build darwin

package ui

import "github.com/egoist/mygo"

// applyTitlebarAppearance uses MyGo's appearance API, which on macOS sets
// NSApp.appearance to NSAppearanceNameDarkAqua or NSAppearanceNameAqua.
// That is the native titlebar chrome; MyGo itself is CGO-free (purego).
func applyTitlebarAppearance(dark bool) {
	if mygo.CurrentWindow() == nil {
		return
	}
	applyNativeAppearance(dark)
}

func applyNativeAppearance(dark bool) {
	if !nativeAppearance.Load() {
		return
	}
	if dark {
		mygo.Theme.SetSource(mygo.ThemeDark)
		return
	}
	mygo.Theme.SetSource(mygo.ThemeLight)
}
