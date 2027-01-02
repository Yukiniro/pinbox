package ui

import (
	"sync/atomic"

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
}

// SyncTitlebarAppearance records the requested appearance and, on a live
// native window, asks the platform titlebar to follow it.
func SyncTitlebarAppearance(dark bool) {
	titlebarDark.Store(dark)
	titlebarSynced.Store(true)
	applyTitlebarAppearance(dark)
}

// TitlebarSyncedDark reports the last appearance sent to the titlebar.
func TitlebarSyncedDark() (dark bool, synced bool) {
	return titlebarDark.Load(), titlebarSynced.Load()
}

// ApplySavedTitlebar forces the native appearance from a saved preference.
// Empty means follow the system, so startup leaves the titlebar alone.
func ApplySavedTitlebar(themeName string) {
	switch config.NormalizeTheme(themeName) {
	case config.ThemeDark:
		SyncTitlebarAppearance(true)
		applySavedNativeAppearance(true)
	case config.ThemeLight:
		SyncTitlebarAppearance(false)
		applySavedNativeAppearance(false)
	}
}

func applySavedNativeAppearance(dark bool) {
	applyNativeAppearance(dark)
}
