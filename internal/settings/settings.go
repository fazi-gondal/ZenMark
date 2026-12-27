// Package settings holds appearance, editor, preview, math, toolbar, and shortcut preferences.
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
	ThemeCustom
)

// ViewMode controls which panes are visible in a document workspace.
type ViewMode string

const (
	ViewEdit    ViewMode = "edit"
	ViewSplit   ViewMode = "split"
	ViewPreview ViewMode = "preview"
)

// Settings is the live preference bag shared across windows.
type Settings struct {
	mu sync.RWMutex

	// Appearance
	ThemeMode            ThemeMode `json:"themeMode"`
	CustomThemeName      string    `json:"customThemeName"`
	ShowTabs             bool      `json:"showTabs"`
	TabPlacement         string    `json:"tabPlacement"`    // "top" | "left"
	SplitEditorSide      string    `json:"splitEditorSide"` // "left" | "right"
	FullWidthPreview     bool      `json:"fullWidthPreview"`
	AlternatingTableRows bool      `json:"alternatingTableRows"`
	SoftBreaks           bool      `json:"softBreaks"`

	// Workspace
	SplitRatio  float32 `json:"splitRatio"`
	ShowPreview bool    `json:"showPreview"`
	ShowToolbar bool    `json:"showToolbar"`
	ShowTOC     bool    `json:"showTOC"`
	SidebarTab  string  `json:"sidebarTab"` // "outline" | "files"
	ZenMode     bool    `json:"zenMode"`
	ViewMode    string  `json:"viewMode"` // "edit" | "split" | "preview"

	// Editor
	FontFamily         string  `json:"fontFamily"`
	FontSize           float32 `json:"fontSize"`
	LineHeight         float32 `json:"lineHeight"`
	TabSize            int     `json:"tabSize"`
	SoftWrap           bool    `json:"softWrap"`
	LineNumbers        bool    `json:"lineNumbers"`
	Minimap            bool    `json:"minimap"`
	VimMode            bool    `json:"vimMode"`
	AutoSave           bool    `json:"autoSave"`
	AutoSaveDelayMs    int     `json:"autoSaveDelayMs"`
	HeadingFoldEnabled bool    `json:"headingFoldEnabled"`

	// Preview & Math
	PreviewFontFamily string  `json:"previewFontFamily"`
	PreviewFontSize   float32 `json:"previewFontSize"`
	ZoomPercent       float32 `json:"zoomPercent"`
	SyncScroll        bool    `json:"syncScroll"`
	TocFollowEditor   bool    `json:"tocFollowEditor"`
	MathFontPath      string  `json:"mathFontPath"`
	MathDialect       string  `json:"mathDialect"` // "tex" | "typst"

	// Toolbar customization
	EditorToolbarHidden   []string          `json:"editorToolbarHidden"`
	TitlebarToolbarHidden []string          `json:"titlebarToolbarHidden"`
	Shortcuts             map[string]string `json:"shortcuts"`

	// Session
	RestoreSession bool `json:"restoreSession"`
	AutoReload     bool `json:"autoReload"`

	path string
}

// Default returns Markpad-matched defaults.
func Default() *Settings {
	s := &Settings{
		ThemeMode:            ThemeSystem,
		ShowTabs:             true,
		TabPlacement:         "top",
		SplitEditorSide:      "left",
		FullWidthPreview:     false,
		AlternatingTableRows: true,
		SoftBreaks:           false,
		SplitRatio:           0.5,
		ShowPreview:          true,
		ShowToolbar:          true,
		ShowTOC:              false,
		SidebarTab:           "outline",
		ZenMode:              false,
		ViewMode:             string(ViewSplit),
		FontSize:             14,
		LineHeight:           1.55,
		TabSize:              2,
		SoftWrap:             true,
		LineNumbers:          true,
		Minimap:              false,
		VimMode:              false,
		AutoSave:             false,
		AutoSaveDelayMs:      2000,
		HeadingFoldEnabled:   true,
		PreviewFontSize:      16,
		ZoomPercent:          100,
		SyncScroll:           true,
		TocFollowEditor:      true,
		MathDialect:          "tex",
		EditorToolbarHidden:  []string{},
		TitlebarToolbarHidden: []string{},
		Shortcuts:            map[string]string{},
		RestoreSession:       true,
		AutoReload:           true,
		path:                 settingsPath(),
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

// Load reads preferences from disk if present.
func (s *Settings) Load() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	s.mu.Lock()
	_ = json.Unmarshal(data, s)
	if s.Shortcuts == nil {
		s.Shortcuts = map[string]string{}
	}
	if s.ZoomPercent < 50 || s.ZoomPercent > 300 {
		s.ZoomPercent = 100
	}
	if s.SplitRatio < 0.2 || s.SplitRatio > 0.8 {
		s.SplitRatio = 0.5
	}
	if s.ViewMode == "" {
		s.ViewMode = string(ViewSplit)
	}
	if s.SidebarTab == "" {
		s.SidebarTab = "outline"
	}
	if s.MathDialect == "" {
		s.MathDialect = "tex"
	}
	s.mu.Unlock()
}

// Save writes preferences atomically to disk.
func (s *Settings) Save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s, "", "  ")
	path := s.path
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ExportJSON returns serialized preferences.
func (s *Settings) ExportJSON() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return json.MarshalIndent(s, "", "  ")
}

