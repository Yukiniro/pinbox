package library

import (
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const dominantColorLimit = 5

// NormalizeHex returns an uppercase #RRGGBB value, or empty if raw is not
// a 6-digit hex color. Sidebar color filters compare these strings.
func NormalizeHex(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return ""
	}
	for i := 0; i < 6; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return ""
		}
	}
	return "#" + strings.ToUpper(s)
}

// ExtractImageColors reads a still image and returns its dominant hex colors.
func ExtractImageColors(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return DominantColorsFromImage(img, dominantColorLimit), nil
}

// ExtractVideoColors samples an early video frame and returns dominant hex colors.
func ExtractVideoColors(path string) ([]string, error) {
	r, err := video.NewReader(path, video.ReaderOptions{MaxWidth: 96, MaxHeight: 96, Software: true})
	if err != nil {
		return nil, err
	}
	defer r.Close()
	at := time.Duration(0)
	if d := r.Duration(); d > 400*time.Millisecond {
		at = 200 * time.Millisecond
	}
	frame, _, err := r.Frame(at)
	if err != nil {
		return nil, err
	}
	return DominantColorsFromImage(yuvAsImage(frame), dominantColorLimit), nil
}

// DominantColorsFromImage picks up to limit frequent colors from img.
func DominantColorsFromImage(img image.Image, limit int) []string {
	if img == nil {
		return nil
	}
	if limit <= 0 {
		limit = dominantColorLimit
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	stepX, stepY := 1, 1
	if w > 64 {
		stepX = w / 64
	}
	if h > 64 {
		stepY = h / 64
	}

	type bucket struct {
		key     uint32
		n       int
		r, g, b int
	}
	counts := map[uint32]*bucket{}
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x8000 {
				continue
			}
			r := int(r16 >> 8)
			g := int(g16 >> 8)
			bl := int(b16 >> 8)
			key := uint32(r>>3)<<10 | uint32(g>>3)<<5 | uint32(bl>>3)
			slot := counts[key]
			if slot == nil {
				slot = &bucket{key: key}
				counts[key] = slot
			}
			slot.n++
			slot.r += r
			slot.g += g
			slot.b += bl
		}
	}
	if len(counts) == 0 {
		return nil
	}
	ranked := make([]*bucket, 0, len(counts))
	for _, slot := range counts {
		ranked = append(ranked, slot)
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].n != ranked[j].n {
			return ranked[i].n > ranked[j].n
		}
		return ranked[i].key < ranked[j].key
	})

	out := make([]string, 0, limit)
	picked := make([][3]int, 0, limit)
	for _, slot := range ranked {
		r := slot.r / slot.n
		g := slot.g / slot.n
		b := slot.b / slot.n
		if tooClose(picked, r, g, b) {
			continue
		}
		picked = append(picked, [3]int{r, g, b})
		out = append(out, fmt.Sprintf("#%02X%02X%02X", r, g, b))
		if len(out) == limit {
			break
		}
	}
	return out
}

func tooClose(picked [][3]int, r, g, b int) bool {
	for _, p := range picked {
		dr, dg, db := p[0]-r, p[1]-g, p[2]-b
		if dr*dr+dg*dg+db*db < 40*40 {
			return true
		}
	}
	return false
}

// SaveDominantColors writes hex colors into assets.dominant_colors, the
// same column sidebar color filters already read.
func (l *Library) SaveDominantColors(id string, colors []string) (Asset, error) {
	a, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	a.DominantColors = normalizeColorList(colors)
	a.UpdatedAt = time.Now().UTC()
	return l.updateAsset(a)
}

func normalizeColorList(colors []string) []string {
	out := make([]string, 0, len(colors))
	seen := map[string]bool{}
	for _, c := range colors {
		hex := NormalizeHex(c)
		if hex == "" || seen[hex] {
			continue
		}
		seen[hex] = true
		out = append(out, hex)
	}
	return out
}

func fillAssetColors(path string, asset *Asset) {
	if asset == nil || path == "" {
		return
	}
	if len(asset.DominantColors) > 0 {
		asset.DominantColors = normalizeColorList(asset.DominantColors)
		return
	}
	var (
		colors []string
		err    error
	)
	switch asset.Kind {
	case KindImage, KindDesign:
		colors, err = ExtractImageColors(path)
	case KindVideo:
		colors, err = ExtractVideoColors(path)
	default:
		return
	}
	if err != nil || len(colors) == 0 {
		return
	}
	asset.DominantColors = colors
}

type yuvImage struct {
	src *ui.YUVImage
}

func yuvAsImage(src *ui.YUVImage) image.Image {
	if src == nil {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	return yuvImage{src: src}
}

func (y yuvImage) ColorModel() color.Model { return color.RGBAModel }
func (y yuvImage) Bounds() image.Rectangle {
	return image.Rect(0, 0, y.src.Width, y.src.Height)
}
func (y yuvImage) At(x, pxY int) color.Color {
	r, g, b := yuvPixel(y.src, x, pxY)
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func yuvPixel(img *ui.YUVImage, x, y int) (uint8, uint8, uint8) {
	if img == nil || x < 0 || y < 0 || x >= img.Width || y >= img.Height {
		return 0, 0, 0
	}
	yy := img.Planes[0][y*img.Strides[0]+x]
	var cb, cr byte
	cx, cy := x/2, y/2
	switch img.Format {
	case ui.I420:
		cb = img.Planes[1][cy*img.Strides[1]+cx]
		cr = img.Planes[2][cy*img.Strides[2]+cx]
	default:
		i := cy*img.Strides[1] + cx*2
		cb = img.Planes[1][i]
		cr = img.Planes[1][i+1]
	}
	return yuvToRGB(yy, cb, cr, img.FullRange, img.Matrix)
}

func yuvToRGB(y, cb, cr byte, full bool, matrix ui.YUVMatrix) (uint8, uint8, uint8) {
	Y := float64(y)
	U := float64(cb) - 128
	V := float64(cr) - 128
	if !full {
		Y = (Y - 16) * 255 / 219
		U = U * 255 / 224
		V = V * 255 / 224
	}
	var r, g, b float64
	switch matrix {
	case ui.BT709:
		r = Y + 1.5748*V
		g = Y - 0.1873*U - 0.4681*V
		b = Y + 1.8556*U
	case ui.BT2020:
		r = Y + 1.4746*V
		g = Y - 0.1646*U - 0.5714*V
		b = Y + 1.8814*U
	default:
		r = Y + 1.402*V
		g = Y - 0.344136*U - 0.714136*V
		b = Y + 1.772*U
	}
	return clampByte(r), clampByte(g), clampByte(b)
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}
