package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"zenmark/internal/app"
	"zenmark/internal/document"
)

func TestAppViewMounts(t *testing.T) {
	a := app.New()
	doc := document.New("")
	a.Session.Open(doc)
	a.Doc = doc
	a.WS = nil
	a.NewDocument()

	tt := ui.NewTester(a.View, 1280, 760)
	defer tt.Close()

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads at %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects at %v", se)
	}
	texts := tt.Texts()
	if !slices.Contains(texts, "Welcome to ZenMark") {
		t.Fatalf("expected welcome heading in preview; texts=%v", texts)
	}
	if !slices.Contains(texts, "Mermaid Diagram") {
		t.Fatalf("expected Mermaid section in preview; texts=%v", texts)
	}
	if !slices.Contains(texts, "Math Example") {
		t.Fatalf("expected Math section in preview; texts=%v", texts)
	}
	hasWordCount := false
	for _, txt := range texts {
		if strings.Contains(txt, "words") && strings.Contains(txt, "min read") {
			hasWordCount = true
			break
		}
	}
	if !hasWordCount {
		t.Fatalf("expected word count in status bar; texts=%v", texts)
	}
}
