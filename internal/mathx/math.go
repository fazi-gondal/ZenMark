// Package mathx typesets TeX and Typst math to vector SVG using untie (pure Go)
// with the embedded cross-platform STIX Two Math OpenType font.
package mathx

import (
	"container/list"
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"sync"
	"time"

	pele "github.com/Broderick-Westrope/pele-go"
	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/encode/raster"
	"github.com/caelyreth/untie/encode/svg"

	"zenmark/assets/fonts"
)

const maxCacheEntries = 128

// RenderOutput holds the vector SVG output and baseline metrics of a formula.
type RenderOutput struct {
	SVG    []byte
	Width  float32
	Height float32
	Depth  float32 // distance below baseline
	Err    string
}

type cacheKey struct {
	src     string
	display bool
	size    int
	dark    bool
	dialect untie.Dialect
}

type cacheEntry struct {
	key cacheKey
	out RenderOutput
}

type state struct {
	mu       sync.Mutex
	renderer *untie.Renderer
	fontName string
	cacheMap map[cacheKey]*list.Element
	cacheLRU *list.List
}

var global = &state{
	cacheMap: map[cacheKey]*list.Element{},
	cacheLRU: list.New(),
}

func init() {
	// Load the embedded STIX Two Math font automatically for cross-platform rendering.
	_ = ConfigureFonts(fonts.STIXTwoMath, "stix-two-math")
}

// ConfigureFonts loads an OpenType MATH font bytes into the global untie renderer.
func ConfigureFonts(otf []byte, id string) error {
	if len(otf) == 0 {
		return fmt.Errorf("empty font bytes")
	}
	if id == "" {
		id = "zenmark-math"
	}
	fontSet, err := untie.LoadMathFont(otf, untie.WithFontID(id))
	if err != nil {
		return fmt.Errorf("load math font %q: %w", id, err)
	}
	renderer, err := untie.NewRenderer(fontSet, untie.RendererOptions{
		DefaultDialect: untie.TeX,
		CacheEntries:   256,
		Recovery:       untie.RecoveryVisible,
	})
	if err != nil {
		return fmt.Errorf("create untie renderer: %w", err)
	}

	global.mu.Lock()
	global.renderer = renderer
	global.fontName = id
	global.cacheMap = map[cacheKey]*list.Element{}
	global.cacheLRU.Init()
	global.mu.Unlock()
	return nil
}

