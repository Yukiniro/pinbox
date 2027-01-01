package icon

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPNGIsSquare1024(t *testing.T) {
	cfg, err := png.DecodeConfig(bytes.NewReader(PNG))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if cfg.Width != 1024 || cfg.Height != 1024 {
		t.Fatalf("PNG size = %dx%d, want 1024x1024", cfg.Width, cfg.Height)
	}
}

func TestSVGIsSquare1024(t *testing.T) {
	var root struct {
		XMLName xml.Name `xml:"svg"`
		Width   string   `xml:"width,attr"`
		Height  string   `xml:"height,attr"`
		ViewBox string   `xml:"viewBox,attr"`
	}
	if err := xml.Unmarshal(SVG, &root); err != nil {
		t.Fatalf("parse SVG: %v", err)
	}
	if root.Width != "1024" || root.Height != "1024" {
		t.Fatalf("SVG size = %sx%s, want 1024x1024", root.Width, root.Height)
	}
	if root.ViewBox != "0 0 1024 1024" {
		t.Fatalf("SVG viewBox = %q, want %q", root.ViewBox, "0 0 1024 1024")
	}
}

func TestMyGoConfigPointsAtIcon(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	data, err := os.ReadFile(filepath.Join(root, "mygo.json"))
	if err != nil {
		t.Fatalf("read mygo.json: %v", err)
	}

	var cfg struct {
		Name       string `json:"name"`
		Identifier string `json:"identifier"`
		Version    string `json:"version"`
		Icon       string `json:"icon"`
		Main       string `json:"main"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse mygo.json: %v", err)
	}
	if cfg.Name != "Pinbox" {
		t.Fatalf("name = %q, want Pinbox", cfg.Name)
	}
	if cfg.Identifier != "com.yukiniro.pinbox" {
		t.Fatalf("identifier = %q, want com.yukiniro.pinbox", cfg.Identifier)
	}
	if cfg.Icon != "assets/icon/pinbox-icon.png" {
		t.Fatalf("icon = %q, want assets/icon/pinbox-icon.png", cfg.Icon)
	}
	if cfg.Main != "./cmd/pinbox" {
		t.Fatalf("main = %q, want ./cmd/pinbox", cfg.Main)
	}

	iconPath := filepath.Join(root, filepath.FromSlash(cfg.Icon))
	pngBytes, err := os.ReadFile(iconPath)
	if err != nil {
		t.Fatalf("read icon %s: %v", cfg.Icon, err)
	}
	if !bytes.Equal(pngBytes, PNG) {
		t.Fatal("mygo.json icon does not match embedded pinbox-icon.png")
	}
}
