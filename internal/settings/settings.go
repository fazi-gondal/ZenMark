// Package settings holds appearance and editor preferences.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// ThemeMode is the app color scheme preference.
type ThemeMode int

const (
	ThemeSystem ThemeMode = iota
	ThemeLight
	ThemeDark
)

// Settings is the live preference bag shared by windows.
type Settings struct {
	mu sync.RWMutex

	ThemeMode   ThemeMode `json:"themeMode"`
	SplitRatio  float32   `json:"splitRatio"`
	ShowPreview bool      `json:"showPreview"`
	ShowToolbar bool      `json:"showToolbar"`
	ShowTOC     bool      `json:"showTOC"`
	ZenMode     bool      `json:"zenMode"`
	FontSize    float32   `json:"fontSize"`
	LineHeight  float32   `json:"lineHeight"`
	SoftWrap    bool      `json:"softWrap"`
	SyncScroll  bool      `json:"syncScroll"`

	path string
}

// Default returns Phase-2 defaults.
func Default() *Settings {
	s := &Settings{
		ThemeMode:   ThemeSystem,
		SplitRatio:  0.5,
		ShowPreview: true,
		ShowToolbar: true,
		ShowTOC:     true,
		ZenMode:     false,
		FontSize:    14,
		LineHeight:  1.55,
		SoftWrap:    true,
		SyncScroll:  true,
		path:        settingsPath(),
	}
	s.Load()
	return s
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "zenmark")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "settings.json")
}

func (s *Settings) Load() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, s)
}

func (s *Settings) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Settings) SetThemeMode(m ThemeMode) {
	s.mu.Lock()
	s.ThemeMode = m
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) Theme() ThemeMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ThemeMode
}

func (s *Settings) SetSplitRatio(r float32) {
	if r < 0.2 {
		r = 0.2
	}
	if r > 0.8 {
		r = 0.8
	}
	s.mu.Lock()
	s.SplitRatio = r
	s.mu.Unlock()
}

func (s *Settings) TogglePreview() {
	s.mu.Lock()
	s.ShowPreview = !s.ShowPreview
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleTOC() {
	s.mu.Lock()
	s.ShowTOC = !s.ShowTOC
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleZen() {
	s.mu.Lock()
	s.ZenMode = !s.ZenMode
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetFontSize(n float32) {
	if n < 10 {
		n = 10
	}
	if n > 28 {
		n = 28
	}
	s.mu.Lock()
	s.FontSize = n
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetLineHeight(n float32) {
	if n < 1.1 {
		n = 1.1
	}
	if n > 2.2 {
		n = 2.2
	}
	s.mu.Lock()
	s.LineHeight = n
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) PreviewVisible() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ZenMode {
		return false
	}
	return s.ShowPreview
}

func (s *Settings) ToolbarVisible() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ZenMode {
		return false
	}
	return s.ShowToolbar
}

func (s *Settings) TOCVisible() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ZenMode {
		return false
	}
	return s.ShowTOC
}

func (s *Settings) IsZen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ZenMode
}

func (s *Settings) EditorFontSize() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.FontSize
}

func (s *Settings) EditorLineHeight() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.LineHeight
}

func (s *Settings) EditorSoftWrap() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SoftWrap
}

func (s *Settings) SyncScrollEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SyncScroll
}