// ImportJSON merges preferences from JSON bytes and persists them.
func (s *Settings) ImportJSON(data []byte) error {
	s.mu.Lock()
	path := s.path
	if err := json.Unmarshal(data, s); err != nil {
		s.mu.Unlock()
		return err
	}
	s.path = path
	s.mu.Unlock()
	return s.Save()
}

// Getters and setters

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

func (s *Settings) SetCustomThemeName(name string) {
	s.mu.Lock()
	s.CustomThemeName = name
	s.ThemeMode = ThemeCustom
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) GetCustomThemeName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.CustomThemeName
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

func (s *Settings) GetSplitRatio() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SplitRatio
}

func (s *Settings) SetViewMode(mode ViewMode) {
	s.mu.Lock()
	s.ViewMode = string(mode)
	s.ShowPreview = mode != ViewEdit
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) GetViewMode() ViewMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	switch ViewMode(s.ViewMode) {
	case ViewEdit, ViewSplit, ViewPreview:
		return ViewMode(s.ViewMode)
	default:
		return ViewSplit
	}
}

func (s *Settings) TogglePreview() {
	s.mu.Lock()
	s.ShowPreview = !s.ShowPreview
	if s.ShowPreview {
		s.ViewMode = string(ViewSplit)
	} else {
		s.ViewMode = string(ViewEdit)
	}
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleTOC() {
	s.mu.Lock()
	s.ShowTOC = !s.ShowTOC
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleToolbar() {
	s.mu.Lock()
	s.ShowToolbar = !s.ShowToolbar
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleZen() {
	s.mu.Lock()
	s.ZenMode = !s.ZenMode
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleFullWidth() {
	s.mu.Lock()
	s.FullWidthPreview = !s.FullWidthPreview
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleSyncScroll() {
	s.mu.Lock()
	s.SyncScroll = !s.SyncScroll
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleVimMode() {
	s.mu.Lock()
	s.VimMode = !s.VimMode
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) ToggleSwapPanes() {
	s.mu.Lock()
	if s.SplitEditorSide == "right" {
		s.SplitEditorSide = "left"
	} else {
		s.SplitEditorSide = "right"
	}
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

func (s *Settings) SetPreviewFontSize(n float32) {
	if n < 11 {
		n = 11
	}
	if n > 28 {
		n = 28
	}
	s.mu.Lock()
	s.PreviewFontSize = n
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

func (s *Settings) SetZoom(percent float32) {
	if percent < 50 {
		percent = 50
	}
	if percent > 300 {
		percent = 300
	}
	s.mu.Lock()
	s.ZoomPercent = percent
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetSidebarTab(tab string) {
	s.mu.Lock()
	s.SidebarTab = tab
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetMathFontPath(p string) {
	s.mu.Lock()
	s.MathFontPath = p
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetMathDialect(d string) {
	if d != "typst" {
		d = "tex"
	}
	s.mu.Lock()
	s.MathDialect = d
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

func (s *Settings) EditorLineNumbers() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.LineNumbers
}

func (s *Settings) EditorMinimap() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Minimap
}

func (s *Settings) EditorVimMode() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.VimMode
}

func (s *Settings) EditorTabSize() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.TabSize <= 0 {
		return 2
	}
	return s.TabSize
}

func (s *Settings) SyncScrollEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SyncScroll
}

func (s *Settings) GetZoomPercent() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ZoomPercent <= 0 {
		return 100
	}
	return s.ZoomPercent
}

func (s *Settings) GetFullWidthPreview() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.FullWidthPreview
}

func (s *Settings) GetAlternatingTableRows() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.AlternatingTableRows
}

func (s *Settings) GetSoftBreaks() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SoftBreaks
}

func (s *Settings) GetPreviewFontSize() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.PreviewFontSize <= 0 {
		return 16
	}
	return s.PreviewFontSize
}

func (s *Settings) GetSplitEditorSide() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.SplitEditorSide == "right" {
		return "right"
	}
	return "left"
}

func (s *Settings) GetSidebarTab() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.SidebarTab == "files" {
		return "files"
	}
	return "outline"
}

func (s *Settings) GetMathFontPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.MathFontPath
}

func (s *Settings) GetMathDialect() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.MathDialect == "typst" {
		return "typst"
	}
	return "tex"
}

func (s *Settings) GetAutoReload() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.AutoReload
}

func (s *Settings) SetAutoReload(v bool) {
	s.mu.Lock()
	s.AutoReload = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetSoftWrap(v bool) {
	s.mu.Lock()
	s.SoftWrap = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetLineNumbers(v bool) {
	s.mu.Lock()
	s.LineNumbers = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetMinimap(v bool) {
	s.mu.Lock()
	s.Minimap = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetAlternatingTableRows(v bool) {
	s.mu.Lock()
	s.AlternatingTableRows = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetSoftBreaks(v bool) {
	s.mu.Lock()
	s.SoftBreaks = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) SetAutoSave(v bool) {
	s.mu.Lock()
	s.AutoSave = v
	s.mu.Unlock()
	_ = s.Save()
}

func (s *Settings) GetAutoSave() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.AutoSave
}
