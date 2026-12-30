//go:build !js

package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"zenmark/internal/document"
	"zenmark/internal/files"
)

// HTML prompts for a destination and writes a self-contained styled HTML file.
func HTML(w *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	title, base := exportTitleAndName(doc)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Export HTML",
		DefaultPath: base + ".html",
		Filters:     []mygo.FileFilter{{Name: "HTML", Extensions: []string{"html", "htm"}}},
	})
	if err != nil || path == "" {
		return "", err
	}
	content := RenderHTML(title, doc.Text(), false)
	if err := files.AtomicWrite(path, []byte(content)); err != nil {
		return "", err
	}
	return path, nil
}

// PDFAsync exports doc to a PDF file using MyGo's native system WebView PrintToPDF
// without ever blocking the main UI thread. onDone is called on completion.
func PDFAsync(w *mygo.Window, doc *document.Document, onDone func(path string, err error)) {
	if doc == nil {
		if onDone != nil {
			onDone("", nil)
		}
		return
	}
	title, base := exportTitleAndName(doc)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Export PDF",
		DefaultPath: base + ".pdf",
		Filters:     []mygo.FileFilter{{Name: "PDF Document", Extensions: []string{"pdf"}}},
	})
	if err != nil || path == "" {
		if onDone != nil {
			onDone("", err)
		}
		return
	}

	htmlStr := RenderHTML(title, doc.Text(), false)
	tmpFile, err := os.CreateTemp("", "zenmark-pdf-*.html")
	if err != nil {
		if onDone != nil {
			onDone("", err)
		}
		return
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.WriteString(htmlStr); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		if onDone != nil {
			onDone("", err)
		}
		return
	}
	_ = tmpFile.Close()

	fileURL := "file:///" + strings.TrimPrefix(filepath.ToSlash(tmpPath), "/")

	var once sync.Once
	pdfWin := mygo.NewWindow(mygo.WindowOptions{
		Title:  "PDF Export",
		Width:  900,
		Height: 1100,
		Hidden: true,
		URL:    fileURL,
	})

	finish := func(outPath string, outErr error) {
		once.Do(func() {
			_ = os.Remove(tmpPath)
			if pdfWin != nil && !pdfWin.IsDestroyed() {
				pdfWin.Close()
			}
			if onDone != nil {
				if w != nil && !w.IsDestroyed() {
					w.Update(func() { onDone(outPath, outErr) })
				} else {
					onDone(outPath, outErr)
				}
			}
		})
	}

	// Safety timeout so a hung WebView load never leaks the hidden window.
	timer := time.AfterFunc(30*time.Second, func() {
		finish("", fmt.Errorf("PDF export timed out after 30s"))
	})

	pdfWin.Page().OnDidFinishLoad(func() {
		go func() {
			defer timer.Stop()
			margin := 0.39 // ~1cm page margin
			pdfBytes, pdfErr := pdfWin.Page().PrintToPDF(mygo.PDFOptions{
				PageSize:   mygo.PageA4,
				Margins:    &mygo.Margins{Top: margin, Right: margin, Bottom: margin, Left: margin},
				Background: true,
			})
			if pdfErr != nil {
				finish("", pdfErr)
				return
			}
			if werr := files.AtomicWrite(path, pdfBytes); werr != nil {
				finish("", werr)
				return
			}
			finish(path, nil)
		}()
	})
	pdfWin.Page().OnDidFailLoad(func(ev *mygo.LoadError) {
		timer.Stop()
		desc := "unknown load error"
		if ev != nil {
			desc = ev.Description
		}
		finish("", fmt.Errorf("load print HTML failed: %s", desc))
	})
}

// PDF starts a non-blocking PDF export via PDFAsync.
func PDF(w *mygo.Window, doc *document.Document) (string, error) {
	PDFAsync(w, doc, nil)
	return "", nil
}
