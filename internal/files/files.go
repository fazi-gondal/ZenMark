// Package files handles safe atomic document I/O, image pasting, folder scanning, and OS reveal.
package files

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
)

// DirEntry represents one item in the folder explorer sidebar.
type DirEntry struct {
	Name  string
	Path  string
	IsDir bool
}

// OpenDialog prompts the user for a Markdown file and reads it.
func OpenDialog(w *mygo.Window) (*document.Document, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: w,
		Title:  "Open Markdown File",
		Filters: []mygo.FileFilter{
			{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown", "mkd", "txt"}},
			{Name: "All Files", Extensions: []string{"*"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	return ReadPath(paths[0])
}

// OpenFolderDialog prompts the user to choose a folder for the explorer sidebar.
func OpenFolderDialog(w *mygo.Window) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    w,
		Title:     "Open Folder",
		Directory: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// OpenThemeDialog prompts for a VS Code or ZenMark JSON theme file.
func OpenThemeDialog(w *mygo.Window) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: w,
		Title:  "Import Theme JSON",
		Filters: []mygo.FileFilter{
			{Name: "JSON Theme", Extensions: []string{"json"}},
			{Name: "All Files", Extensions: []string{"*"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// ReadPath reads a UTF-8 file from disk into a new Document.
func ReadPath(path string) (*document.Document, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	return document.Open(abs, string(data)), nil
}

// AtomicWrite writes data safely using a temp file and atomic rename.
func AtomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".zenmark-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// Save writes doc to its current path, or opens Save As if untitled.
func Save(w *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	if p := doc.Path(); p != "" {
		if err := AtomicWrite(p, []byte(doc.Text())); err != nil {
			return "", err
		}
		doc.MarkSaved()
		return p, nil
	}
	return SaveAs(w, doc)
}

// SaveAs prompts for a destination path and writes doc atomically.
func SaveAs(w *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	defaultName := doc.Title()
	if !strings.Contains(defaultName, ".") {
		defaultName += ".md"
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Save Markdown File",
		DefaultPath: defaultName,
		Filters: []mygo.FileFilter{
			{Name: "Markdown", Extensions: []string{"md", "markdown", "txt"}},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := AtomicWrite(path, []byte(doc.Text())); err != nil {
		return "", err
	}
	doc.SetPath(path)
	doc.MarkSaved()
	return path, nil
}

// SavePastedImage saves raw image bytes next to docPath under assets/ and returns a relative Markdown path.
func SavePastedImage(docPath string, pngData []byte, ext string) (string, error) {
	if ext == "" {
		ext = ".png"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	baseDir := filepath.Dir(docPath)
	if docPath == "" {
		baseDir = os.TempDir()
	}
	assetsDir := filepath.Join(baseDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("image-%s%s", time.Now().Format("20060102-150405"), ext)
	full := filepath.Join(assetsDir, name)
	if err := AtomicWrite(full, pngData); err != nil {
		return "", err
	}
	if docPath == "" {
		return full, nil
	}
	return filepath.ToSlash(filepath.Join("assets", name)), nil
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

// RevealInOS opens the OS file manager highlighting path.
func RevealInOS(path string) error {
	if path == "" {
		return nil
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", "/select,", filepath.Clean(path)).Start()
	case "darwin":
		return exec.Command("open", "-R", path).Start()
	default:
		return exec.Command("xdg-open", filepath.Dir(path)).Start()
	}
}
