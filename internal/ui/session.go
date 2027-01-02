package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

	LibraryName        *myui.Signal[string]
	LibraryPath        *myui.Signal[string]
	Notice             *myui.Signal[string]
	Error              *myui.Signal[string]
	HasLibrary         *myui.Signal[bool]
	StorageUnavailable *myui.Signal[bool]
	Assets             *myui.Signal[[]library.Asset]
	LibraryCount       *myui.Signal[int]
	Query              *myui.Signal[string]
	Kind               *myui.Signal[string]
	Tag                *myui.Signal[string]
	Facets             *myui.Signal[library.FacetCounts]
	Summary            *myui.Signal[string]
	HasFilter          *myui.Signal[bool]
	Theme              *myui.Signal[string]

	filePicker FilePicker

	ImportOpen     *myui.Signal[bool]
	TextOpen       *myui.Signal[bool]
	PromptOpen     *myui.Signal[bool]
	PromptPickOpen *myui.Signal[bool]
	DropHint       *myui.Signal[bool]
	PendingFiles   *myui.Signal[[]string]
	ImportKind     *myui.Signal[string]
	ImportTags     *myui.Signal[string]
	TextTitle      *myui.Signal[string]
	TextBody       *myui.Signal[string]
	TextSource     *myui.Signal[string]
	TextTags       *myui.Signal[string]
	PromptID       *myui.Signal[string]
	PromptTitle    *myui.Signal[string]
	PromptBody     *myui.Signal[string]
	PromptTags     *myui.Signal[string]
	PromptSaved    *myui.Signal[bool]
	PromptItems    *myui.Signal[[]library.Prompt]
	promptVars     map[string]*myui.Signal[string]

	SelectedID        *myui.Signal[string]
	InspectorAsset    *myui.Signal[library.Asset]
	InspectorNotes    *myui.Signal[string]
	InspectorTagDraft *myui.Signal[string]
	InspectorHint     *myui.Signal[string]
	InspectorVideoErr *myui.Signal[string]
	inspectorVars     map[string]*myui.Signal[string]
	videoPlayer       *myui.VideoPlayer
	lastCopied        string
}

