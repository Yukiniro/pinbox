package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	dirName     = "Pinbox"
	fileName    = "config.json"
	libraryName = "Library"
	envPath     = "PINBOX_CONFIG"
)

const (
	// ThemeSystem, ThemeLight and ThemeDark are the persisted appearance names.
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Preferences are the local app settings persisted outside any library.
// An empty StoragePath means DefaultStoragePath.
type Preferences struct {
	StoragePath string `json:"storagePath,omitempty"`
	Theme       string `json:"theme,omitempty"`
}

// NormalizeTheme keeps the system, light and dark names Pinbox writes.
// An empty or unknown value follows the system, which is the default for
// new configs. Existing "light" and "dark" files stay as they are.
func NormalizeTheme(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case ThemeDark:
		return ThemeDark
	case ThemeLight:
		return ThemeLight
	default:
		return ThemeSystem
	}
}

// Store reads and writes Preferences at a concrete file path.
type Store struct {
	path string
}

// DefaultPath is os.UserConfigDir()/Pinbox/config.json, unless PINBOX_CONFIG
// points at a file. Tests should pass an explicit path to Open.
func DefaultPath() (string, error) {
	if p := strings.TrimSpace(os.Getenv(envPath)); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, dirName, fileName), nil
}

// DefaultStoragePath is os.UserConfigDir()/Pinbox/Library.
func DefaultStoragePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, dirName, libraryName), nil
}

// ResolveStoragePath returns the configured storage folder, or the OS default
// when StoragePath is empty.
func ResolveStoragePath(prefs Preferences) (string, error) {
	if p := strings.TrimSpace(prefs.StoragePath); p != "" {
		return p, nil
	}
	return DefaultStoragePath()
}

// Open binds a store to path. An empty path uses DefaultPath.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return nil, err
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	return &Store{path: abs}, nil
}

// Path is the config file this store writes.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// Load returns saved preferences. A missing file is an empty first run.
func (s *Store) Load() (Preferences, error) {
	if s == nil {
		return Preferences{}, errors.New("配置存储未初始化")
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return Preferences{Theme: ThemeSystem}, nil
		}
		return Preferences{}, err
	}
	var prefs Preferences
	if err := json.Unmarshal(data, &prefs); err != nil {
		return Preferences{}, err
	}
	prefs.StoragePath = strings.TrimSpace(prefs.StoragePath)
	prefs.Theme = NormalizeTheme(prefs.Theme)
	return prefs, nil
}

// Save writes preferences, creating the parent directory when needed.
func (s *Store) Save(prefs Preferences) error {
	if s == nil {
		return errors.New("配置存储未初始化")
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	prefs.StoragePath = strings.TrimSpace(prefs.StoragePath)
	prefs.Theme = NormalizeTheme(prefs.Theme)
	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// RememberLibrary stores the storage folder that should reopen next launch.
func (s *Store) RememberLibrary(libraryPath string) error {
	prefs, err := s.Load()
	if err != nil {
		prefs = Preferences{}
	}
	prefs.StoragePath = strings.TrimSpace(libraryPath)
	return s.Save(prefs)
}

// RememberTheme stores the system, light or dark appearance that should reopen next launch.
func (s *Store) RememberTheme(themeName string) error {
	prefs, err := s.Load()
	if err != nil {
		prefs = Preferences{}
	}
	prefs.Theme = NormalizeTheme(themeName)
	return s.Save(prefs)
}

// Restore describes how startup should treat the last library path.
type Restore struct {
	Path    string
	Notice  string
	Missing bool
}

// RestoreLastLibrary returns the last path when the folder still exists.
// A moved or deleted folder falls back to the empty onboarding state.
// An empty StoragePath stays on the onboarding screen until the unified
// storage UI opens DefaultStoragePath automatically.
func RestoreLastLibrary(prefs Preferences) Restore {
	path := strings.TrimSpace(prefs.StoragePath)
	if path == "" {
		return Restore{}
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return Restore{
			Notice:  "上次打开的资料库已找不到。请新建一个资料库，或选择已有的资料库文件夹。",
			Missing: true,
		}
	}
	return Restore{Path: path}
}