// ConfigureFontFile loads a user-supplied .otf/.ttf/.ttc MATH font from disk.
func ConfigureFontFile(path string) error {
	if path == "" {
		return ConfigureFonts(fonts.STIXTwoMath, "stix-two-math")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return ConfigureFonts(data, path)
}

// Ready reports whether the untie layout & SVG renderer is initialized.
func Ready() bool {
	global.mu.Lock()
	defer global.mu.Unlock()
	return global.renderer != nil
}

// FontName returns the active MATH font identifier.
func FontName() string {
	global.mu.Lock()
	defer global.mu.Unlock()
	return global.fontName
}

// RenderSVG typesets src as TeX or Typst and returns standalone SVG bytes plus metrics.
func RenderSVG(src string, display bool, size float32, dark bool) RenderOutput {
	return RenderSVGWithDialect(src, display, size, dark, untie.TeX)
}

// RenderSVGWithDialect typesets src in the requested dialect (untie.TeX or untie.Typst).
func RenderSVGWithDialect(src string, display bool, size float32, dark bool, dialect untie.Dialect) RenderOutput {
	if size <= 0 {
		size = 16
	}
	if dialect == 0 {
		dialect = untie.TeX
	}
	key := cacheKey{
		src:     src,
		display: display,
		size:    int(size * 2),
		dark:    dark,
		dialect: dialect,
	}

	global.mu.Lock()
	if el, ok := global.cacheMap[key]; ok {
		global.cacheLRU.MoveToFront(el)
		res := el.Value.(cacheEntry).out
		global.mu.Unlock()
		return res
	}
	renderer := global.renderer
	global.mu.Unlock()

	if renderer == nil {
		return RenderOutput{Err: "math font not loaded"}
	}

	mode := untie.Inline
	if display {
		mode = untie.Display
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := renderer.Render(ctx, src, untie.RenderRequest{
		Dialect: dialect,
		Mode:    mode,
		Style:   untie.Style{Size: size},
	})
	if err != nil {
		return RenderOutput{Err: err.Error()}
	}
	if res == nil || res.Box == nil {
		return RenderOutput{Err: "empty math box"}
	}

	palette := svg.Palette{
		Ink:         color.NRGBA{R: 0x1f, G: 0x23, B: 0x28, A: 0xff},
		Error:       color.NRGBA{R: 0xd1, G: 0x24, B: 0x2f, A: 0xff},
		Placeholder: color.NRGBA{R: 0x65, G: 0x6d, B: 0x76, A: 0xff},
	}
	if dark {
		palette = svg.Palette{
			Ink:         color.NRGBA{R: 0xe6, G: 0xed, B: 0xf3, A: 0xff},
			Error:       color.NRGBA{R: 0xf8, G: 0x51, B: 0x49, A: 0xff},
			Placeholder: color.NRGBA{R: 0x84, G: 0x8d, B: 0x97, A: 0xff},
		}
	}

	pad := float32(2)
	svgBytes, err := svg.Marshal(res.Box, &svg.Options{
		Padding:   pad,
		Precision: 3,
		Palette:   palette,
	})
	if err != nil {
		return RenderOutput{Err: err.Error()}
	}

	bounds := res.Box.Bounds()
	w := bounds.Width + 2*pad
	h := bounds.Height + 2*pad
	depth := res.Box.Descent + pad
	if depth < 0 {
		depth = 0
	}

	out := RenderOutput{
		SVG:    svgBytes,
		Width:  w,
		Height: h,
		Depth:  depth,
	}

	global.mu.Lock()
	if _, exists := global.cacheMap[key]; !exists {
		el := global.cacheLRU.PushFront(cacheEntry{key: key, out: out})
		global.cacheMap[key] = el
		for global.cacheLRU.Len() > maxCacheEntries {
			back := global.cacheLRU.Back()
			if back == nil {
				break
			}
			entry := back.Value.(cacheEntry)
			delete(global.cacheMap, entry.key)
			global.cacheLRU.Remove(back)
		}
	}
	global.mu.Unlock()

	return out
}

// RenderBitmap rasterizes a formula to an *image.RGBA fallback at scale pixels/DIP.
func RenderBitmap(src string, display bool, size float32, scale float32, dark bool) (*image.RGBA, float32, error) {
	global.mu.Lock()
	renderer := global.renderer
	global.mu.Unlock()
	if renderer == nil {
		return nil, 0, fmt.Errorf("math font not loaded")
	}
	if size <= 0 {
		size = 16
	}
	if scale <= 0 {
		scale = 2
	}
	mode := untie.Inline
	if display {
		mode = untie.Display
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := renderer.Render(ctx, src, untie.RenderRequest{
		Dialect: untie.TeX,
		Mode:    mode,
		Style:   untie.Style{Size: size},
	})
	if err != nil {
		return nil, 0, err
	}
	ink := color.NRGBA{R: 0x1f, G: 0x23, B: 0x28, A: 0xff}
	errCol := color.NRGBA{R: 0xd1, G: 0x24, B: 0x2f, A: 0xff}
	if dark {
		ink = color.NRGBA{R: 0xe6, G: 0xed, B: 0xf3, A: 0xff}
		errCol = color.NRGBA{R: 0xf8, G: 0x51, B: 0x49, A: 0xff}
	}
	img, err := raster.Encode(res.Box, &raster.Options{
		Scale:   scale,
		Padding: 2,
		Palette: raster.Palette{
			Ink:         ink,
			Error:       errCol,
			Placeholder: color.NRGBA{R: 0x84, G: 0x8d, B: 0x97, A: 0xff},
		},
	})
	if err != nil {
		return nil, 0, err
	}
	return img, res.Box.Descent, nil
}

// PeleMathHook returns a callback compatible with pele-go Options.Math.
func PeleMathHook(dark bool) func(tex string, fontSize float64) *pele.MathMarkup {
	return func(tex string, fontSize float64) *pele.MathMarkup {
		out := RenderSVG(tex, false, float32(fontSize), dark)
		if out.Err != "" || len(out.SVG) == 0 || out.Width <= 0 || out.Height <= 0 {
			return nil
		}
		return &pele.MathMarkup{
			Markup: string(out.SVG),
			Width:  float64(out.Width),
			Height: float64(out.Height),
		}
	}
}

// Validate parses TeX and returns a human-readable status.
func Validate(tex string, display bool) string {
	out := RenderSVG(tex, display, 16, false)
	if out.Err != "" {
		return "math error: " + out.Err
	}
	return fmt.Sprintf("TeX %.0f×%.0f", out.Width, out.Height)
}

// FormatDisplay returns a fallback label for a display-math block.
func FormatDisplay(tex string) string {
	return "$$ " + trimOneLine(tex, 60) + " $$\n" + Validate(tex, true)
}

// FormatInline returns a fallback label for inline math.
func FormatInline(tex string) string {
	return "$" + trimOneLine(tex, 40) + "$ · " + Validate(tex, false)
}

func trimOneLine(s string, max int) string {
	out := make([]rune, 0, max)
	for _, r := range s {
		if r == '\n' || r == '\r' {
			out = append(out, ' ')
			continue
		}
		out = append(out, r)
		if len(out) >= max {
			out = append(out, '…')
			break
		}
	}
	return string(out)
}
