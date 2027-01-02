package library

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/ui/video"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// ProbeImage reads width and height from a still image file.
func ProbeImage(path string) (width, height int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// ProbeVideo reads dimensions and duration with the system media reader.
func ProbeVideo(path string) (width, height, durationMS int, err error) {
	r, err := video.NewReader(path, video.ReaderOptions{Software: true})
	if err != nil {
		return 0, 0, 0, err
	}
	defer r.Close()
	width, height = r.Size()
	durationMS = int(r.Duration() / time.Millisecond)
	if width <= 0 || height <= 0 {
		return 0, 0, 0, fmt.Errorf("无法读取视频尺寸")
	}
	return width, height, durationMS, nil
}

func fillAssetMetadata(path string, asset *Asset) {
	if asset == nil || path == "" {
		return
	}
	switch asset.Kind {
	case KindImage, KindDesign:
		if asset.Width > 0 && asset.Height > 0 {
			return
		}
		w, h, err := ProbeImage(path)
		if err == nil {
			asset.Width, asset.Height = w, h
		}
	case KindVideo:
		if asset.Width > 0 && asset.Height > 0 && asset.DurationMS > 0 {
			return
		}
		w, h, dur, err := ProbeVideo(path)
		if err != nil {
			return
		}
		if asset.Width == 0 {
			asset.Width = w
		}
		if asset.Height == 0 {
			asset.Height = h
		}
		if asset.DurationMS == 0 {
			asset.DurationMS = dur
		}
	}
}

// EnsureVisuals fills missing dimensions, duration and dominant colors
// from the stored file, then writes them back to library.db.
func (l *Library) EnsureVisuals(id string) (Asset, error) {
	a, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	if a.RelPath == "" {
		return a, nil
	}
	abs, err := l.AbsPath(a.RelPath)
	if err != nil {
		return a, err
	}
	beforeW, beforeH, beforeD := a.Width, a.Height, a.DurationMS
	beforeColors := len(a.DominantColors)
	fillAssetMetadata(abs, &a)
	fillAssetColors(abs, &a)
	if a.Width == beforeW && a.Height == beforeH && a.DurationMS == beforeD && len(a.DominantColors) == beforeColors {
		return a, nil
	}
	a.UpdatedAt = time.Now().UTC()
	return l.updateAsset(a)
}

// UpdateNotes rewrites notes and refreshes the FTS index.
func (l *Library) UpdateNotes(id, notes string) (Asset, error) {
	a, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	a.Notes = notes
	a.UpdatedAt = time.Now().UTC()
	return l.updateAsset(a)
}

// AddTag attaches a tag to an asset. Empty names are ignored.
func (l *Library) AddTag(id, name string) (Asset, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Asset{}, fmt.Errorf("标签不能为空")
	}
	a, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	if assetHasTag(a, name) {
		return a, nil
	}
	a.Tags = append(a.Tags, Tag{Name: name})
	a.UpdatedAt = time.Now().UTC()
	return l.updateAsset(a)
}

// RemoveTag detaches one tag from an asset.
func (l *Library) RemoveTag(id, name string) (Asset, error) {
	name = strings.TrimSpace(name)
	a, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	kept := make([]Tag, 0, len(a.Tags))
	for _, tag := range a.Tags {
		if tag.Name == name || tag.ID == name {
			continue
		}
		kept = append(kept, tag)
	}
	a.Tags = kept
	a.UpdatedAt = time.Now().UTC()
	return l.updateAsset(a)
}

// FormatDurationMS renders a duration for the inspector.
func FormatDurationMS(ms int) string {
	if ms <= 0 {
		return ""
	}
	sec := ms / 1000
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// FormatDimensions renders width × height when both are known.
func FormatDimensions(width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	return fmt.Sprintf("%d×%d", width, height)
}
