// Package files handles safe document I/O, image insertion, folder scanning, and OS reveal.
// Platform-specific operations live in files_desktop.go (!js) and files_js.go (js).
package files

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"zenmark/internal/document"
)

// DirEntry represents one item in the folder explorer sidebar.
type DirEntry struct {
	Name  string
	Path  string
	IsDir bool
}

// ReadPath reads a UTF-8 file from disk (or virtual /mygo-drop on browsers) into a new Document.
func ReadPath(path string) (*document.Document, error) {
	abs := path
	if !strings.HasPrefix(path, "/mygo-drop/") {
		if a, err := filepath.Abs(path); err == nil {
			abs = a
		}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	return document.Open(abs, string(data)), nil
}

// ListDir returns sorted subdirectories and Markdown/image files inside dir.
func ListDir(dir string) ([]DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]DirEntry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			if name == "node_modules" || name == "target" || name == "build" {
				continue
			}
			out = append(out, DirEntry{Name: name, Path: filepath.Join(dir, name), IsDir: true})
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".md", ".markdown", ".mdown", ".mkd", ".txt", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
			out = append(out, DirEntry{Name: name, Path: filepath.Join(dir, name), IsDir: false})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}
