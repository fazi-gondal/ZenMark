package document

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestNewUntitled(t *testing.T) {
	d := New("")
	if d.Path() != "" {
		t.Fatalf("expected empty path, got %q", d.Path())
	}
	if d.Title() != "Untitled" {
		t.Fatalf("title: %q", d.Title())
	}
	if d.Modified() {
		t.Fatal("new document should not be modified")
	}
	if d.ID() == 0 {
		t.Fatal("id should be non-zero")
	}
	if d.Text() != "" {
		t.Fatalf("expected empty text for new document, got %q", d.Text())
	}
}

func TestOpenAndDirty(t *testing.T) {
	d := Open("/tmp/notes/hello.md", "# Hello\n")
	if d.Title() != "hello.md" {
		t.Fatalf("title: %q", d.Title())
	}
	if d.Modified() {
		t.Fatal("opened document should be clean")
	}
	d.Buffer().Edit(editor.Edit{Start: 0, End: 0, Text: "x"})
	if !d.Modified() {
		t.Fatal("expected modified after edit")
	}
	d.MarkSaved()
	if d.Modified() {
		t.Fatal("expected clean after MarkSaved")
	}
}

func TestSetPath(t *testing.T) {
	d := New("# draft")
	d.SetPath("/home/user/draft.md")
	if d.Path() != "/home/user/draft.md" {
		t.Fatalf("path: %q", d.Path())
	}
	if d.Title() != "draft.md" {
		t.Fatalf("title: %q", d.Title())
	}
}

func TestUniqueIDs(t *testing.T) {
	a := New("a")
	b := New("b")
	if a.ID() == b.ID() {
		t.Fatal("ids must be unique")
	}
}

func TestWindowTitle(t *testing.T) {
	d := Open("/x/note.md", "hi")
	if got := d.WindowTitle(); got != "note.md — ZenMark" {
		t.Fatalf("got %q", got)
	}
}
