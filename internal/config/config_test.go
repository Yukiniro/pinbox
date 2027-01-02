package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndLoadStoragePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Pinbox", "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(t.TempDir(), "my-library")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.RememberLibrary(lib); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.StoragePath != lib {
		t.Fatalf("StoragePath = %q, want %q", loaded.StoragePath, lib)
	}

	restored := RestoreLastLibrary(loaded)
	if restored.Path != lib || restored.Missing {
		t.Fatalf("restore = %+v", restored)
	}
}

func TestRestoreFallsBackWhenLibraryMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "moved-away")
	if err := store.RememberLibrary(gone); err != nil {
		t.Fatal(err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	restored := RestoreLastLibrary(prefs)
	if !restored.Missing || restored.Path != "" {
		t.Fatalf("restore = %+v, want missing fallback", restored)
	}
	if restored.Notice == "" {
		t.Fatal("missing library should explain the fallback in Chinese")
	}
}

func TestDefaultPathHonorsEnv(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom-config.json")
	t.Setenv(envPath, custom)
	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != custom {
		t.Fatalf("DefaultPath = %q, want %q", got, custom)
	}
}

func TestDefaultStoragePathHonorsEnv(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom-storage")
	t.Setenv(envStorage, custom)
	got, err := DefaultStoragePath()
	if err != nil {
		t.Fatal(err)
	}
	if got != custom {
		t.Fatalf("DefaultStoragePath = %q, want %q", got, custom)
	}
}

func TestDefaultStoragePathUsesUserConfigDir(t *testing.T) {
	t.Setenv(envStorage, "")
	got, err := DefaultStoragePath()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, filepath.Join("Pinbox", "Library")) {
		t.Fatalf("DefaultStoragePath = %q", got)
	}
	resolved, err := ResolveStoragePath(Preferences{})
	if err != nil {
		t.Fatal(err)
	}
	if resolved != got {
		t.Fatalf("empty storagePath resolved to %q, want %q", resolved, got)
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatal(err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.StoragePath != "" {
		t.Fatalf("prefs = %+v", prefs)
	}
}
