// Package session manages open tabs, recent files, and session restore.
package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"zenmark/internal/document"
)

const maxRecent = 20

// Tab is one open document in the session.
type Tab struct {
	Doc *document.Document
}

// Session holds all open tabs and recent-file history.
type Session struct {
	mu        sync.RWMutex
	tabs      []*Tab
	active    int
	recent    []RecentEntry
	statePath string
}

// RecentEntry is a previously opened path.
type RecentEntry struct {
	Path     string    `json:"path"`
	Title    string    `json:"title"`
	OpenedAt time.Time `json:"openedAt"`
}

type persisted struct {
	Recent []RecentEntry `json:"recent"`
	Open   []string      `json:"open"`
	Active int           `json:"active"`
}

// New creates a session, loading recent history from disk when available.
func New() *Session {
	s := &Session{
		active:    -1,
		statePath: defaultStatePath(),
	}
	s.load()
	return s
}

func defaultStatePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "zenmark")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "session.json")
}

func (s *Session) Tabs() []*Tab {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tab, len(s.tabs))
	copy(out, s.tabs)
	return out
}

func (s *Session) ActiveIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.active
}

func (s *Session) Active() *document.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.active < 0 || s.active >= len(s.tabs) {
		return nil
	}
	return s.tabs[s.active].Doc
}

func (s *Session) Open(doc *document.Document) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if path := doc.Path(); path != "" {
		for i, t := range s.tabs {
			if t.Doc.Path() == path {
				s.active = i
				s.touchRecentLocked(path, doc.Title())
				return i
			}
		}
	}
	s.tabs = append(s.tabs, &Tab{Doc: doc})
	s.active = len(s.tabs) - 1
	if path := doc.Path(); path != "" {
		s.touchRecentLocked(path, doc.Title())
	}
	return s.active
}

func (s *Session) SetActive(i int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i >= 0 && i < len(s.tabs) {
		s.active = i
	}
}

func (s *Session) Close(i int) *document.Document {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i < 0 || i >= len(s.tabs) {
		if s.active >= 0 && s.active < len(s.tabs) {
			return s.tabs[s.active].Doc
		}
		return nil
	}
	s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	if len(s.tabs) == 0 {
		s.active = -1
		return nil
	}
	if s.active >= len(s.tabs) {
		s.active = len(s.tabs) - 1
	} else if s.active > i {
		s.active--
	}
	return s.tabs[s.active].Doc
}

func (s *Session) CloseActive() *document.Document {
	s.mu.RLock()
	i := s.active
	s.mu.RUnlock()
	return s.Close(i)
}

func (s *Session) Recent() []RecentEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]RecentEntry, len(s.recent))
	copy(out, s.recent)
	return out
}

func (s *Session) touchRecentLocked(path, title string) {
	filtered := make([]RecentEntry, 0, len(s.recent))
	for _, e := range s.recent {
		if e.Path != path {
			filtered = append(filtered, e)
		}
	}
	s.recent = append([]RecentEntry{{
		Path:     path,
		Title:    title,
		OpenedAt: time.Now(),
	}}, filtered...)
	if len(s.recent) > maxRecent {
		s.recent = s.recent[:maxRecent]
	}
}

func (s *Session) Save() error {
	s.mu.RLock()
	p := persisted{Recent: append([]RecentEntry(nil), s.recent...), Active: s.active}
	for _, t := range s.tabs {
		if path := t.Doc.Path(); path != "" {
			p.Open = append(p.Open, path)
		}
	}
	path := s.statePath
	s.mu.RUnlock()
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *Session) load() {
	data, err := os.ReadFile(s.statePath)
	if err != nil {
		return
	}
	var p persisted
	if json.Unmarshal(data, &p) != nil {
		return
	}
	s.recent = p.Recent
}

func (s *Session) RestorePaths() []string {
	data, err := os.ReadFile(s.statePath)
	if err != nil {
		return nil
	}
	var p persisted
	if json.Unmarshal(data, &p) != nil {
		return nil
	}
	return p.Open
}
