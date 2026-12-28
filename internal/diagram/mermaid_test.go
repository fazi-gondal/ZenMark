package diagram

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRenderMermaidTypesAndMyGoSVG(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"flowchart", "flowchart LR\n  A[Start] --> B[End]"},
		{"sequence", "sequenceDiagram\n  Alice->>Bob: Hello\n  Bob-->>Alice: Hi!"},
		{"class", "classDiagram\n  Animal <|-- Duck\n  Duck : +quack()"},
		{"state", "stateDiagram-v2\n  [*] --> Active\n  Active --> [*]"},
		{"er", "erDiagram\n  USER ||--o{ NOTE : writes"},
		{"mindmap", "mindmap\n  root((ZenMark))\n    Editor\n    Preview"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := RenderMermaidWithOptions(tc.src, Options{Dark: false, FontSize: 14})
			if res.Err != "" {
				t.Fatalf("render failed: %s", res.Err)
			}
			if !strings.Contains(res.SVG, "<svg") {
				t.Fatalf("expected SVG markup for %s", tc.name)
			}
			if res.Width <= 0 || res.Height <= 0 {
				t.Fatalf("expected positive size, got %vx%v", res.Width, res.Height)
			}
			if _, err := ui.ParseSVG([]byte(res.SVG)); err != nil {
				t.Fatalf("MyGo ui.ParseSVG failed on pele-go SVG for %s: %v", tc.name, err)
			}
		})
	}
}

func TestRenderMermaidDarkAndCache(t *testing.T) {
	ClearCache()
	src := "flowchart TD\n  A --> B"
	r1 := RenderMermaidWithOptions(src, Options{Dark: true})
	r2 := RenderMermaidWithOptions(src, Options{Dark: true})
	if r1.Err != "" {
		t.Fatalf("unexpected error: %s", r1.Err)
	}
	if r1.SVG != r2.SVG {
		t.Fatal("expected cached result to match byte-for-byte")
	}
	if strings.Contains(r1.SVG, "var(--_") {
		t.Fatal("expected pele-go CSS variables to be resolved to concrete colors")
	}
	if !strings.Contains(r1.SVG, "#2d2e5f") && !strings.Contains(r1.SVG, "#8b7ef0") {
		t.Fatal("expected colorful dark-mode Mermaid palette in SVG")
	}
}

func TestRenderMermaidLightColorful(t *testing.T) {
	ClearCache()
	res := RenderMermaidWithOptions("flowchart LR\n  A[Start] --> B[End]", Options{Dark: false, FontSize: 14})
	if res.Err != "" {
		t.Fatalf("unexpected error: %s", res.Err)
	}
	if strings.Contains(res.SVG, "var(--_") {
		t.Fatal("expected pele-go CSS variables to be resolved to concrete colors")
	}
	if !strings.Contains(res.SVG, "#ececff") || !strings.Contains(res.SVG, "#9370db") {
		t.Fatal("expected colorful light-mode Mermaid palette in SVG")
	}
}
