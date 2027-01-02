package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Orbit semantic colors. Light and dark stay in gray layers; selection is
// a soft gray capsule, never a saturated accent bar.
const (
	LightChrome        = "#F4F4F5"
	LightPanel         = "#FFFFFF"
	LightPanelEdge     = "#E6E6E8"
	LightSelect        = "#E4E4E7"
	LightCard          = "#FFFFFF"
	LightText          = "#18181B"
	LightMuted         = "#71717A"
	LightHover         = "#EEEEF0"
	LightPressed       = "#E4E4E7"
	LightSelectHover   = "#DCDCE0"
	LightSelectPressed = "#D4D4D8"
	LightHoverEdge     = "#D4D4D8"
	DarkChrome         = "#121214"
	DarkPanel          = "#1A1A1E"
	DarkPanelEdge      = "#2A2A30"
	DarkSelect         = "#2A2A30"
	DarkCard           = "#222227"
	DarkText           = "#F4F4F5"
	DarkMuted          = "#A1A1AA"
	DarkHover          = "#26262B"
	DarkPressed        = "#2A2A30"
	DarkSelectHover    = "#323238"
	DarkSelectPressed  = "#3A3A42"
	DarkHoverEdge      = "#3F3F46"
	PanelRadius        = 12
	PanelBorder        = 1
)

// Palette is the Orbit surface set for one appearance.
type Palette struct {
	Dark          bool
	Chrome        style.Color
	Panel         style.Color
	PanelEdge     style.Color
	Select        style.Color
	Card          style.Color
	Text          style.Color
	Muted         style.Color
	Hover         style.Color
	Pressed       style.Color
	SelectHover   style.Color
	SelectPressed style.Color
	HoverEdge     style.Color
}

// LightPalette is the Linear Orbit light workbench.
func LightPalette() Palette {
	return Palette{
		Chrome:        style.Hex(LightChrome),
		Panel:         style.Hex(LightPanel),
		PanelEdge:     style.Hex(LightPanelEdge),
		Select:        style.Hex(LightSelect),
		Card:          style.Hex(LightCard),
		Text:          style.Hex(LightText),
		Muted:         style.Hex(LightMuted),
		Hover:         style.Hex(LightHover),
		Pressed:       style.Hex(LightPressed),
		SelectHover:   style.Hex(LightSelectHover),
		SelectPressed: style.Hex(LightSelectPressed),
		HoverEdge:     style.Hex(LightHoverEdge),
	}
}

// DarkPalette is the Linear Orbit dark workbench.
func DarkPalette() Palette {
	return Palette{
		Dark:          true,
		Chrome:        style.Hex(DarkChrome),
		Panel:         style.Hex(DarkPanel),
		PanelEdge:     style.Hex(DarkPanelEdge),
		Select:        style.Hex(DarkSelect),
		Card:          style.Hex(DarkCard),
		Text:          style.Hex(DarkText),
		Muted:         style.Hex(DarkMuted),
		Hover:         style.Hex(DarkHover),
		Pressed:       style.Hex(DarkPressed),
		SelectHover:   style.Hex(DarkSelectHover),
		SelectPressed: style.Hex(DarkSelectPressed),
		HoverEdge:     style.Hex(DarkHoverEdge),
	}
}

// Light is the MyGo theme for the light Orbit shell.
func Light() *ui.Theme {
	t := ui.LightTheme()
	p := LightPalette()
	t.Background = p.Chrome
	t.Surface = p.Panel
	t.SurfaceHover = p.Select
	t.SurfacePressed = style.Hex("#D4D4D8")
	t.Border = p.PanelEdge
	t.Text = p.Text
	t.TextMuted = p.Muted
	t.Accent = style.Hex("#3F3F46")
	t.AccentHover = style.Hex("#27272A")
	t.AccentPressed = style.Hex("#18181B")
	t.AccentText = style.Hex("#FAFAFA")
	t.InactiveAccent = p.Muted
	t.Selection = style.RGBA(63, 63, 70, 0.18)
	t.Focus = style.RGBA(63, 63, 70, 0.45)
	t.Radius = 8
	return t
}

// Dark is the MyGo theme for the dark Orbit shell.
func Dark() *ui.Theme {
	t := ui.DarkTheme()
	p := DarkPalette()
	t.Dark = true
	t.Background = p.Chrome
	t.Surface = p.Panel
	t.SurfaceHover = p.Select
	t.SurfacePressed = style.Hex("#3F3F46")
	t.Border = p.PanelEdge
	t.Text = p.Text
	t.TextMuted = p.Muted
	t.Accent = style.Hex("#E4E4E7")
	t.AccentHover = style.Hex("#F4F4F5")
	t.AccentPressed = style.Hex("#D4D4D8")
	t.AccentText = style.Hex("#18181B")
	t.InactiveAccent = p.Muted
	t.Selection = style.RGBA(228, 228, 231, 0.18)
	t.Focus = style.RGBA(228, 228, 231, 0.4)
	t.Radius = 8
	return t
}

// Of returns the Orbit palette for the theme currently shown.
func Of(t *ui.Theme) Palette {
	if t != nil && t.Dark {
		return DarkPalette()
	}
	return LightPalette()
}
