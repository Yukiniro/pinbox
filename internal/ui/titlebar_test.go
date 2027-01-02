package ui

import "testing"

func TestTitlebarSyncRecordsLightAndDark(t *testing.T) {
	SyncTitlebarAppearance(true)
	dark, synced := TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("dark titlebar sync = dark:%v synced:%v", dark, synced)
	}

	SyncTitlebarAppearance(false)
	dark, synced = TitlebarSyncedDark()
	if !synced || dark {
		t.Fatalf("light titlebar sync = dark:%v synced:%v", dark, synced)
	}
}

func TestApplySavedTitlebarIgnoresEmptyPreference(t *testing.T) {
	SyncTitlebarAppearance(true)
	ApplySavedTitlebar("")
	dark, synced := TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("empty preference changed titlebar: dark:%v synced:%v", dark, synced)
	}

	ApplySavedTitlebar("dark")
	dark, synced = TitlebarSyncedDark()
	if !synced || !dark {
		t.Fatalf("saved dark preference = dark:%v synced:%v", dark, synced)
	}

	ApplySavedTitlebar("light")
	dark, synced = TitlebarSyncedDark()
	if !synced || dark {
		t.Fatalf("saved light preference = dark:%v synced:%v", dark, synced)
	}
}
