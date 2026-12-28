// Package document models an open Markdown document separate from window state.
// Markdown text is the source of truth; the editor buffer holds the live text.
package document

import (
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// ID uniquely identifies a document for the life of the process.
type ID uint64

var nextID atomic.Uint64

// Document is one Markdown file (or an untitled buffer).
type Document struct {
	mu               sync.RWMutex
	id               ID
	path             string // absolute path, empty when untitled
	title            string // display name
	buffer           *editor.Buffer
	textSig          *ui.Signal[string]
	modifiedSig      *ui.Signal[bool]
	externalConflict bool
	diskContent      string
	scrollFraction   float64
}

func (d *Document) attachBufferListener() {
	d.buffer.OnEdit(func(_, newSnap editor.Snapshot, _ []editor.Change) {
		d.textSig.Set(newSnap.String())
		d.modifiedSig.Set(d.buffer.Modified())
	})
}

// New creates an untitled document with optional initial Markdown source.
func New(source string) *Document {
	if source == "" {
		source = defaultWelcome
	}
	buf := editor.NewBuffer(source)
	buf.SetLanguage(editor.LanguageFor("note.md"))
	buf.MarkSaved()
	id := ID(nextID.Add(1))
	d := &Document{
		id:          id,
		title:       "Untitled",
		buffer:      buf,
		textSig:     ui.NewSignal(source),
		modifiedSig: ui.NewSignal(false),
	}
	d.attachBufferListener()
	return d
}

// Open loads a document from path with the given UTF-8 content.
func Open(path, content string) *Document {
	buf := editor.NewBuffer(content)
	buf.SetLanguage(editor.LanguageFor(path))
	buf.MarkSaved()
	id := ID(nextID.Add(1))
	d := &Document{
		id:          id,
		path:        path,
		title:       filepath.Base(path),
		buffer:      buf,
		textSig:     ui.NewSignal(content),
		modifiedSig: ui.NewSignal(false),
		diskContent: content,
	}
	d.attachBufferListener()
	return d
}

func (d *Document) ID() ID { return d.id }

func (d *Document) Path() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.path
}

func (d *Document) Title() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.path != "" {
		return filepath.Base(d.path)
	}
	return d.title
}

func (d *Document) DisplayTitle() string {
	t := d.Title()
	if d.Modified() {
		return t + " •"
	}
	return t
}

func (d *Document) Buffer() *editor.Buffer { return d.buffer }

func (d *Document) Text() string { return d.buffer.String() }

// TextReactive returns the live document text while registering a MyGo signal
// dependency so preview, outline, and status bar update on every keystroke.
func (d *Document) TextReactive() string { return d.textSig.Get() }

func (d *Document) Modified() bool { return d.buffer.Modified() }

// ModifiedReactive returns the live dirty state as a tracked MyGo signal read.
func (d *Document) ModifiedReactive() bool { return d.modifiedSig.Get() }

func (d *Document) SetPath(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.path = path
	d.title = filepath.Base(path)
	d.buffer.SetLanguage(editor.LanguageFor(path))
}

func (d *Document) MarkSaved() {
	d.mu.Lock()
	d.diskContent = d.buffer.String()
	d.externalConflict = false
	d.mu.Unlock()
	d.buffer.MarkSaved()
	d.modifiedSig.Set(false)
}

func (d *Document) WindowTitle() string {
	return fmt.Sprintf("%s — ZenMark", d.DisplayTitle())
}

// SetExternalConflict records an external disk change awaiting user review.
func (d *Document) SetExternalConflict(diskContent string) {
	d.mu.Lock()
	d.diskContent = diskContent
	d.externalConflict = true
	d.mu.Unlock()
}

// ClearExternalConflict dismisses the external conflict banner.
func (d *Document) ClearExternalConflict() {
	d.mu.Lock()
	d.externalConflict = false
	d.mu.Unlock()
}

// ExternalConflict returns whether disk content diverged from dirty local edits.
func (d *Document) ExternalConflict() (string, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.diskContent, d.externalConflict
}

// ReplaceWithDisk replaces the buffer with diskContent and marks it clean.
func (d *Document) ReplaceWithDisk(diskContent string) {
	d.mu.Lock()
	d.diskContent = diskContent
	d.externalConflict = false
	d.mu.Unlock()
	d.buffer.Reset(diskContent)
	d.buffer.MarkSaved()
	d.textSig.Set(diskContent)
	d.modifiedSig.Set(false)
}

// ScrollFraction gets the saved vertical scroll ratio (0–1).
func (d *Document) ScrollFraction() float64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.scrollFraction
}

// SetScrollFraction stores the document's vertical scroll ratio (0–1).
func (d *Document) SetScrollFraction(f float64) {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	d.mu.Lock()
	d.scrollFraction = f
	d.mu.Unlock()
}

const defaultWelcome = `# Welcome to ZenMark

A fast, minimalist native Markdown editor built with **Go** and **MyGo**, inspired by [Markpad](https://github.com/alecdotdev/Markpad).

> [!TIP]
> Press **Ctrl+O** to open a file, **Ctrl+S** to save, **Ctrl+F** to search, or **Ctrl+Shift+Z** for Zen Mode.

## Features

- GitHub-styled live Markdown preview with syntax highlighting
- Pure Go **Mermaid** diagrams powered by ` + "`pele-go`" + `
- Pure Go **LaTeX** math typesetting powered by ` + "`untie`" + `
- Split view with draggable handle, swap panes, and synchronized scrolling
- Outline (TOC), folder explorer, tabs, pinned tags, and custom VS Code themes
- HTML export & native system WebView PDF export

## Table Example

| Feature | Engine | Status |
| --- | --- | --- |
| UI & Windowing | MyGo ` + "`v1.0.0-beta.17`" + ` | Native |
| Mermaid | ` + "`pele-go`" + ` | Vector SVG |
| LaTeX Math | ` + "`untie`" + ` | Vector SVG |
| Themes | Markpad Light / Dark / VS Code JSON | Built-in |

## Math Example

Euler's identity inline: $e^{i\pi} + 1 = 0$, and the Gaussian integral:

$$
\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}
$$

## Mermaid Diagram

` + "```mermaid\nflowchart LR\n    A[Markdown Source] --> B[MyGo Parser]\n    B --> C[Native Preview]\n    B --> D[pele-go SVG]\n    B --> E[untie Math SVG]\n```" + `

## Checklist

- [x] Native MyGo shell & crisp SVG icons
- [x] Markpad light & dark design tokens
- [x] Mermaid vector SVG rendering
- [x] Advanced LaTeX math typesetting
- [x] Native WebView PDF export

Happy writing!
`
