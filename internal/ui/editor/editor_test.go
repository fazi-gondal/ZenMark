package editor

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"zenmark/internal/document"
	"zenmark/internal/settings"
)

func TestToggleOrderedListSequentialAndToggleOff(t *testing.T) {
	doc := document.New("First\nSecond\nThird")
	pane := NewPane(doc, settings.Default())

	// Select all 3 lines
	pane.State.Select(0, len(doc.Text()))
	pane.ToggleOrderedList()
	want := "1. First\n2. Second\n3. Third"
	if got := doc.Text(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	// Toggle off cleanly
	pane.State.Select(0, len(doc.Text()))
	pane.ToggleOrderedList()
	if got := doc.Text(); got != "First\nSecond\nThird" {
		t.Fatalf("after toggle off got %q", got)
	}
}

func TestToggleOrderedListContinuesPreviousNumber(t *testing.T) {
	doc := document.New("1. First\n2. Second\nThird")
	pane := NewPane(doc, settings.Default())
	pane.State.GoTo(editor.Pos{Line: 2, Col: 0})
	pane.ToggleOrderedList()
	want := "1. First\n2. Second\n3. Third"
	if got := doc.Text(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
