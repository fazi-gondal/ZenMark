// Package theme loads and lists custom appearance themes (JSON).
package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Theme is a user-importable color/typography pack.
type Theme struct {
	Name       string  `json:"name"`
	Background string  `json:"background"`
	Surface    string  `json:"surface"`
	Text       string  `json:"text"`
	Muted      string  `json:"muted"`
	Accent     string  `json:"accent"`
	Border     string  `json:"border"`
	FontSize   float32 `json:"fontSize"`
	LineHeight float32 `json:"lineHeight"`
}

// Builtin themes.
func Builtin() []Theme {
	return []Theme{
		{Name: "ZenMark Light", Background: "#ffffff", Surface: "#f6f8fa", Text: "#1f2328", Muted: "#656d76", Accent: "#0969da", Border: "#d0d7de", FontSize: 14, LineHeight: 1.55},
		{Name: "ZenMark Dark", Background: "#0d1117", Surface: "#161b22", Text: "#e6edf3", Muted: "#8b949e", Accent: "#2f81f7", Border: "#30363d", FontSize: 14, LineHeight: 1.55},
		{Name: "Sepia", Background: "#f4ecd8", Surface: "#ebe3cf", Text: "#5b4636", Muted: "#7a6a5a", Accent: "#8b5e3c", Border: "#d4c4a8", FontSize: 15, LineHeight: 1.65},
	}
}

// LoadFile reads a theme JSON file.
func LoadFile(path string) (Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Theme{}, err
	}
	var t Theme
	if err := json.Unmarshal(data, &t); err != nil {
		return Theme{}, err
	}
	if t.Name == "" {
		t.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return t, nil
}

// SaveFile writes a theme JSON file.
func SaveFile(path string, t Theme) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Dir is the user themes directory.
func Dir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "zenmark", "themes")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// ListUser loads all *.json themes from Dir.
func ListUser() []Theme {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return nil
	}
	var out []Theme
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		t, err := LoadFile(filepath.Join(Dir(), e.Name()))
		if err != nil {
			continue
		}
		out = append(out, t)
	}
	return out
}
