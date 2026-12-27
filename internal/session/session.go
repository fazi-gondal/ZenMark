// Package session manages open tabs, recent files, pinned window tags, and session restore.
package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"zenmark/internal/document"
)

const maxRecent = 25

// TagColors matches Markpad's window tag palette.
var TagColors = []string{
	"#0969da", "#1a7f37", "#8250df", "#bf3989", "#d1242f", "#bc4c00", "#9a6700", "#656d76",
}

// Tab is one open document in the session.
type Tab struct {
	Doc *document.Document
}

// RecentEntry is a previously opened path.
type RecentEntry struct {
	Path     string    `json:"path"`
	Title    string    `json:"title"`
	OpenedAt time.Time `json:"openedAt"`
}

// PinnedTag is a named colored group of files shown on HomePage and in the app menu.
type PinnedTag struct {
	Name  string   `json:"name"`
	Color string   `json:"color"`
	Files []string `json:"files"`
}

// WindowTag is the active window's tag badge.
type WindowTag struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type persisted struct {
	Recent     []RecentEntry `json:"recent"`
	Open       []string      `json:"open"`
	Active     int           `json:"active"`
	PinnedTags []PinnedTag   `json:"pinnedTags"`
	LastFolder string        `json:"lastFolder,omitempty"`
}

// Session holds all open tabs, recent-file history, pinned tags, and active folder.
type Session struct {
	mu         sync.RWMutex
	tabs       []*Tab
	active     int
	recent     []RecentEntry
	pinnedTags []PinnedTag
	windowTag  *WindowTag
	lastFolder string
	statePath  string
}

// New creates a session, loading persisted history from disk when available.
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

// Tabs returns a snapshot slice of open tabs.
func (s *Session) Tabs() []*Tab {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tab, len(s.tabs))
	copy(out, s.tabs)
	return out
}

// ActiveIndex returns the index of the active tab, or -1 if none.
func (s *Session) ActiveIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.active
}

// Active returns the active document, or nil if no tabs are open.
func (s *Session) Active() *document.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.active < 0 || s.active >= len(s.tabs) {
		return nil
	}
	return s.tabs[s.active].Doc
}

// Open activates an existing tab with the same path or appends a new tab.
func (s *Session) Open(doc *document.Document) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if path := doc.Path(); path != "" {
		clean := filepath.Clean(path)
		for i, t := range s.tabs {
			if t.Doc.Path() != "" && filepath.Clean(t.Doc.Path()) == clean {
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

// SetActive selects tab i if valid.
func (s *Session) SetActive(i int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i >= 0 && i < len(s.tabs) {
		s.active = i
	}
}

// MoveTab reorders a tab from index from to index to.
func (s *Session) MoveTab(from, to int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if from < 0 || from >= len(s.tabs) || to < 0 || to >= len(s.tabs) || from == to {
		return
	}
	tab := s.tabs[from]
	s.tabs = append(s.tabs[:from], s.tabs[from+1:]...)
	newTabs := make([]*Tab, 0, len(s.tabs)+1)
	newTabs = append(newTabs, s.tabs[:to]...)
	newTabs = append(newTabs, tab)
	newTabs = append(newTabs, s.tabs[to:]...)
	s.tabs = newTabs
	switch {
	case s.active == from:
		s.active = to
	case from < s.active && to >= s.active:
		s.active--
	case from > s.active && to <= s.active:
		s.active++
	}
}

// Close closes tab i and returns the newly active document (or nil if none remain).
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

// CloseActive closes the currently active tab.
func (s *Session) CloseActive() *document.Document {
	s.mu.RLock()
	i := s.active
	s.mu.RUnlock()
	return s.Close(i)
}

// Recent returns a copy of recent file entries.
func (s *Session) Recent() []RecentEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]RecentEntry, len(s.recent))
	copy(out, s.recent)
	return out
}

