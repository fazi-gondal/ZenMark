//go:build js

package files

import (
	"path/filepath"
	"strings"
	"syscall/js"
	"time"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
	"zenmark/internal/markdown"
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
	a.Get("style").Set("display", "none")
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	doc.Get("body").Call("removeChild", a)
	js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		return nil
	}), 2000)
	return nil
}

// generateMarkdownFilename matches ref/md-pdf: first heading (H1->H2->H3),
// sanitized and hyphenated, or markdown-YYYY-MM-DD.md fallback.
func generateMarkdownFilename(doc *document.Document) string {
	text := ""
	if doc != nil {
		text = doc.Text()
		if heads := markdown.Headings(text); len(heads) > 0 {
			for level := 1; level <= 3; level++ {
				for _, h := range heads {
					if h.Level == level {
						slug := markdown.Slug(strings.TrimSpace(h.Text))
						if slug != "" {
							if len(slug) > 50 {
								slug = slug[:50]
							}
							return slug + ".md"
						}
					}
				}
			}
		}
		if t := doc.Title(); t != "" && !strings.EqualFold(t, "Untitled") {
			base := strings.TrimSuffix(t, filepath.Ext(t))
			if base != "" {
				return base + ".md"
			}
		}
	}
	return "markdown-" + time.Now().Format("2006-01-02") + ".md"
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

// Save uses the browser File System Access API (showSaveFilePicker) when available
// (matching ref/md-pdf), falling back to a Blob download otherwise.
func Save(w *mygo.Window, doc *document.Document) (string, error) {
	return SaveAs(w, doc)
}

// SaveAs saves doc in the browser using showSaveFilePicker or Blob download.
func SaveAs(_ *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	filename := generateMarkdownFilename(doc)
	saved, canceled, err := SaveFile(filename, "Markdown files", "text/markdown", ".md", []byte(doc.Text()))
	if canceled || err != nil {
		return "", err
	}
	doc.MarkSaved()
	return saved, nil
}

// SaveFile saves content in the browser using window.showSaveFilePicker when available
// (matching ref/md-pdf), ignoring AbortError on cancel, and falling back to a Blob download.
func SaveFile(filename, description, mime, ext string, content []byte) (saved string, canceled bool, err error) {
	win := js.Global()
	if !win.Get("showSaveFilePicker").IsUndefined() {
		saved, canceled, err = saveWithPicker(filename, description, mime, ext, string(content))
		if canceled || err == nil {
			return saved, canceled, err
		}
		// Fall through to Blob download only if picker failed unexpectedly.
	}
	if err := Download(filename, mime+";charset=utf-8", content); err != nil {
		return "", false, err
	}
	return filename, false, nil
}

func saveWithPicker(filename, description, mime, ext, content string) (saved string, canceled bool, err error) {
	type res struct {
		name     string
		canceled bool
		err      error
	}
	ch := make(chan res, 1)

	opts := map[string]any{
		"suggestedName": filename,
		"types": []any{
			map[string]any{
				"description": description,
				"accept": map[string]any{
					mime: []any{ext},
				},
			},
		},
	}

	promise := js.Global().Call("showSaveFilePicker", opts)
	var onHandle, onPickErr js.Func
	onHandle = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer onHandle.Release()
		defer onPickErr.Release()
		handle := args[0]
		name := filename
		if n := handle.Get("name"); n.Type() == js.TypeString && n.String() != "" {
			name = n.String()
		}
		wp := handle.Call("createWritable")
		var onWritable, onWriteErr js.Func
		onWritable = js.FuncOf(func(_ js.Value, wargs []js.Value) any {
			defer onWritable.Release()
			defer onWriteErr.Release()
			writable := wargs[0]
			wp2 := writable.Call("write", content)
			var onWrote, onCloseErr js.Func
			onWrote = js.FuncOf(func(_ js.Value, _ []js.Value) any {
				defer onWrote.Release()
				cp := writable.Call("close")
				var onClosed js.Func
				onClosed = js.FuncOf(func(_ js.Value, _ []js.Value) any {
					defer onClosed.Release()
					defer onCloseErr.Release()
					ch <- res{name: name}
					return nil
				})
				cp.Call("then", onClosed, onCloseErr)
				return nil
			})
			onCloseErr = js.FuncOf(func(_ js.Value, eargs []js.Value) any {
				defer onCloseErr.Release()
				ch <- res{err: js.Error{Value: eargs[0]}}
				return nil
			})
			wp2.Call("then", onWrote, onCloseErr)
			return nil
		})
		onWriteErr = js.FuncOf(func(_ js.Value, eargs []js.Value) any {
			defer onWritable.Release()
			defer onWriteErr.Release()
			ch <- res{err: js.Error{Value: eargs[0]}}
			return nil
		})
		wp.Call("then", onWritable, onWriteErr)
		return nil
	})
	onPickErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer onHandle.Release()
		defer onPickErr.Release()
		errVal := args[0]
		if !errVal.IsNull() && !errVal.IsUndefined() {
			if errVal.Get("name").String() == "AbortError" {
				ch <- res{canceled: true}
				return nil
			}
		}
		ch <- res{err: js.Error{Value: errVal}}
		return nil
	})
	promise.Call("then", onHandle, onPickErr)

	r := <-ch
	return r.name, r.canceled, r.err
}

// SavePastedImage stores image bytes in memory behind a short zenmark-img:// URL
// so the browser editor never hangs on huge base64 lines. HTML/PDF export
// automatically inlines the real data: URL.
func SavePastedImage(_ string, data []byte, ext string) (string, error) {
	return StoreVirtualImage(data, ext), nil
}

// DefaultSaveDir is a no-op on browsers.
func DefaultSaveDir() string { return "" }

// RevealInOS is a no-op on browsers.
func RevealInOS(_ string) error { return nil }

// AtomicWrite is a no-op on browsers (storage uses localStorage/downloads).
func AtomicWrite(_ string, _ []byte) error { return nil }
