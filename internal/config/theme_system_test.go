package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingConfigDefaultsThemeToSystem(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatal(err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Theme != ThemeSystem {
		t.Fatalf("missing config theme = %q, want %q", prefs.Theme, ThemeSystem)
	}
}

func TestLoadKeepsLegacyLightAndDarkThemes(t *testing.T) {
	for _, themeName := range []string{ThemeLight, ThemeDark} {
		path := filepath.Join(t.TempDir(), "config.json")
		body := "{\n  \"lastLibraryPath\": \"/tmp/lib\",\n  \"theme\": \"" + themeName + "\"\n}\n"
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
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
		if prefs.Theme != themeName {
			t.Fatalf("legacy theme %q loaded as %q", themeName, prefs.Theme)
		}
	}
}

func TestSaveAndLoadFollowSystemTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Pinbox", "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RememberTheme(ThemeDark); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberTheme(ThemeSystem); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Theme != ThemeSystem {
		t.Fatalf("Theme = %q, want %q", loaded.Theme, ThemeSystem)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"theme": "system"`) {
		t.Fatalf("saved config missing system theme: %s", raw)
	}
}

func TestOmittedThemeFieldDefaultsToSystem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{\n  \"lastLibraryPath\": \"/tmp/lib\"\n}\n"), 0o644); err != nil {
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
		t.Fatalf("omitted theme = %q, want %q", prefs.Theme, ThemeSystem)
	}
}
