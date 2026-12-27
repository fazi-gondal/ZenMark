// Package export writes HTML (and later PDF) independently of the editor UI.
package export

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
	"zenmark/internal/markdown"
)

// HTML writes a self-contained HTML file. If path is empty, shows Save dialog.
func HTML(parent *mygo.Window, doc *document.Document) (string, error) {
	def := doc.Path()
	if def == "" {
		def = "export.html"
	} else {
		def = stringsTrimExt(def) + ".html"
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       "Export HTML",
		DefaultPath: def,
		Filters: []mygo.FileFilter{
			{Name: "HTML", Extensions: []string{"html", "htm"}},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if filepath.Ext(path) == "" {
		path += ".html"
	}
	html := markdown.SimpleHTML(doc.Title(), doc.Text())
	if err := os.WriteFile(path, []byte(html), 0o644); err != nil {
		return "", fmt.Errorf("write html: %w", err)
	}
	return path, nil
}

func stringsTrimExt(p string) string {
	ext := filepath.Ext(p)
	return p[:len(p)-len(ext)]
}
