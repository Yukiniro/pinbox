package theme

import "testing"

func TestOrbitPaletteHex(t *testing.T) {
	if LightChrome != "#F4F4F5" || LightPanel != "#FFFFFF" || LightPanelEdge != "#E6E6E8" || LightSelect != "#E4E4E7" {
		t.Fatalf("light palette drifted: %#v", LightPalette())
	}
	if DarkChrome != "#121214" || DarkPanel != "#1A1A1E" || DarkCard != "#222227" || DarkSelect != "#2A2A30" {
		t.Fatalf("dark palette drifted: %#v", DarkPalette())
	}
	if PanelRadius != 12 || PanelBorder != 1 {
		t.Fatalf("panel metrics = %d / %d", PanelRadius, PanelBorder)
	}
	if Light().Dark {
		t.Fatal("light theme marked dark")
	}
	if !Dark().Dark {
		t.Fatal("dark theme not marked dark")
	}
}
