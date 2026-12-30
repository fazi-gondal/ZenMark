//go:build js

package files

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"syscall/js"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
)

// Download triggers a browser file download with the given bytes and MIME type.
func Download(filename, mime string, data []byte) error {
	doc := js.Global().Get("document")
	if doc.IsUndefined() {
		return nil
	}
	uint8Arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(uint8Arr, data)
	blob := js.Global().Get("Blob").New(
		[]any{uint8Arr},
		map[string]any{"type": mime},
	)
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", filename)
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	doc.Get("body").Call("removeChild", a)
	js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		return nil
	}), 2000)
	return nil
}

// OpenDialog prompts the user for a Markdown file using the browser file picker.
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

// OpenFolderDialog is unavailable in browsers.
func OpenFolderDialog(_ *mygo.Window) (string, error) {
	return "", nil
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

// Save downloads doc as a .md file in the browser and marks it clean.
func Save(w *mygo.Window, doc *document.Document) (string, error) {
	return SaveAs(w, doc)
}

// SaveAs downloads doc as a .md file in the browser and marks it clean.
func SaveAs(_ *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	name := doc.Title()
	if !strings.Contains(name, ".") {
		name += ".md"
	}
	if err := Download(name, "text/markdown;charset=utf-8", []byte(doc.Text())); err != nil {
		return "", err
	}
	doc.MarkSaved()
	return name, nil
}

// SavePastedImage returns an inline data URL on browsers so images render everywhere
// (preview, HTML export, and PDF print) with no filesystem required.
func SavePastedImage(_ string, data []byte, ext string) (string, error) {
	mime := "image/png"
	switch strings.ToLower(strings.TrimPrefix(ext, ".")) {
	case "jpg", "jpeg":
		mime = "image/jpeg"
	case "gif":
		mime = "image/gif"
	case "svg":
		mime = "image/svg+xml"
	case "webp":
		mime = "image/webp"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// RevealInOS is a no-op on browsers.
func RevealInOS(_ string) error { return nil }

// AtomicWrite is a no-op on browsers (storage uses localStorage/downloads).
func AtomicWrite(_ string, _ []byte) error { return nil }

// Ensure unused imports don't break.
var _ = filepath.Base
