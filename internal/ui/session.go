package ui

import (
	"fmt"
	"sync"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/library"
)

// Session holds the open library, preferences and workbench signals.
type Session struct {
	mu     sync.Mutex
	store  *config.Store
	picker FolderPicker
	lib    *library.Library

	LibraryName *myui.Signal[string]
	LibraryPath *myui.Signal[string]
	Notice      *myui.Signal[string]
	Error       *myui.Signal[string]
	HasLibrary  *myui.Signal[bool]
	Assets      *myui.Signal[[]library.Asset]
}

// NewSession wires config and folder picking. Call Restore before showing UI.
func NewSession(store *config.Store, picker FolderPicker) *Session {
	if picker == nil {
		picker = &NativePicker{}
	}
	return &Session{
		store:       store,
		picker:      picker,
		LibraryName: myui.NewSignal(""),
		LibraryPath: myui.NewSignal(""),
		Notice:      myui.NewSignal(""),
		Error:       myui.NewSignal(""),
		HasLibrary:  myui.NewSignal(false),
		Assets:      myui.NewSignalFunc([]library.Asset{}, nil),
	}
}

// SetPicker replaces the folder picker after the native window exists.
func (s *Session) SetPicker(picker FolderPicker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if picker != nil {
		s.picker = picker
	}
}

// Library returns the currently open library, or nil.
func (s *Session) Library() *library.Library {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lib
}

// Restore opens -library or the last saved folder. Failures stay on the
// onboarding screen with a Chinese notice; they never create a new library.
func (s *Session) Restore(explicitPath string) {
	if explicitPath != "" {
		if err := s.OpenAt(explicitPath); err != nil {
			s.Error.Set(err.Error())
			s.Notice.Set("无法打开指定的资料库。请重新新建或选择资料库。")
		}
		return
	}
	if s.store == nil {
		return
	}
	prefs, err := s.store.Load()
	if err != nil {
		s.Notice.Set("无法读取本地偏好，请新建或选择资料库。")
		return
	}
	restored := config.RestoreLastLibrary(prefs)
	if restored.Missing {
		s.Notice.Set(restored.Notice)
		return
	}
	if restored.Path == "" {
		return
	}
	if err := s.OpenAt(restored.Path); err != nil {
		s.Error.Set(err.Error())
		s.Notice.Set("上次打开的资料库无法使用。请新建一个资料库，或选择已有的资料库文件夹。")
	}
}

// CreateAt initializes an empty library and switches to it.
func (s *Session) CreateAt(path string) error {
	lib, err := library.Create(path)
	if err != nil {
		s.Error.Set(err.Error())
		return err
	}
	return s.swap(lib)
}

// OpenAt opens an existing library. On failure the current library stays.
func (s *Session) OpenAt(path string) error {
	lib, err := library.Open(path)
	if err != nil {
		s.Error.Set(err.Error())
		return err
	}
	return s.swap(lib)
}

// CreateFromPicker asks for a folder, then creates a library there.
func (s *Session) CreateFromPicker() {
	path, err := s.pick("新建资料库")
	if err != nil {
		s.Error.Set("无法打开文件夹选择窗口：" + err.Error())
		return
	}
	if path == "" {
		return
	}
	_ = s.CreateAt(path)
}

// OpenFromPicker asks for an existing library folder.
func (s *Session) OpenFromPicker() {
	path, err := s.pick("打开资料库")
	if err != nil {
		s.Error.Set("无法打开文件夹选择窗口：" + err.Error())
		return
	}
	if path == "" {
		return
	}
	_ = s.OpenAt(path)
}

// ReloadAssets refreshes the canvas from the current library.
func (s *Session) ReloadAssets() error {
	s.mu.Lock()
	lib := s.lib
	s.mu.Unlock()
	if lib == nil {
		s.Assets.Set([]library.Asset{})
		return nil
	}
	assets, err := lib.ListAssets()
	if err != nil {
		return err
	}
	s.Assets.Set(assets)
	return nil
}

// Close releases the current library.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lib == nil {
		return nil
	}
	err := s.lib.Close()
	s.lib = nil
	return err
}

func (s *Session) pick(title string) (string, error) {
	s.mu.Lock()
	picker := s.picker
	s.mu.Unlock()
	if picker == nil {
		return "", fmt.Errorf("未配置文件夹选择")
	}
	return picker.PickDirectory(title)
}

func (s *Session) swap(next *library.Library) error {
	assets, err := next.ListAssets()
	if err != nil {
		_ = next.Close()
		s.Error.Set(err.Error())
		return err
	}

	s.mu.Lock()
	prev := s.lib
	s.lib = next
	store := s.store
	s.mu.Unlock()

	if prev != nil {
		_ = prev.Close()
	}
	s.LibraryName.Set(next.Name())
	s.LibraryPath.Set(next.Root())
	s.HasLibrary.Set(true)
	s.Assets.Set(assets)
	s.Error.Set("")
	s.Notice.Set("")
	if store != nil {
		if err := store.RememberLibrary(next.Root()); err != nil {
			s.Notice.Set("资料库已打开，但无法保存最近路径。")
		}
	}
	return nil
}
