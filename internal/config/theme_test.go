package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadThemeAlongsideLibraryPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Pinbox", "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(t.TempDir(), "theme-library")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberLibrary(lib); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberTheme(ThemeDark); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.LastLibraryPath != lib {
		t.Fatalf("LastLibraryPath = %q, want %q", loaded.LastLibraryPath, lib)
	}
	if loaded.Theme != ThemeDark {
		t.Fatalf("Theme = %q, want %q", loaded.Theme, ThemeDark)
	}

	if err := store.RememberTheme(ThemeLight); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Theme != ThemeLight {
		t.Fatalf("reloaded Theme = %q, want %q", reloaded.Theme, ThemeLight)
	}
	if reloaded.LastLibraryPath != lib {
		t.Fatalf("theme save dropped library path: %q", reloaded.LastLibraryPath)
	}
}

func TestNormalizeThemeKeepsKnownValuesAndDefaultsToSystem(t *testing.T) {
	if got := NormalizeTheme(" Dark "); got != ThemeDark {
		t.Fatalf("NormalizeTheme(Dark) = %q", got)
	}
	if got := NormalizeTheme("LIGHT"); got != ThemeLight {
		t.Fatalf("NormalizeTheme(LIGHT) = %q", got)
	}
	if got := NormalizeTheme("system"); got != ThemeSystem {
		t.Fatalf("NormalizeTheme(system) = %q", got)
	}
	if got := NormalizeTheme(""); got != ThemeSystem {
		t.Fatalf("empty theme = %q, want %q", got, ThemeSystem)
	}
	if got := NormalizeTheme("sepia"); got != ThemeSystem {
		t.Fatalf("unknown theme = %q, want %q", got, ThemeSystem)
	}
}

func TestLoadIgnoresUnknownTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{\n  \"lastLibraryPath\": \"/tmp/lib\",\n  \"theme\": \"sepia\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Theme != ThemeSystem {
		t.Fatalf("unknown theme survived load: %q", prefs.Theme)
	}
	if prefs.LastLibraryPath != "/tmp/lib" {
		t.Fatalf("LastLibraryPath = %q", prefs.LastLibraryPath)
	}
}
