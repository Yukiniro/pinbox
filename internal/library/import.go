package library

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// ImportOptions controls one file import. Kind may be empty to infer from
// the file; design is never inferred and must be chosen explicitly.
type ImportOptions struct {
	Kind      Kind
	Title     string
	SpaceName string
	Tags      []Tag
	Source    string
}

// TextDraft is a snippet created without a file.
type TextDraft struct {
	Title     string
	Body      string
	Source    string
	SpaceName string
	Tags      []Tag
}

var (
	imageExts = map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".webp": "image/webp",
		".bmp":  "image/bmp",
		".tif":  "image/tiff",
		".tiff": "image/tiff",
	}
	videoExts = map[string]string{
		".mp4":  "video/mp4",
		".mov":  "video/quicktime",
		".m4v":  "video/x-m4v",
		".webm": "video/webm",
		".mkv":  "video/x-matroska",
	}
	textExts = map[string]string{
		".txt":      "text/plain",
		".md":       "text/markdown",
		".markdown": "text/markdown",
		".text":     "text/plain",
	}
)

// ImportFile copies one file into files/ and writes a single asset row.
// Failure leaves neither a DB record nor an orphaned copy.
func (l *Library) ImportFile(path string, opt ImportOptions) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return Asset{}, fmt.Errorf("没有选择要导入的文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Asset{}, fmt.Errorf("找不到要导入的文件：%s", path)
		}
		return Asset{}, fmt.Errorf("无法读取文件：%s", filepath.Base(path))
	}
	if info.IsDir() {
		return Asset{}, unsupportedFile(path)
	}

	kind, mime, err := classifyImport(path, opt.Kind)
	if err != nil {
		return Asset{}, err
	}

	src, err := os.Open(path)
	if err != nil {
		return Asset{}, fmt.Errorf("无法读取文件：%s", filepath.Base(path))
	}
	defer src.Close()

	rel, err := l.StoreFile(filepath.Base(path), src)
	if err != nil {
		return Asset{}, fmt.Errorf("无法把文件复制进资料库：%s", filepath.Base(path))
	}

	asset := Asset{
		Kind:      kind,
		Title:     importTitle(opt.Title, path),
		RelPath:   rel,
		SpaceName: strings.TrimSpace(opt.SpaceName),
		Tags:      opt.Tags,
		MIME:      mime,
		Source:    strings.TrimSpace(opt.Source),
	}
	if err := fillImportedAsset(path, &asset); err != nil {
		l.removeStored(rel)
		return Asset{}, err
	}

	inserted, err := l.InsertAsset(asset)
	if err != nil {
		l.removeStored(rel)
		return Asset{}, err
	}
	return inserted, nil
}

// ImportFiles imports each path independently. Successful files stay;
// failed files leave the library otherwise unchanged.
func (l *Library) ImportFiles(paths []string, opt ImportOptions) ([]Asset, []error) {
	var assets []Asset
	var errs []error
	for _, path := range paths {
		asset, err := l.ImportFile(path, opt)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		assets = append(assets, asset)
	}
	return assets, errs
}

// CreateText stores a text snippet without copying a file.
func (l *Library) CreateText(draft TextDraft) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
	body := strings.TrimSpace(draft.Body)
	if body == "" {
		return Asset{}, fmt.Errorf("文本内容不能为空")
	}
	title := strings.TrimSpace(draft.Title)
	if title == "" {
		title = firstLine(body)
	}
	return l.InsertAsset(Asset{
		Kind:      KindText,
		Title:     title,
		Body:      body,
		Source:    strings.TrimSpace(draft.Source),
		SpaceName: strings.TrimSpace(draft.SpaceName),
		Tags:      draft.Tags,
		MIME:      "text/plain",
	})
}

// ParseTagList splits comma-separated tags, including Chinese commas.
func ParseTagList(raw string) []Tag {
	raw = strings.ReplaceAll(raw, "，", ",")
	parts := strings.Split(raw, ",")
	out := make([]Tag, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, Tag{Name: name})
	}
	return out
}

func classifyImport(path string, want Kind) (Kind, string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	inferred, mime, ok := inferKind(ext)
	if !ok {
		return "", "", unsupportedFile(path)
	}
	if want == "" {
		return inferred, mime, nil
	}
	switch want {
	case KindImage, KindDesign:
		if inferred != KindImage {
			return "", "", fmt.Errorf("「%s」不是图片，无法按%s导入。这个文件没有收进来。", filepath.Base(path), kindWord(want))
		}
		return want, mime, nil
	case KindVideo:
		if inferred != KindVideo {
			return "", "", fmt.Errorf("「%s」不是视频，无法按视频导入。这个文件没有收进来。", filepath.Base(path))
		}
		return KindVideo, mime, nil
	case KindText:
		if inferred != KindText {
			return "", "", fmt.Errorf("「%s」不是文本，无法按文本导入。这个文件没有收进来。", filepath.Base(path))
		}
		return KindText, mime, nil
	default:
		return "", "", fmt.Errorf("不能按该类型导入文件")
	}
}

func inferKind(ext string) (Kind, string, bool) {
	if mime, ok := imageExts[ext]; ok {
		return KindImage, mime, true
	}
	if mime, ok := videoExts[ext]; ok {
		return KindVideo, mime, true
	}
	if mime, ok := textExts[ext]; ok {
		return KindText, mime, true
	}
	return "", "", false
}

func fillImportedAsset(path string, asset *Asset) error {
	switch asset.Kind {
	case KindText:
		body, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("无法读取文本：%s", filepath.Base(path))
		}
		if !utf8.Valid(body) {
			return fmt.Errorf("「%s」不是有效的 UTF-8 文本。这个文件没有收进来。", filepath.Base(path))
		}
		asset.Body = string(body)
	case KindImage, KindDesign:
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		cfg, _, err := image.DecodeConfig(f)
		if err == nil {
			asset.Width = cfg.Width
			asset.Height = cfg.Height
		}
		_, _ = io.Copy(io.Discard, f)
		fillAssetColors(path, asset)
	case KindVideo:
		fillAssetMetadata(path, asset)
		fillAssetColors(path, asset)
	}
	return nil
}

func importTitle(title, path string) string {
	title = strings.TrimSpace(title)
	if title != "" {
		return title
	}
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if name == "" {
		return base
	}
	return name
}

func unsupportedFile(path string) error {
	return fmt.Errorf("不支持的文件类型：%s。这个文件没有收进来。", filepath.Base(path))
}

func kindWord(k Kind) string {
	switch k {
	case KindDesign:
		return "设计资产"
	case KindImage:
		return "图片"
	case KindVideo:
		return "视频"
	case KindText:
		return "文本"
	default:
		return string(k)
	}
}

func firstLine(body string) string {
	body = strings.TrimSpace(body)
	if i := strings.IndexAny(body, "\r\n"); i >= 0 {
		body = strings.TrimSpace(body[:i])
	}
	if body == "" {
		return "文本摘录"
	}
	runes := []rune(body)
	if len(runes) > 40 {
		return string(runes[:40])
	}
	return body
}

func (l *Library) removeStored(rel string) {
	if rel == "" {
		return
	}
	abs, err := l.AbsPath(rel)
	if err != nil {
		return
	}
	_ = os.Remove(abs)
}
