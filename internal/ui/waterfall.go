package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
	"github.com/Yukiniro/pinbox/internal/theme"
)

// Workbench chrome used to turn window width into the center panel width.
const (
	WorkbenchPad float32 = 12
	WorkbenchGap float32 = 12
	SidebarWidth float32 = 220
	CanvasPad    float32 = 16
	WaterfallGap float32 = 12
	MinColumns           = 2
	MaxColumns           = 4
	ThreeColFrom float32 = 720
	FourColFrom  float32 = 1080
	cardPad      float32 = 10
	cardCaptionH float32 = 52
	cardNotesH   float32 = 28
	cardBorder   float32 = 1
)

// CenterPanelWidth is the growable middle column after the sidebar and the
// optional right inspector. Column count uses this width, never the raw
// window width.
func CenterPanelWidth(windowWidth float32, inspectorOpen bool, inspectorWidth float32) float32 {
	w := windowWidth - WorkbenchPad*2 - SidebarWidth - WorkbenchGap
	if inspectorOpen {
		if inspectorWidth <= 0 {
			inspectorWidth = DefaultInspectorWidth
		}
		w -= inspectorWidth + WorkbenchGap
	}
	if w < 0 {
		return 0
	}
	return w
}

// InnerCanvasWidth is the waterfall content box inside the canvas padding
// and border.
func InnerCanvasWidth(centerWidth float32) float32 {
	w := centerWidth - CanvasPad*2 - float32(theme.PanelBorder)*2
	if w < 0 {
		return 0
	}
	return w
}

// ColumnCount maps center-panel width onto the v0.1 2 / 3 / 4 bands.
// Narrow stays at 2; wide stays at 4. There is no 1-column or 5-column mode.
func ColumnCount(centerWidth float32) int {
	switch {
	case centerWidth >= FourColFrom:
		return MaxColumns
	case centerWidth >= ThreeColFrom:
		return 3
	default:
		return MinColumns
	}
}

// ColumnWidth splits innerWidth into cols tracks separated by WaterfallGap.
func ColumnWidth(innerWidth float32, cols int) float32 {
	if cols < MinColumns {
		cols = MinColumns
	}
	if cols > MaxColumns {
		cols = MaxColumns
	}
	gaps := WaterfallGap * float32(cols-1)
	w := (innerWidth - gaps) / float32(cols)
	if w < 1 {
		return 1
	}
	return w
}

// AssetAspect is width/height. Missing dimensions fall back by kind so
// portrait and landscape cards still keep a natural box.
func AssetAspect(a library.Asset) float32 {
	if a.Width > 0 && a.Height > 0 {
		return float32(a.Width) / float32(a.Height)
	}
	switch a.Kind {
	case library.KindVideo:
		return 16.0 / 9.0
	case library.KindText, library.KindPrompt:
		return 4.0 / 3.0
	default:
		return 1
	}
}

// EstimateCardHeight is the masonry weight of one card at colWidth.
func EstimateCardHeight(a library.Asset, colWidth float32) float32 {
	aspect := AssetAspect(a)
	if aspect <= 0 {
		aspect = 1
	}
	media := colWidth / aspect
	h := media + cardPad*2 + cardCaptionH + cardBorder*2
	if strings.TrimSpace(a.Notes) != "" || ((a.Kind == library.KindText || a.Kind == library.KindPrompt) && strings.TrimSpace(a.Body) != "") {
		h += cardNotesH
	}
	return h
}

// MasonryItem is one card placed by the shortest-column packer.
type MasonryItem struct {
	Index  int
	Column int
	X, Y   float32
	W, H   float32
}

// LayoutMasonry assigns each asset to the currently shortest column and
// returns non-overlapping boxes that fill innerWidth.
func LayoutMasonry(assets []library.Asset, innerWidth float32, cols int) []MasonryItem {
	if cols < MinColumns {
		cols = MinColumns
	}
	if cols > MaxColumns {
		cols = MaxColumns
	}
	colW := ColumnWidth(innerWidth, cols)
	heights := make([]float32, cols)
	out := make([]MasonryItem, 0, len(assets))
	for i, a := range assets {
		col := 0
		for c := 1; c < cols; c++ {
			if heights[c] < heights[col] {
				col = c
			}
		}
		h := EstimateCardHeight(a, colW)
		out = append(out, MasonryItem{
			Index:  i,
			Column: col,
			X:      float32(col) * (colW + WaterfallGap),
			Y:      heights[col],
			W:      colW,
			H:      h,
		})
		heights[col] += h + WaterfallGap
	}
	return out
}

// DistributeColumns groups assets into cols shortest-column stacks, keeping
// each column's top-to-bottom order.
func DistributeColumns(assets []library.Asset, innerWidth float32, cols int) [][]library.Asset {
	placed := LayoutMasonry(assets, innerWidth, cols)
	if cols < MinColumns {
		cols = MinColumns
	}
	if cols > MaxColumns {
		cols = MaxColumns
	}
	colsOut := make([][]library.Asset, cols)
	for i := range colsOut {
		colsOut[i] = []library.Asset{}
	}
	for _, item := range placed {
		colsOut[item.Column] = append(colsOut[item.Column], assets[item.Index])
	}
	return colsOut
}

// Waterfall renders the current asset subset as a 2/3/4 column masonry.
// centerWidth is the center panel width; the packer never looks at the
// raw window width. Cards keep keyed identity so filter changes can
// fade, and remaining cards glide to their new places.
func Waterfall(sess *Session, centerWidth func() float32) {
	myui.DynamicOn(func() int {
		return ColumnCount(readCenterWidth(centerWidth))
	}, func(cols int) {
		myui.Row().
			Label("waterfall").
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(WaterfallGap),
				s.Align(s.Start),
				s.Overflow(s.ClipX),
			).
			Children(func() {
				for i := 0; i < cols; i++ {
					col := i
					myui.Column().
						Label(fmt.Sprintf("waterfall-col-%d", col)).
						Style(s.Grow(1), s.MinWidth(0), s.Gap(WaterfallGap)).
						Children(func() {
							myui.For(func() []library.Asset {
								return waterfallColumn(sess, centerWidth, cols, col)
							}, assetKey, func(a library.Asset) {
								assetCard(sess, a)
							})
						})
				}
			})
	})
}

func readCenterWidth(centerWidth func() float32) float32 {
	if centerWidth == nil {
		return 0
	}
	return centerWidth()
}

func waterfallColumn(sess *Session, centerWidth func() float32, cols, col int) []library.Asset {
	assets := canvasAssets(sess)
	inner := InnerCanvasWidth(readCenterWidth(centerWidth))
	columns := DistributeColumns(assets, inner, cols)
	if col < 0 || col >= len(columns) {
		return nil
	}
	return columns[col]
}

func assetKey(a library.Asset) string {
	if a.ID != "" {
		return a.ID
	}
	return a.Title
}