// RemoveRecent deletes a path from recent history.
func (s *Session) RemoveRecent(path string) {
	s.mu.Lock()
	out := make([]RecentEntry, 0, len(s.recent))
	for _, e := range s.recent {
		if e.Path != path {
			out = append(out, e)
		}
	}
	s.recent = out
	s.mu.Unlock()
	_ = s.Save()
}

// DuplicateSuffixes returns disambiguating parent-dir labels for paths sharing a basename.
func DuplicateSuffixes(paths []string) map[string]string {
	counts := map[string]int{}
	for _, p := range paths {
		counts[filepath.Base(p)]++
	}
	out := map[string]string{}
	for _, p := range paths {
		base := filepath.Base(p)
		if counts[base] > 1 {
			parent := filepath.Base(filepath.Dir(p))
			if parent != "." && parent != string(filepath.Separator) {
				out[p] = parent
			}
		}
	}
	return out
}

// WindowTag returns the current window tag (or nil).
func (s *Session) WindowTag() *WindowTag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.windowTag == nil {
		return nil
	}
	cp := *s.windowTag
	return &cp
}

// SetWindowTag sets or clears the active window tag.
func (s *Session) SetWindowTag(name, color string) {
	s.mu.Lock()
	name = strings.TrimSpace(name)
	if name == "" {
		s.windowTag = nil
	} else {
		if color == "" {
			color = TagColors[0]
		}
		s.windowTag = &WindowTag{Name: name, Color: color}
	}
	s.mu.Unlock()
}

// PinnedTags returns a copy of saved pinned tag groups.
func (s *Session) PinnedTags() []PinnedTag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]PinnedTag, len(s.pinnedTags))
	for i, pt := range s.pinnedTags {
		out[i] = PinnedTag{
			Name:  pt.Name,
			Color: pt.Color,
			Files: append([]string(nil), pt.Files...),
		}
	}
	return out
}

// PinCurrentTag saves or updates the current window tag with the currently open file paths.
func (s *Session) PinCurrentTag() {
	s.mu.Lock()
	if s.windowTag == nil {
		s.mu.Unlock()
		return
	}
	files := []string{}
	for _, t := range s.tabs {
		if p := t.Doc.Path(); p != "" {
			files = append(files, p)
		}
	}
	name, color := s.windowTag.Name, s.windowTag.Color
	updated := false
	for i := range s.pinnedTags {
		if strings.EqualFold(s.pinnedTags[i].Name, name) {
			s.pinnedTags[i] = PinnedTag{Name: name, Color: color, Files: files}
			updated = true
			break
		}
	}
	if !updated {
		s.pinnedTags = append(s.pinnedTags, PinnedTag{Name: name, Color: color, Files: files})
	}
	s.mu.Unlock()
	_ = s.Save()
}

// UnpinTag removes a pinned tag by name.
func (s *Session) UnpinTag(name string) {
	s.mu.Lock()
	out := make([]PinnedTag, 0, len(s.pinnedTags))
	for _, pt := range s.pinnedTags {
		if !strings.EqualFold(pt.Name, name) {
			out = append(out, pt)
		}
	}
	s.pinnedTags = out
	s.mu.Unlock()
	_ = s.Save()
}

// LastFolder returns the last opened workspace folder.
func (s *Session) LastFolder() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastFolder
}

// SetLastFolder records the active workspace folder.
func (s *Session) SetLastFolder(folder string) {
	s.mu.Lock()
	s.lastFolder = folder
	s.mu.Unlock()
	_ = s.Save()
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

// Save writes session state atomically to disk.
func (s *Session) Save() error {
	s.mu.RLock()
	p := persisted{
		Recent:     append([]RecentEntry(nil), s.recent...),
		Active:     s.active,
		PinnedTags: s.pinnedTags,
		LastFolder: s.lastFolder,
	}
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
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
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
	s.pinnedTags = p.PinnedTags
	s.lastFolder = p.LastFolder
}

// RestorePaths returns open file paths persisted from the last session.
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
