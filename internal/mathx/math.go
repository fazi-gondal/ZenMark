// Package mathx typesets TeX math with untie (pure Go).
package mathx

import (
	"fmt"
	"sync"

	"github.com/caelyreth/untie"
)

// Engine is optional; without a loaded MATH font, only validation runs.
type Engine struct {
	mu     sync.Mutex
	fonts  *untie.FontSet
	engine *untie.Engine
}

var global = &Engine{}

// ConfigureFonts loads a MATH OpenType face for layout.
func ConfigureFonts(otf []byte) error {
	if len(otf) == 0 {
		return fmt.Errorf("empty font bytes")
	}
	fonts, err := untie.LoadMathFont(otf, untie.WithFontID("zenmark-math"))
	if err != nil {
		return err
	}
	eng, err := untie.NewEngine(fonts, untie.Limits{})
	if err != nil {
		return err
	}
	global.mu.Lock()
	global.fonts = fonts
	global.engine = eng
	global.mu.Unlock()
	return nil
}

// Ready reports whether a layout engine is available.
func Ready() bool {
	global.mu.Lock()
	defer global.mu.Unlock()
	return global.engine != nil
}

// Validate parses TeX and returns a human-readable status.
func Validate(tex string, display bool) string {
	mode := untie.Inline
	if display {
		mode = untie.Display
	}
	expr := untie.ParseTeX(tex, mode, untie.ParseOptions{})
	if expr == nil {
		return "invalid math"
	}
	global.mu.Lock()
	eng := global.engine
	global.mu.Unlock()
	if eng == nil {
		return fmt.Sprintf("TeX ✓ (%d nodes) — add a MATH font for layout", countHint(tex))
	}
	_, err := eng.Layout(expr, untie.Style{Size: 18})
	if err != nil {
		return "layout: " + err.Error()
	}
	return "TeX layout ✓"
}

func countHint(s string) int {
	n := 0
	for range s {
		n++
	}
	if n > 48 {
		return 48
	}
	return n
}

// FormatDisplay returns a preview label for a display-math block.
func FormatDisplay(tex string) string {
	status := Validate(tex, true)
	return "$$ " + trimOneLine(tex, 60) + " $$\n" + status
}

// FormatInline returns a preview label for inline math.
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
