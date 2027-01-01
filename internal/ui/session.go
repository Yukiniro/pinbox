package ui

import (
	"fmt"
	"strings"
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

	LibraryName  *myui.Signal[string]
	LibraryPath  *myui.Signal[string]
	Notice       *myui.Signal[string]
	Error        *myui.Signal[string]
	HasLibrary   *myui.Signal[bool]
	Assets       *myui.Signal[[]library.Asset]
	LibraryCount *myui.Signal[int]
	Query        *myui.Signal[string]
	Kind         *myui.Signal[string]
	Space        *myui.Signal[string]
	Tag          *myui.Signal[string]
	Color        *myui.Signal[string]
	Facets       *myui.Signal[library.FacetCounts]
	Summary      *myui.Signal[string]
	HasFilter    *myui.Signal[bool]
}

// NewSession wires config and folder picking. Call Restore before showing UI.
func NewSession(store *config.Store, picker FolderPicker) *Session {
	if picker == nil {
		picker = &NativePicker{}
	}
	return &Session{
		store:        store,
		picker:       picker,
		LibraryName:  myui.NewSignal(""),
		LibraryPath:  myui.NewSignal(""),
		Notice:       myui.NewSignal(""),
		Error:        myui.NewSignal(""),
		HasLibrary:   myui.NewSignal(false),
		Assets:       myui.NewSignalFunc([]library.Asset{}, nil),
		LibraryCount: myui.NewSignal(0),
		Query:        myui.NewSignal(""),
		Kind:         myui.NewSignal(""),
		Space:        myui.NewSignal(""),
		Tag:          myui.NewSignal(""),
		Color:        myui.NewSignal(""),
		Facets:       myui.NewSignalFunc(library.FacetCounts{}, nil),
		Summary:      myui.NewSignal("全部资产 · 0 条"),
		HasFilter:    myui.NewSignal(false),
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

// ReloadAssets refreshes the canvas from the current library and filters.
func (s *Session) ReloadAssets() error {
	return s.refreshView()
}

// ApplyLiveQuery follows the search field as the user types.
func (s *Session) ApplyLiveQuery(query string) {
	if s.Query.Peek() != query {
		s.Query.Set(query)
	}
	if err := s.refreshView(); err != nil {
		s.Error.Set(err.Error())
	}
}

// SelectKind sets the type facet. An empty kind means 全部.
func (s *Session) SelectKind(kind string) {
	s.Kind.Set(kind)
	_ = s.refreshView()
}

// SelectSpace toggles one space. Clicking the active space clears it.
func (s *Session) SelectSpace(name string) {
	if s.Space.Peek() == name {
		s.Space.Set("")
	} else {
		s.Space.Set(name)
	}
	_ = s.refreshView()
}

// SelectTag toggles one tag. Clicking the active tag clears it.
func (s *Session) SelectTag(name string) {
	if s.Tag.Peek() == name {
		s.Tag.Set("")
	} else {
		s.Tag.Set(name)
	}
	_ = s.refreshView()
}

// SelectColor toggles one color. Clicking the active color clears it.
func (s *Session) SelectColor(name string) {
	if s.Color.Peek() == name {
		s.Color.Set("")
	} else {
		s.Color.Set(name)
	}
	_ = s.refreshView()
}

// ClearFilters returns to the whole library.
func (s *Session) ClearFilters() {
	s.Query.Set("")
	s.Kind.Set("")
	s.Space.Set("")
	s.Tag.Set("")
	s.Color.Set("")
	_ = s.refreshView()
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
	s.resetFilters()
	if err := s.refreshLibrary(next); err != nil {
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
	s.Error.Set("")
	s.Notice.Set("")
	if err := s.refreshView(); err != nil {
		s.Error.Set(err.Error())
		return err
	}
	if store != nil {
		if err := store.RememberLibrary(next.Root()); err != nil {
			s.Notice.Set("资料库已打开，但无法保存最近路径。")
		}
	}
	return nil
}

func (s *Session) refreshLibrary(lib *library.Library) error {
	_, err := lib.Count()
	return err
}

func (s *Session) resetFilters() {
	s.Query.Set("")
	s.Kind.Set("")
	s.Space.Set("")
	s.Tag.Set("")
	s.Color.Set("")
}

func (s *Session) currentFilter() library.Filter {
	f := library.Filter{
		Query: strings.TrimSpace(s.Query.Peek()),
		Space: s.Space.Peek(),
		Color: s.Color.Peek(),
	}
	if kind := s.Kind.Peek(); kind != "" {
		f.Kinds = []library.Kind{library.Kind(kind)}
	}
	if tag := s.Tag.Peek(); tag != "" {
		f.Tags = []string{tag}
	}
	return f
}

func (s *Session) refreshView() error {
	s.mu.Lock()
	lib := s.lib
	s.mu.Unlock()
	if lib == nil {
		s.Assets.Set([]library.Asset{})
		s.LibraryCount.Set(0)
		s.Facets.Set(library.FacetCounts{})
		s.Summary.Set("全部资产 · 0 条")
		s.HasFilter.Set(false)
		return nil
	}
	filter := s.currentFilter()
	assets, err := lib.FilterAssets(filter)
	if err != nil {
		return err
	}
	counts, err := lib.FacetCounts(filter)
	if err != nil {
		return err
	}
	total, err := lib.Count()
	if err != nil {
		return err
	}
	s.Assets.Set(assets)
	s.Facets.Set(counts)
	s.LibraryCount.Set(total)
	s.HasFilter.Set(filterActive(filter))
	s.Summary.Set(filterSummary(filter, len(assets)))
	return nil
}

func filterActive(f library.Filter) bool {
	return strings.TrimSpace(f.Query) != "" || len(f.Kinds) > 0 || f.Space != "" || len(f.Tags) > 0 || f.Color != ""
}

func filterSummary(f library.Filter, n int) string {
	parts := make([]string, 0, 5)
	if len(f.Kinds) == 1 {
		parts = append(parts, kindTitle(f.Kinds[0]))
	} else {
		parts = append(parts, "全部资产")
	}
	if f.Space != "" {
		parts = append(parts, f.Space)
	}
	if len(f.Tags) == 1 {
		parts = append(parts, f.Tags[0])
	}
	if f.Color != "" {
		parts = append(parts, f.Color)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		parts = append(parts, "“"+q+"”")
	}
	return fmt.Sprintf("%s · %d 条", strings.Join(parts, " · "), n)
}

func kindTitle(k library.Kind) string {
	switch k {
	case library.KindImage:
		return "图片"
	case library.KindVideo:
		return "视频"
	case library.KindText:
		return "文本"
	case library.KindDesign:
		return "设计资产"
	case library.KindPrompt:
		return "提示词"
	default:
		return string(k)
	}
}
