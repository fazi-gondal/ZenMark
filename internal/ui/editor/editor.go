// Package editor is the Markdown source editing surface built on MyGo ui/editor.
package editor

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"

	"zenmark/internal/document"
	"zenmark/internal/settings"
)

// Pane holds the retained editor state for one document.
type Pane struct {
	Doc   *document.Document
	State *editor.State
}

// NewPane builds editor state for doc using current settings.
func NewPane(doc *document.Document, cfg *settings.Settings) *Pane {
	st := &editor.State{
		Buffer:   doc.Buffer(),
		SoftWrap: cfg.EditorSoftWrap(),
		Font: editor.Font{
			Size: cfg.EditorFontSize(),
		},
		LineHeight:  cfg.EditorLineHeight(),
		LineNumbers: editor.LineNumbersOn,
		TabSize:     2,
		Indent:      editor.IndentSpaces,
	}
	return &Pane{Doc: doc, State: st}
}

// View mounts the source editor and focuses it.
func (p *Pane) View() {
	editor.View(p.State).
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).
		Focus()
}

// GoToLine moves the caret to a 0-based line and scrolls it into view.
func (p *Pane) GoToLine(line int) {
	st := p.State
	buf := st.Buffer
	if line < 0 {
		line = 0
	}
	if n := buf.LineCount(); line >= n {
		line = n - 1
		if line < 0 {
			line = 0
		}
	}
	pos := editor.Pos{Line: line, Col: 0}
	st.GoTo(pos)
	// ScrollTo takes a line index in this MyGo version.
	st.ScrollTo(line)
}

// ScrollFraction returns a 0–1 estimate of vertical scroll position.
func (p *Pane) ScrollFraction() float64 {
	st := p.State
	n := st.Buffer.LineCount()
	if n <= 1 {
		return 0
	}
	pos := st.CursorPos()
	f := float64(pos.Line) / float64(n-1)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// WrapSelection surrounds the primary selection with left and right markers.
func (p *Pane) WrapSelection(left, right string) {
	st := p.State
	text := st.SelectedText()
	if text == "" {
		st.Insert(left + right)
		return
	}
	st.Insert(left + text + right)
}

// ToggleLinePrefix adds or removes a prefix on each selected line.
func (p *Pane) ToggleLinePrefix(prefix string) {
	st := p.State
	buf := st.Buffer
	sel := st.Selection()
	startOff, endOff := sel.Start(), sel.End()
	startLine := buf.Pos(startOff).Line
	endLine := buf.Pos(endOff).Line
	if endOff > startOff && buf.Pos(endOff).Col == 0 && endLine > startLine {
		endLine--
	}
	buf.Transact(func() {
		buf.NameStep("Format")
		for line := endLine; line >= startLine; line-- {
			lineText := buf.Line(line)
			off := buf.Offset(editor.Pos{Line: line, Col: 0})
			if strings.HasPrefix(lineText, prefix) {
				buf.Edit(editor.Edit{Start: off, End: off + len(prefix), Text: ""})
			} else {
				buf.Edit(editor.Edit{Start: off, End: off, Text: prefix})
			}
		}
	})
}

// InsertHeading sets an ATX heading level (1–6) on the current line.
func (p *Pane) InsertHeading(level int) {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	prefix := strings.Repeat("#", level) + " "
	st := p.State
	buf := st.Buffer
	pos := st.CursorPos()
	line := buf.Line(pos.Line)
	off := buf.Offset(editor.Pos{Line: pos.Line, Col: 0})
	trimmed := line
	for strings.HasPrefix(trimmed, "#") {
		trimmed = strings.TrimPrefix(trimmed, "#")
	}
	trimmed = strings.TrimLeft(trimmed, " ")
	end := off + len(line)
	buf.Transact(func() {
		buf.NameStep("Heading")
		buf.Edit(editor.Edit{Start: off, End: end, Text: prefix + trimmed})
	})
}

// InsertLink wraps selection as [text](url) or inserts a link template.
func (p *Pane) InsertLink() {
	st := p.State
	text := st.SelectedText()
	if text == "" {
		text = "text"
	}
	st.Insert("[" + text + "](https://)")
}

// InsertCodeFence inserts a fenced code block.
func (p *Pane) InsertCodeFence() {
	st := p.State
	text := st.SelectedText()
	if text == "" {
		st.Insert("```\n\n```")
		return
	}
	st.Insert("```\n" + text + "\n```")
}

// InsertImage inserts a Markdown image reference.
func (p *Pane) InsertImage(path string) {
	if path == "" {
		path = "image.png"
	}
	p.State.Insert("![image](" + path + ")")
}

// StatusText is a reactive status string for the status bar.
func (p *Pane) StatusText() string {
	st := p.State
	pos := st.CursorPos()
	return fmt.Sprintf("Ln %d, Col %d · %d lines", pos.Line+1, pos.Col+1, st.Buffer.LineCount())
}
