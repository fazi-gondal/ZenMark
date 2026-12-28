// Package diagram renders Mermaid sources to crisp SVG using pele-go (pure Go).
package diagram

import (
	"container/list"
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	pele "github.com/Broderick-Westrope/pele-go"
	_ "github.com/Broderick-Westrope/pele-go/all"
)

const maxCacheEntries = 64

// Options controls Mermaid diagram rendering.
type Options struct {
	Dark       bool
	FontFamily string
	FontSize   float64
	MaxWidth   float64
	// MathFunc optionally typesets $$...$$ labels inside diagrams.
	MathFunc func(tex string, fontSize float64) *pele.MathMarkup
}

// Result is a rendered Mermaid diagram.
type Result struct {
	SVG    string
	Width  float64
	Height float64
	Err    string
}

type cacheKey struct {
	source string
	dark   bool
	size   int
}

type cacheEntry struct {
	key cacheKey
	res Result
}

var (
	cacheMu  sync.Mutex
	cacheMap = map[cacheKey]*list.Element{}
	cacheLRU = list.New()
	idSeq    atomic.Uint64
)

// RenderMermaid converts Mermaid source to SVG using pele-go with default options.
func RenderMermaid(source string) Result {
	return RenderMermaidWithOptions(source, Options{})
}

// RenderMermaidWithOptions renders Mermaid source with theme, sizing, and math options.
func RenderMermaidWithOptions(source string, opts Options) Result {
	sizeKey := int(opts.FontSize)
	if sizeKey <= 0 {
		sizeKey = 14
	}
	key := cacheKey{source: source, dark: opts.Dark, size: sizeKey}

	cacheMu.Lock()
	if el, ok := cacheMap[key]; ok {
		cacheLRU.MoveToFront(el)
		res := el.Value.(cacheEntry).res
		cacheMu.Unlock()
		return res
	}
	cacheMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	prefix := fmt.Sprintf("zm-%d", idSeq.Add(1))
	fontSize := float64(sizeKey)
	fontFam := opts.FontFamily
	if fontFam == "" {
		fontFam = "system-ui, -apple-system, 'Segoe UI', sans-serif"
	}

	peleOpts := pele.Options{
		IDPrefix:   pele.Ptr(prefix),
		FontFamily: pele.Ptr(fontFam),
		FontSize:   pele.Ptr(fontSize),
		Responsive: pele.Ptr(true),
	}
	if opts.MaxWidth > 0 {
		peleOpts.MaxWidth = pele.Ptr(opts.MaxWidth)
	}
	if opts.MathFunc != nil {
		peleOpts.Math = opts.MathFunc
	}
	if opts.Dark {
		if cfg, err := pele.ParseConfig(`{"theme":"dark"}`); err == nil {
			peleOpts.Config = cfg
		}
	}

	res, err := pele.Render(ctx, source, peleOpts)
	out := Result{}
	if err != nil {
		out.Err = err.Error()
	} else {
		out.SVG = colorizePeleSVG(res.SVG, opts.Dark)
		out.Width = res.Width
		out.Height = res.Height
	}

	cacheMu.Lock()
	if _, exists := cacheMap[key]; !exists {
		el := cacheLRU.PushFront(cacheEntry{key: key, res: out})
		cacheMap[key] = el
		for cacheLRU.Len() > maxCacheEntries {
			back := cacheLRU.Back()
			if back == nil {
				break
			}
			entry := back.Value.(cacheEntry)
			delete(cacheMap, entry.key)
			cacheLRU.Remove(back)
		}
	}
	cacheMu.Unlock()

	return out
}

// colorizePeleSVG resolves pele-go's CSS custom properties (var(--_*)) into
// concrete vibrant hex colors and rounded rx attributes so MyGo's native
// ui.ParseSVG renders colorful Mermaid diagrams instead of black and white.
func colorizePeleSVG(svg string, dark bool) string {
	var repl []string
	if dark {
		repl = []string{
			`var(--_bg)`, `none`,
			`var(--_fg)`, `#e6edf3`,
			`var(--_m)`, `#9aa4b2`,
			`var(--_l)`, `#79c0ff`,
			`var(--_s)`, `#2d2e5f`,
			`var(--_a)`, `#1e3a5f`,
			`var(--_b)`, `#8b7ef0`,
			`var(--_c)`, `#58a6ff`,
			`var(--_r)`, `6px`,
			`style="rx:6px"`, `rx="6"`,
		}
	} else {
		repl = []string{
			`var(--_bg)`, `none`,
			`var(--_fg)`, `#1f2328`,
			`var(--_m)`, `#656d76`,
			`var(--_l)`, `#4f6d9a`,
			`var(--_s)`, `#ececff`,
			`var(--_a)`, `#e3f2fd`,
			`var(--_b)`, `#9370db`,
			`var(--_c)`, `#0969da`,
			`var(--_r)`, `6px`,
			`style="rx:6px"`, `rx="6"`,
		}
	}
	return strings.NewReplacer(repl...).Replace(svg)
}

// ClearCache empties the Mermaid render cache.
func ClearCache() {
	cacheMu.Lock()
	cacheMap = map[cacheKey]*list.Element{}
	cacheLRU.Init()
	cacheMu.Unlock()
}

// Summary is a short status line for the UI.
func (r Result) Summary() string {
	if r.Err != "" {
		return fmt.Sprintf("Mermaid error: %s", r.Err)
	}
	return fmt.Sprintf("Mermaid · %.0f×%.0f", r.Width, r.Height)
}
