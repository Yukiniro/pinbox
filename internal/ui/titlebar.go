package ui

import (
	"sync/atomic"

	"github.com/egoist/mygo"

	"github.com/Yukiniro/pinbox/internal/config"
)

var (
	titlebarDark     atomic.Bool
	titlebarSynced   atomic.Bool
	nativeAppearance atomic.Bool
)

// EnableNativeAppearance lets a live Pinbox process talk to MyGo's
// appearance API. Tests leave it off so headless runs never wait on App.Run.
func EnableNativeAppearance() {
	nativeAppearance.Store(true)
	watchNativeAppearance()
}

// SyncTitlebarAppearance records the requested appearance and, on a live
// native window, asks the platform titlebar to follow a light or dark override.
func SyncTitlebarAppearance(dark bool) {
	recordTitlebarAppearance(dark)
	applyTitlebarAppearance(dark)
}

func recordTitlebarAppearance(dark bool) {
	titlebarDark.Store(dark)
	titlebarSynced.Store(true)
}

// TitlebarSyncedDark reports the last appearance sent to the titlebar.
func TitlebarSyncedDark() (dark bool, synced bool) {
	return titlebarDark.Load(), titlebarSynced.Load()
}

// ApplySavedTitlebar forces the native appearance from a saved preference.
// Empty and "system" follow the OS, so startup asks MyGo to track it.
func ApplySavedTitlebar(themeName string) {
	switch config.NormalizeTheme(themeName) {
	case config.ThemeDark:
		appearancePref.Store(config.ThemeDark)
		SyncTitlebarAppearance(true)
		applyNativeThemeSource(config.ThemeDark)
	case config.ThemeLight:
		appearancePref.Store(config.ThemeLight)
		SyncTitlebarAppearance(false)
		applyNativeThemeSource(config.ThemeLight)
	default:
		appearancePref.Store(config.ThemeSystem)
		applyNativeThemeSource(config.ThemeSystem)
		if nativeAppearance.Load() {
			recordTitlebarAppearance(mygo.Theme.IsDark())
		}
	}
}

func applyNativeThemeSource(themeName string) {
	if !nativeAppearance.Load() {
		return
	}
	switch config.NormalizeTheme(themeName) {
	case config.ThemeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	case config.ThemeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
