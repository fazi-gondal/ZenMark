package diagram

import "testing"

func TestRenderFlowchart(t *testing.T) {
	r := RenderMermaid("flowchart LR\n  A[Hello] --> B[World]")
	if r.Err != "" {
		t.Fatalf("render: %s", r.Err)
	}
	if r.SVG == "" {
		t.Fatal("expected SVG")
	}
	if r.Width <= 0 || r.Height <= 0 {
		t.Fatalf("size %v x %v", r.Width, r.Height)
	}
}
