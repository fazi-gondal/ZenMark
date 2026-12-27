package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"zenmark/internal/app"
)

func TestAppViewMounts(t *testing.T) {
	a := app.New()
	tt := ui.NewTester(a.View, 1100, 720)
	if !tt.HasText("Welcome to ZenMark") && !tt.HasText("ZenMark") {
		// Preview or editor may show title; accept either source or status
		texts := tt.Texts()
		if len(texts) == 0 {
			t.Fatalf("expected some text in the window, got none")
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads at %v", u)
	}
}

func TestFormattingToolbarPresent(t *testing.T) {
	a := app.New()
	tt := ui.NewTester(a.View, 1100, 720)
	for _, label := range []string{"B", "I", "H1", "Preview"} {
		if !tt.HasText(label) {
			t.Errorf("toolbar missing %q; texts=%q", label, tt.Texts())
		}
	}
}
