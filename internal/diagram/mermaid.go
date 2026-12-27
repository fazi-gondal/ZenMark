// Package diagram renders Mermaid sources with pele-go (pure Go, no JS).
package diagram

import (
	"context"
	"fmt"
	"sync"
	"time"

	pele "github.com/Broderick-Westrope/pele-go"
	_ "github.com/Broderick-Westrope/pele-go/all"
)

// Result is a rendered diagram.
type Result struct {
	SVG    string
	Width  float64
	Height float64
	Err    string
}

var (
	cacheMu sync.Mutex
	cache   = map[string]Result{}
)

// RenderMermaid converts Mermaid source to SVG using pele-go.
func RenderMermaid(source string) Result {
	cacheMu.Lock()
	if r, ok := cache[source]; ok {
		cacheMu.Unlock()
		return r
	}
	cacheMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	res, err := pele.Render(ctx, source, pele.Options{})
	out := Result{}
	if err != nil {
		out.Err = err.Error()
	} else {
		out.SVG = res.SVG
		out.Width = res.Width
		out.Height = res.Height
	}
	cacheMu.Lock()
	if len(cache) > 64 {
		cache = map[string]Result{}
	}
	cache[source] = out
	cacheMu.Unlock()
	return out
}

// Summary is a short status line for the UI.
func (r Result) Summary() string {
	if r.Err != "" {
		return fmt.Sprintf("Mermaid error: %s", r.Err)
	}
	return fmt.Sprintf("Mermaid diagram · %.0f×%.0f", r.Width, r.Height)
}
