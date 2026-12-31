package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"zenmark/internal/app"
)

func TestAppViewMounts(t *testing.T) {
	a := app.New()

	tt := ui.NewTester(a.View, 1280, 760)
	defer tt.Close()

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads at %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects at %v", se)
	}

	// Starts on Home screen with no demo content open.
	if _, ok := tt.Find("Code editor"); ok {
		t.Fatalf("expected app to start on Home screen, not open editor")
	}

	// Creating a new tab opens a blank document with status bar word count.
	a.NewDocument()
	tt.Advance(16)
	if a.Doc == nil || a.Doc.Text() != "" {
		t.Fatalf("expected new document to be blank")
	}
	texts := tt.Texts()
	if slices.Contains(texts, "Welcome to ZenMark") {
		t.Fatalf("did not expect demo welcome content in new tab")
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
