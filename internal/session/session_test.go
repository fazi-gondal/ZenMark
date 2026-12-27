package session

import (
	"os"
	"path/filepath"
	"testing"

	"zenmark/internal/document"
)

func TestOpenAndSwitchTabs(t *testing.T) {
	s := &Session{statePath: filepath.Join(t.TempDir(), "s.json"), active: -1}
	d1 := document.New("# one")
	d2 := document.Open("/tmp/a.md", "# a")
	s.Open(d1)
	s.Open(d2)
	if s.Active().Title() != "a.md" {
		t.Fatalf("active=%q", s.Active().Title())
	}
	s.SetActive(0)
	if s.Active() != d1 {
		t.Fatal("expected first tab")
	}
	if len(s.Tabs()) != 2 {
		t.Fatalf("tabs=%d", len(s.Tabs()))
	}
}

func TestCloseTab(t *testing.T) {
	s := &Session{statePath: filepath.Join(t.TempDir(), "s.json"), active: -1}
	s.Open(document.New("a"))
	s.Open(document.New("b"))
	s.Close(0)
	if len(s.Tabs()) != 1 {
		t.Fatalf("tabs=%d", len(s.Tabs()))
	}
}

func TestRecentAndSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	s := &Session{statePath: path, active: -1}
	doc := document.Open(filepath.Join(dir, "note.md"), "hi")
	s.Open(doc)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	s2 := &Session{statePath: path, active: -1}
	s2.load()
	if len(s2.Recent()) != 1 {
		t.Fatalf("recent=%v", s2.Recent())
	}
}
