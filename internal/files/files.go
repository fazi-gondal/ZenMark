// Package files opens and saves Markdown documents via native dialogs.
package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
)

var mdFilter = []mygo.FileFilter{
	{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown", "mkd"}},
	{Name: "All files", Extensions: []string{"*"}},
}

// OpenDialog shows the system open dialog and returns a loaded Document.
// Cancel returns (nil, nil).
func OpenDialog(parent *mygo.Window) (*document.Document, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent,
		Title:  "Open Markdown",
		Filters: mdFilter,
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, nil
	}
	return ReadPath(paths[0])
}

// ReadPath loads a Markdown file from disk.
func ReadPath(path string) (*document.Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	return document.Open(abs, string(data)), nil
}

// Save writes the document. If path is empty, shows Save As.
// Returns the path written (or "" if cancelled).
func Save(parent *mygo.Window, doc *document.Document) (string, error) {
	path := doc.Path()
	if path == "" {
		return SaveAs(parent, doc)
	}
	if err := writeFile(path, doc.Text()); err != nil {
		return "", err
	}
	doc.MarkSaved()
	return path, nil
}

// SaveAs always prompts for a path.
func SaveAs(parent *mygo.Window, doc *document.Document) (string, error) {
	def := doc.Path()
	if def == "" {
		def = "Untitled.md"
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       "Save Markdown",
		DefaultPath: def,
		Filters:     mdFilter,
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if !hasMarkdownExt(path) {
		path += ".md"
	}
	if err := writeFile(path, doc.Text()); err != nil {
		return "", err
	}
	abs, _ := filepath.Abs(path)
	doc.SetPath(abs)
	doc.MarkSaved()
	return abs, nil
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && !os.IsExist(err) {
		// ignore if path has no dir
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func hasMarkdownExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return false
}
