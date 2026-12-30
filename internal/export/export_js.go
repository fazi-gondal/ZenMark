//go:build js

package export

import (
	"syscall/js"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
	"zenmark/internal/files"
)

// HTML downloads a self-contained styled HTML file in the browser.
func HTML(_ *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	title, base := exportTitleAndName(doc)
	filename := base + ".html"
	content := RenderHTML(title, doc.Text(), false)
	if err := files.Download(filename, "text/html;charset=utf-8", []byte(content)); err != nil {
		return "", err
	}
	return filename, nil
}

// PDFAsync opens a clean print preview window in the browser and invokes print()
// so the user can save as a crisp vector PDF with full @page CSS support.
func PDFAsync(_ *mygo.Window, doc *document.Document, onDone func(path string, err error)) {
	if doc == nil {
		if onDone != nil {
			onDone("", nil)
		}
		return
	}
	title, base := exportTitleAndName(doc)
	htmlStr := RenderHTML(title, doc.Text(), false)

	// Open a hidden iframe to print cleanly without popup blockers.
	gdoc := js.Global().Get("document")
	iframe := gdoc.Call("createElement", "iframe")
	style := iframe.Get("style")
	style.Set("position", "fixed")
	style.Set("right", "0")
	style.Set("bottom", "0")
	style.Set("width", "0")
	style.Set("height", "0")
	style.Set("border", "0")
	gdoc.Get("body").Call("appendChild", iframe)

	cwin := iframe.Get("contentWindow")
	cdoc := cwin.Get("document")
	cdoc.Call("open")
	cdoc.Call("write", htmlStr)
	cdoc.Call("close")

	// Wait briefly for SVG/layout paint, then trigger print.
	js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
		cwin.Call("focus")
		cwin.Call("print")
		js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
			gdoc.Get("body").Call("removeChild", iframe)
			return nil
		}), 5000)
		return nil
	}), 250)

	if onDone != nil {
		onDone(base+".pdf", nil)
	}
}

// PDF triggers PDFAsync on browsers.
func PDF(w *mygo.Window, doc *document.Document) (string, error) {
	PDFAsync(w, doc, nil)
	return "", nil
}
