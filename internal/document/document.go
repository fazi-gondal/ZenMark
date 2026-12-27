// Package document models an open Markdown document separate from window state.
// Markdown text is the source of truth; the editor buffer is the live text.
package document

import (
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui/editor"
)

// ID uniquely identifies a document for the life of the process.
type ID uint64

var nextID atomic.Uint64

// Document is one Markdown file (or an untitled buffer).
type Document struct {
	mu     sync.RWMutex
	id     ID
	path   string // absolute path, empty when untitled
	title  string // display name
	buffer *editor.Buffer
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
	return &Document{
		id:     id,
		title:  "Untitled",
		buffer: buf,
	}
}

// Open loads a document from path with the given UTF-8 content.
func Open(path, content string) *Document {
	buf := editor.NewBuffer(content)
	buf.SetLanguage(editor.LanguageFor(path))
	buf.MarkSaved()
	id := ID(nextID.Add(1))
	return &Document{
		id:     id,
		path:   path,
		title:  filepath.Base(path),
		buffer: buf,
	}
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

func (d *Document) Modified() bool { return d.buffer.Modified() }

func (d *Document) SetPath(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.path = path
	d.title = filepath.Base(path)
	d.buffer.SetLanguage(editor.LanguageFor(path))
}

func (d *Document) MarkSaved() { d.buffer.MarkSaved() }

func (d *Document) WindowTitle() string {
	return fmt.Sprintf("%s — ZenMark", d.DisplayTitle())
}

const defaultWelcome = `# Welcome to ZenMark

Native Markdown editor built with [MyGo](https://github.com/egoist/mygo).

## What you can do

- Edit Markdown on the left
- See a live GitHub-style preview on the right
- Open and save ` + "`.md`" + ` files from the File menu
- Use the formatting toolbar for bold, italic, headings, lists, and links

## Sample syntax

| Feature | Example |
| --- | --- |
| **Bold** | bold |
| *Italic* | italic |
| Code | inline and fenced blocks |
| Lists | ordered and task lists |

### Task list

- [x] Phase 1 shell
- [x] Source editor
- [x] Live preview
- [ ] Synchronized scrolling
- [ ] Tabs

### Code

` + "```go\npackage main\n\nfunc main() {\n\tprintln(\"hello, zenmark\")\n}\n```" + `

> Tip: press **Cmd/Ctrl+S** to save, **Cmd/Ctrl+O** to open.

Happy writing.
`