// NewSession wires config and folder picking. Call Restore before showing UI.
func NewSession(store *config.Store, picker FolderPicker) *Session {
	if picker == nil {
		picker = &NativePicker{}
	}
	return &Session{
		store:              store,
		picker:             picker,
		filePicker:         &NativeFilePicker{},
		LibraryName:        myui.NewSignal("Pinbox"),
		LibraryPath:        myui.NewSignal(""),
		Notice:             myui.NewSignal(""),
		Error:              myui.NewSignal(""),
		HasLibrary:         myui.NewSignal(false),
		StorageUnavailable: myui.NewSignal(false),
		Assets:             myui.NewSignalFunc([]library.Asset{}, nil),
		LibraryCount:       myui.NewSignal(0),
		Query:              myui.NewSignal(""),
		Kind:               myui.NewSignal(""),
		Tag:                myui.NewSignal(""),
		Facets:             myui.NewSignalFunc(library.FacetCounts{}, nil),
		Summary:            myui.NewSignal("全部资产 · 0 条"),
		HasFilter:          myui.NewSignal(false),
		Theme:              myui.NewSignal(config.ThemeSystem),
		ImportOpen:         myui.NewSignal(false),
		TextOpen:           myui.NewSignal(false),
		PromptOpen:         myui.NewSignal(false),
		PromptPickOpen:     myui.NewSignal(false),
		DropHint:           myui.NewSignal(false),
		PendingFiles:       myui.NewSignalFunc([]string{}, nil),
		ImportKind:         myui.NewSignal(importKindAuto),
		ImportTags:         myui.NewSignal(""),
		TextTitle:          myui.NewSignal(""),
		TextBody:           myui.NewSignal(""),
		TextSource:         myui.NewSignal(""),
		TextTags:           myui.NewSignal(""),
		PromptID:           myui.NewSignal(""),
		PromptTitle:        myui.NewSignal(""),
		PromptBody:         myui.NewSignal(""),
		PromptTags:         myui.NewSignal(""),
		PromptSaved:        myui.NewSignal(false),
		PromptItems:        myui.NewSignalFunc([]library.Prompt{}, nil),
		promptVars:         map[string]*myui.Signal[string]{},
		SelectedID:         myui.NewSignal(""),
		InspectorAsset:     myui.NewSignalFunc(library.Asset{}, nil),
		InspectorNotes:     myui.NewSignal(""),
		InspectorTagDraft:  myui.NewSignal(""),
		InspectorHint:      myui.NewSignal(""),
		InspectorVideoErr:  myui.NewSignal(""),
		inspectorVars:      map[string]*myui.Signal[string]{},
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

const storageReconnectNotice = "已配置的存储位置无法访问。请重新连接，或选择已有的存储。Pinbox 不会在原位置创建空存储。"

// Restore opens -library, the configured storagePath, or the default
// managed storage. First launch creates a clean v1 store at the default
// path. A missing custom storagePath never creates an empty database.
func (s *Session) Restore(explicitPath string) {
	s.restoreTheme()
	if explicitPath != "" {
		s.LibraryPath.Set(explicitPath)
		if err := s.OpenAt(explicitPath); err != nil {
			s.markStorageUnavailable(explicitPath, "无法打开指定的存储位置。")
		}
		return
	}
	if s.store == nil {
		s.openManagedStorage("", false)
		return
	}
	prefs, err := s.store.Load()
	if err != nil {
		s.Notice.Set("无法读取本地偏好。")
		s.openManagedStorage("", false)
		return
	}
	custom := strings.TrimSpace(prefs.StoragePath) != ""
	path, err := config.ResolveStoragePath(prefs)
	if err != nil {
		s.Notice.Set("无法确定存储位置。")
		return
	}
	s.openManagedStorage(path, custom)
}

func (s *Session) openManagedStorage(path string, custom bool) {
	if strings.TrimSpace(path) == "" {
		resolved, err := config.DefaultStoragePath()
		if err != nil {
			s.Notice.Set("无法确定默认存储位置。")
			return
		}
		path = resolved
	}
	s.LibraryPath.Set(path)
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		if storageLooksOpenable(path) {
			if openErr := s.OpenAt(path); openErr != nil {
				s.markStorageUnavailable(path, storageReconnectNotice)
			}
			return
		}
		empty, emptyErr := storageDirEmpty(path)
		if emptyErr != nil {
			s.markStorageUnavailable(path, storageReconnectNotice)
			return
		}
		if empty && !custom {
			if createErr := s.CreateAt(path); createErr != nil {
				s.markStorageUnavailable(path, "无法在默认位置创建存储。")
			}
			return
		}
		s.markStorageUnavailable(path, storageReconnectNotice)
	case err == nil:
		s.markStorageUnavailable(path, storageReconnectNotice)
	case os.IsNotExist(err):
		if custom {
			s.markStorageUnavailable(path, storageReconnectNotice)
			return
		}
		if createErr := s.CreateAt(path); createErr != nil {
			s.markStorageUnavailable(path, "无法在默认位置创建存储。")
		}
	default:
		s.markStorageUnavailable(path, storageReconnectNotice)
	}
}

func (s *Session) markStorageUnavailable(path, notice string) {
	s.HasLibrary.Set(false)
	s.StorageUnavailable.Set(true)
	if path != "" {
		s.LibraryPath.Set(path)
	}
	if notice != "" {
		s.Notice.Set(notice)
	}
}

func storageLooksOpenable(path string) bool {
	_, err := os.Stat(filepath.Join(path, "library.db"))
	return err == nil
}

func storageDirEmpty(path string) (bool, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

// ReconnectStorage retries the configured or last shown storage path.
func (s *Session) ReconnectStorage() {
	path := strings.TrimSpace(s.LibraryPath.Peek())
	if path == "" && s.store != nil {
		if prefs, err := s.store.Load(); err == nil {
			path, _ = config.ResolveStoragePath(prefs)
		}
	}
	if path == "" {
		s.Notice.Set(storageReconnectNotice)
		return
	}
	if err := s.OpenAt(path); err != nil {
		s.markStorageUnavailable(path, storageReconnectNotice)
	}
}

// OpenExistingStorageFromPicker points Pinbox at an existing managed folder.
func (s *Session) OpenExistingStorageFromPicker() {
	path, err := s.pick("选择已有存储")
	if err != nil {
		s.Error.Set("无法打开文件夹选择窗口：" + err.Error())
		return
	}
	if path == "" {
		return
	}
	if err := s.OpenAt(path); err != nil {
		if s.Library() == nil {
			s.markStorageUnavailable(s.LibraryPath.Peek(), storageReconnectNotice)
		}
	}
}

// ChangeStorageFromPicker asks for an empty folder and relocates storage.
func (s *Session) ChangeStorageFromPicker() {
	if s.Library() == nil {
		s.Error.Set("请先打开存储再更改位置。")
		return
	}
	path, err := s.pick("更改存储位置")
	if err != nil {
		s.Error.Set("无法打开文件夹选择窗口：" + err.Error())
		return
	}
	if path == "" {
		return
	}
	if err := s.RelocateTo(path); err != nil {
		s.Error.Set(err.Error())
	}
}

// RelocateTo copies the current storage to dst, saves storagePath, and
// reopens the new folder. The original directory stays in place.
func (s *Session) RelocateTo(dst string) error {
	srcLib := s.Library()
	if srcLib == nil {
		err := fmt.Errorf("请先打开存储再更改位置。")
		s.Error.Set(err.Error())
		return err
	}
	src := srcLib.Root()
	s.Notice.Set("正在更改存储位置…")
	s.CloseInspector()
	if err := s.Close(); err != nil {
		s.Error.Set(err.Error())
		_ = s.OpenAt(src)
		return err
	}
	s.HasLibrary.Set(false)

	if err := library.Relocate(src, dst); err != nil {
		if reopenErr := s.OpenAt(src); reopenErr != nil {
			s.markStorageUnavailable(src, storageReconnectNotice)
		}
		s.Error.Set(err.Error())
		s.Notice.Set("")
		return err
	}

	abs, err := filepath.Abs(dst)
	if err != nil {
		abs = dst
	}
	if s.store != nil {
		if err := s.store.RememberLibrary(abs); err != nil {
			_ = s.OpenAt(src)
			fail := fmt.Errorf("存储已复制到新位置，但无法保存偏好，已回到原位置")
			s.Error.Set(fail.Error())
			s.Notice.Set("")
			return fail
		}
	}
	if err := s.OpenAt(abs); err != nil {
		_ = s.OpenAt(src)
		s.Error.Set("无法打开新的存储位置，已回到原位置。")
		s.Notice.Set("")
		return err
	}
	s.Notice.Set("已更改存储位置。原来的文件夹仍保留在磁盘上。")
	s.Error.Set("")
	return nil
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

// ReloadAssets refreshes the canvas, facet counts and filtered results.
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

// SelectTag toggles one tag. Clicking the active tag clears it.
func (s *Session) SelectTag(name string) {
	if s.Tag.Peek() == name {
		s.Tag.Set("")
	} else {
		s.Tag.Set(name)
	}
	_ = s.refreshView()
}

// ClearFilters returns to the whole library.
func (s *Session) ClearFilters() {
	s.Query.Set("")
	s.Kind.Set("")
	s.Tag.Set("")
	_ = s.refreshView()
}

// SelectAsset opens the right inspector on one asset. Clicking another
// card switches the inspector to that asset.
func (s *Session) SelectAsset(id string) {
	if s == nil || id == "" {
		return
	}
	if s.SelectedID.Peek() != "" && s.SelectedID.Peek() != id {
		s.SaveInspectorNotes()
	}
	lib := s.Library()
	if lib == nil {
		s.Error.Set("请先打开资料库再查看资产。")
		return
	}
	asset, err := lib.EnsureVisuals(id)
	if err != nil {
		asset, err = lib.GetAsset(id)
		if err != nil {
			s.Error.Set(err.Error())
			return
		}
	}
	s.releaseInspectorVideo()
	s.SelectedID.Set(asset.ID)
	s.InspectorAsset.Set(asset)
	s.InspectorNotes.Set(asset.Notes)
	s.InspectorTagDraft.Set("")
	s.InspectorHint.Set("")
	s.InspectorVideoErr.Set("")
	s.resetInspectorPromptVars()
	InspectorOf(s).Open.Set(true)
	if asset.Kind == library.KindVideo {
		s.openInspectorVideo(asset)
	}
	if err := s.ReloadAssets(); err != nil {
		s.Error.Set(err.Error())
	}
	s.Error.Set("")
}

// CloseInspector hides the right panel and releases playback. Center
// filters and search stay as they were.
func (s *Session) CloseInspector() {
	if s == nil {
		return
	}
	s.SaveInspectorNotes()
	s.releaseInspectorVideo()
	s.SelectedID.Set("")
	s.InspectorAsset.Set(library.Asset{})
	s.InspectorNotes.Set("")
	s.InspectorTagDraft.Set("")
	s.InspectorHint.Set("")
	s.InspectorVideoErr.Set("")
	s.resetInspectorPromptVars()
	InspectorOf(s).Open.Set(false)
	_ = s.ReloadAssets()
}

// CopyActivePrompt copies the prompt currently shown in the inspector.
// Issue #7 wires Cmd/Ctrl+Shift+C to this helper.
func (s *Session) CopyActivePrompt() {
	if s == nil {
		return
	}
	asset := s.InspectorAsset.Peek()
	if !library.IsPromptAsset(asset) {
		return
	}
	raw := true
	p := library.AsPrompt(asset)
	if len(p.Variables) > 0 && inspectorPromptFilled(s, p) {
		raw = false
	}
	s.copyInspectorPrompt(raw)
}

// SaveInspectorNotes writes the notes field back to library.db.
func (s *Session) SaveInspectorNotes() {
	if s == nil {
		return
	}
	id := s.SelectedID.Peek()
	if id == "" {
		return
	}
	lib := s.Library()
	if lib == nil {
		return
	}
	notes := s.InspectorNotes.Peek()
	current := s.InspectorAsset.Peek()
	if current.ID == id && current.Notes == notes {
		return
	}
	updated, err := lib.UpdateNotes(id, notes)
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.InspectorAsset.Set(updated)
}

// AddInspectorTag attaches the draft tag to the selected asset.
func (s *Session) AddInspectorTag() {
	if s == nil {
		return
	}
	id := s.SelectedID.Peek()
	name := s.InspectorTagDraft.Peek()
	lib := s.Library()
	if id == "" || lib == nil {
		return
	}
	updated, err := lib.AddTag(id, name)
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.InspectorAsset.Set(updated)
	s.InspectorTagDraft.Set("")
	if err := s.ReloadAssets(); err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.Error.Set("")
	s.InspectorHint.Set("已添加标签。")
}

// RemoveInspectorTag detaches one tag from the selected asset.
func (s *Session) RemoveInspectorTag(name string) {
	if s == nil {
		return
	}
	id := s.SelectedID.Peek()
	lib := s.Library()
	if id == "" || lib == nil {
		return
	}
	updated, err := lib.RemoveTag(id, name)
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.InspectorAsset.Set(updated)
	if err := s.ReloadAssets(); err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.Error.Set("")
	s.InspectorHint.Set("已去掉标签。")
}

// CopyInspectorHex copies one dominant color and shows a short hint.
func (s *Session) CopyInspectorHex(hex string) {
	hex = library.NormalizeHex(hex)
	if hex == "" {
		return
	}
	s.writeClipboard(hex)
	showCopyToast(copiedHexMessage(hex))
}

// InspectorPromptVarSignal is the fill-in field for one inspector prompt variable.
func (s *Session) InspectorPromptVarSignal(name string) *myui.Signal[string] {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inspectorVars == nil {
		s.inspectorVars = map[string]*myui.Signal[string]{}
	}
	if sig, ok := s.inspectorVars[name]; ok {
		return sig
	}
	sig := myui.NewSignal("")
	s.inspectorVars[name] = sig
	return sig
}

func (s *Session) inspectorPromptValues() map[string]string {
	p := library.AsPrompt(s.InspectorAsset.Peek())
	out := make(map[string]string, len(p.Variables))
	for _, name := range p.Variables {
		out[name] = s.InspectorPromptVarSignal(name).Peek()
	}
	return out
}

func (s *Session) copyInspectorPrompt(raw bool) {
	p := library.AsPrompt(s.InspectorAsset.Peek())
	text := library.PromptCopyText(p, s.inspectorPromptValues(), raw)
	s.writeClipboard(text)
	showCopyToast(copiedPromptMessage(raw, len(p.Variables) > 0))
}

func inspectorPromptFilled(s *Session, p library.Prompt) bool {
	for _, name := range p.Variables {
		if s.InspectorPromptVarSignal(name).Peek() != "" {
			return true
		}
	}
	return false
}

func (s *Session) resetInspectorPromptVars() {
	s.mu.Lock()
	s.inspectorVars = map[string]*myui.Signal[string]{}
	s.mu.Unlock()
}

func (s *Session) writeClipboard(text string) {
	if s == nil {
		return
	}
	s.lastCopied = text
	// Shortcut helpers may be invoked from tests outside a window; button
	// clicks still write through the live MyGo context.
	defer func() { _ = recover() }()
	myui.Current().WriteClipboard(text)
}

// ChooseTheme switches system, light or dark immediately and remembers the choice.
func (s *Session) ChooseTheme(name string) {
	name = config.NormalizeTheme(name)
	s.Theme.Set(name)
	if s.store == nil {
		return
	}
	if err := s.store.RememberTheme(name); err != nil {
		s.Notice.Set("外观已切换，但无法保存偏好。")
	}
}

func (s *Session) restoreTheme() {
	if s.store == nil {
		return
	}
	prefs, err := s.store.Load()
	if err != nil {
		return
	}
	s.Theme.Set(config.NormalizeTheme(prefs.Theme))
}

// Close releases the current library.
func (s *Session) Close() error {
	s.releaseInspectorVideo()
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
	s.CloseInspector()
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
	s.LibraryName.Set("Pinbox")
	s.LibraryPath.Set(next.Root())
	s.HasLibrary.Set(true)
	s.StorageUnavailable.Set(false)
	s.Error.Set("")
	s.Notice.Set("")
	if err := s.refreshView(); err != nil {
		s.Error.Set(err.Error())
		return err
	}
	if store != nil {
		if err := store.RememberLibrary(next.Root()); err != nil {
			s.Notice.Set("存储已打开，但无法保存位置。")
		}
	}
	s.closeEditors()
	return nil
}

func (s *Session) refreshLibrary(lib *library.Library) error {
	_, err := lib.Count()
	return err
}

func (s *Session) resetFilters() {
	s.Query.Set("")
	s.Kind.Set("")
	s.Tag.Set("")
}

func (s *Session) currentFilter() library.Filter {
	f := library.Filter{
		Query: strings.TrimSpace(s.Query.Peek()),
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
	counts, err := lib.FacetCounts(filter)
	if err != nil {
		return err
	}
	if s.dropMissingTags(counts) {
		filter = s.currentFilter()
		counts, err = lib.FacetCounts(filter)
		if err != nil {
			return err
		}
	}
	counts, err = mergeOpenKindFacets(lib, filter, counts)
	if err != nil {
		return err
	}
	assets, err := lib.FilterAssets(filter)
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

func (s *Session) dropMissingTags(counts library.FacetCounts) bool {
	tag := s.Tag.Peek()
	if tag == "" {
		return false
	}
	if facetCountOf(counts.Tags, tag) > 0 {
		return false
	}
	s.Tag.Set("")
	return true
}

func facetCountOf(items []library.FacetCount, value string) int {
	for _, item := range items {
		if item.Value == value {
			return item.Count
		}
	}
	return 0
}

func filterActive(f library.Filter) bool {
	return strings.TrimSpace(f.Query) != "" || len(f.Kinds) > 0 || len(f.Tags) > 0
}

func filterSummary(f library.Filter, n int) string {
	parts := make([]string, 0, 4)
	if len(f.Kinds) == 1 {
		parts = append(parts, kindTitle(f.Kinds[0]))
	} else {
		parts = append(parts, "全部资产")
	}
	if len(f.Tags) == 1 {
		parts = append(parts, f.Tags[0])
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
	case "audio":
		return "音频"
	case "file":
		return "文件"
	default:
		return string(k)
	}
}

func mergeOpenKindFacets(lib *library.Library, filter library.Filter, counts library.FacetCounts) (library.FacetCounts, error) {
	all, err := lib.ListAssets()
	if err != nil {
		return counts, err
	}
	known := map[string]bool{"": true}
	for _, item := range counts.Kinds {
		known[item.Value] = true
	}
	extra := make([]string, 0)
	for _, asset := range all {
		kind := strings.TrimSpace(string(asset.Kind))
		if kind == "" || known[kind] {
			continue
		}
		known[kind] = true
		extra = append(extra, kind)
	}
	if len(extra) == 0 {
		return counts, nil
	}
	sort.Strings(extra)
	scope := library.Filter{Query: filter.Query, Tags: append([]string{}, filter.Tags...)}
	matched, err := lib.FilterAssets(scope)
	if err != nil {
		return counts, err
	}
	for _, kind := range extra {
		n := 0
		for _, asset := range matched {
			if string(asset.Kind) == kind {
				n++
			}
		}
		counts.Kinds = append(counts.Kinds, library.FacetCount{
			Value: kind,
			Label: kindTitle(library.Kind(kind)),
			Count: n,
		})
	}
	return counts, nil
}

const (
	importKindAuto  = "自动"
	importKindImage = "图片"
	importKindVideo = "视频"
	importKindText  = "文本"
)

// SetFilePicker replaces the file picker after the native window exists.
func (s *Session) SetFilePicker(picker FilePicker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if picker != nil {
		s.filePicker = picker
	}
}

// HandleDrop opens the import dialog for files dropped on the window.
func (s *Session) HandleDrop(paths []string) {
	s.DropHint.Set(false)
	if !s.HasLibrary.Peek() {
		s.Error.Set("请先打开资料库再导入。")
		return
	}
	s.beginImport(paths)
}

// ImportFromPicker asks for files, then opens the import dialog.
func (s *Session) ImportFromPicker() {
	if !s.HasLibrary.Peek() {
		s.Error.Set("请先打开资料库再导入。")
		return
	}
	s.mu.Lock()
	picker := s.filePicker
	s.mu.Unlock()
	if picker == nil {
		s.Error.Set("未配置文件选择")
		return
	}
	paths, err := picker.PickFiles("导入文件")
	if err != nil {
		s.Error.Set("无法打开文件选择窗口：" + err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	s.beginImport(paths)
}

// ConfirmImport copies pending files into the current library.
func (s *Session) ConfirmImport() {
	lib := s.Library()
	if lib == nil {
		s.Error.Set("请先打开资料库再导入。")
		return
	}
	paths := append([]string{}, s.PendingFiles.Peek()...)
	if len(paths) == 0 {
		s.Error.Set("没有选择要导入的文件")
		return
	}
	opt := library.ImportOptions{
		Kind: kindFromImportLabel(s.ImportKind.Peek()),
		Tags: library.ParseTagList(s.ImportTags.Peek()),
	}
	assets, errs := lib.ImportFiles(paths, opt)
	_ = s.ReloadAssets()
	s.ImportOpen.Set(false)
	s.PendingFiles.Set([]string{})
	if len(errs) > 0 {
		s.Error.Set(errs[0].Error())
		if len(assets) > 0 {
			s.Notice.Set(fmt.Sprintf("已导入 %d 个文件，另有 %d 个没有收进来。", len(assets), len(errs)))
		} else {
			s.Notice.Set("")
		}
		return
	}
	s.Error.Set("")
	s.Notice.Set(fmt.Sprintf("已导入 %d 个文件。", len(assets)))
}

// CancelImport closes the import dialog without writing anything.
func (s *Session) CancelImport() {
	s.ImportOpen.Set(false)
	s.PendingFiles.Set([]string{})
}

// OpenTextDraft shows the snippet editor.
func (s *Session) OpenTextDraft() {
	if !s.HasLibrary.Peek() {
		s.Error.Set("请先打开资料库再新建文本。")
		return
	}
	s.TextTitle.Set("")
	s.TextBody.Set("")
	s.TextSource.Set("")
	s.TextTags.Set("")
	s.TextOpen.Set(true)
}

// SaveTextDraft writes a text snippet without a file.
func (s *Session) SaveTextDraft() {
	lib := s.Library()
	if lib == nil {
		s.Error.Set("请先打开资料库再新建文本。")
		return
	}
	_, err := lib.CreateText(library.TextDraft{
		Title:  s.TextTitle.Peek(),
		Body:   s.TextBody.Peek(),
		Source: s.TextSource.Peek(),
		Tags:   library.ParseTagList(s.TextTags.Peek()),
	})
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	_ = s.ReloadAssets()
	s.TextOpen.Set(false)
	s.Error.Set("")
	s.Notice.Set("已保存文本摘录。")
}

// OpenNewPrompt shows a blank prompt editor.
func (s *Session) OpenNewPrompt() {
	if !s.HasLibrary.Peek() {
		s.Error.Set("请先打开资料库再新建提示词。")
		return
	}
	s.resetPromptForm()
	s.PromptOpen.Set(true)
}

// OpenPromptPicker lists existing prompts so one can be reopened.
func (s *Session) OpenPromptPicker() {
	if !s.HasLibrary.Peek() {
		s.Error.Set("请先打开资料库再打开提示词。")
		return
	}
	if err := s.reloadPrompts(); err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.PromptPickOpen.Set(true)
}

// OpenPrompt loads a saved prompt into the editor.
func (s *Session) OpenPrompt(id string) {
	lib := s.Library()
	if lib == nil {
		s.Error.Set("请先打开资料库再打开提示词。")
		return
	}
	p, err := lib.GetPrompt(id)
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.resetPromptForm()
	s.PromptID.Set(p.ID)
	s.PromptTitle.Set(p.Title)
	s.PromptBody.Set(p.Body)
	s.PromptTags.Set(joinTagNames(p.Tags))
	s.PromptSaved.Set(true)
	s.PromptPickOpen.Set(false)
	s.PromptOpen.Set(true)
}

// SavePrompt creates or updates the prompt currently in the editor.
func (s *Session) SavePrompt() {
	lib := s.Library()
	if lib == nil {
		s.Error.Set("请先打开资料库再保存提示词。")
		return
	}
	draft := library.PromptDraft{
		Title: s.PromptTitle.Peek(),
		Body:  s.PromptBody.Peek(),
		Tags:  library.ParseTagList(s.PromptTags.Peek()),
	}
	var (
		asset library.Asset
		err   error
	)
	if id := s.PromptID.Peek(); id == "" {
		asset, err = lib.CreatePrompt(draft)
	} else {
		asset, err = lib.UpdatePrompt(id, draft)
	}
	if err != nil {
		s.Error.Set(err.Error())
		return
	}
	s.PromptID.Set(asset.ID)
	s.PromptSaved.Set(true)
	_ = s.ReloadAssets()
	_ = s.reloadPrompts()
	s.Error.Set("")
	s.Notice.Set("已保存提示词。")
}

// CurrentPrompt is the editor contents as a prompt view.
func (s *Session) CurrentPrompt() library.Prompt {
	return library.AsPrompt(library.Asset{
		ID:    s.PromptID.Peek(),
		Kind:  library.KindText,
		Title: s.PromptTitle.Peek(),
		Body:  s.PromptBody.Peek(),
	})
}

// PromptVarSignal returns the fill-in field for one variable name.
func (s *Session) PromptVarSignal(name string) *myui.Signal[string] {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.promptVars == nil {
		s.promptVars = map[string]*myui.Signal[string]{}
	}
	if sig, ok := s.promptVars[name]; ok {
		return sig
	}
	sig := myui.NewSignal("")
	s.promptVars[name] = sig
	return sig
}

// PromptVarValues reads the current fill-in values.
func (s *Session) PromptVarValues() map[string]string {
	p := s.CurrentPrompt()
	out := make(map[string]string, len(p.Variables))
	for _, name := range p.Variables {
		out[name] = s.PromptVarSignal(name).Peek()
	}
	return out
}

// PromptClipboardText returns rendered or raw prompt text for copying.
func (s *Session) PromptClipboardText(raw bool) string {
	return library.PromptCopyText(s.CurrentPrompt(), s.PromptVarValues(), raw)
}

func (s *Session) beginImport(paths []string) {
	clean := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path != "" {
			clean = append(clean, path)
		}
	}
	if len(clean) == 0 {
		s.Error.Set("没有选择要导入的文件")
		return
	}
	s.PendingFiles.Set(clean)
	s.ImportKind.Set(importKindAuto)
	s.ImportTags.Set("")
	s.Error.Set("")
	s.ImportOpen.Set(true)
}

func (s *Session) resetPromptForm() {
	s.PromptID.Set("")
	s.PromptTitle.Set("")
	s.PromptBody.Set("")
	s.PromptTags.Set("")
	s.PromptSaved.Set(false)
	s.mu.Lock()
	s.promptVars = map[string]*myui.Signal[string]{}
	s.mu.Unlock()
}

func (s *Session) reloadPrompts() error {
	lib := s.Library()
	if lib == nil {
		s.PromptItems.Set([]library.Prompt{})
		return nil
	}
	items, err := lib.ListPrompts()
	if err != nil {
		return err
	}
	s.PromptItems.Set(items)
	return nil
}

func (s *Session) closeEditors() {
	s.ImportOpen.Set(false)
	s.TextOpen.Set(false)
	s.PromptOpen.Set(false)
	s.PromptPickOpen.Set(false)
	s.PendingFiles.Set([]string{})
}

func kindFromImportLabel(label string) library.Kind {
	switch label {
	case importKindImage:
		return library.KindImage
	case importKindVideo:
		return library.KindVideo
	case importKindText:
		return library.KindText
	default:
		return ""
	}
}

func joinTagNames(tags []library.Tag) string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return strings.Join(names, ", ")
}
