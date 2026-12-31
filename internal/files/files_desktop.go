//go:build !js

package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"fmt"
	"time"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
)

// DefaultSaveDir returns the cross-platform Documents/ZenMark directory
// (Windows, macOS, and Linux), creating it automatically if it does not exist.
func DefaultSaveDir() string {
	docs := ""
	if runtime.GOOS == "linux" {
		if xdg := strings.TrimSpace(os.Getenv("XDG_DOCUMENTS_DIR")); xdg != "" {
			docs = xdg
		}
	}
	if docs == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return ""
		}
		docs = filepath.Join(home, "Documents")
	}
	dir := filepath.Join(docs, "ZenMark")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	return dir
}

// OpenDialog prompts the user for a Markdown file and reads it.
func OpenDialog(w *mygo.Window) (*document.Document, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      w,
		Title:       "Open Markdown File",
		DefaultPath: DefaultSaveDir(),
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
	defaultPath := defaultName
	if dir := DefaultSaveDir(); dir != "" {
		defaultPath = filepath.Join(dir, defaultName)
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Save Markdown File",
		DefaultPath: defaultPath,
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
		return filepath.ToSlash(full), nil
	}
	return filepath.ToSlash(filepath.Join("assets", name)), nil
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
