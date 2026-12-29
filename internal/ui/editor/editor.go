// Package editor is the Markdown source editing surface built on MyGo ui/editor,
// complete with Markpad's SVG formatting toolbar, table/callout pickers, FindBar,
// and opt-in core Vim mode.
package editor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"zenmark/internal/document"
	"zenmark/internal/settings"
	"zenmark/internal/ui/components"
	"zenmark/internal/ui/icons"
)

// CalloutKinds lists Markpad's supported callout types for the picker.
var CalloutKinds = []struct {
	Kind  string
	Label string
	Icon  icons.Name
}{
	{"NOTE", "Note", icons.Info},
	{"TIP", "Tip", icons.Tip},
	{"IMPORTANT", "Important", icons.Important},
	{"WARNING", "Warning", icons.Warning},
	{"CAUTION", "Caution", icons.Caution},
}

// VimMode represents the active Vim editing mode.
type VimMode string

const (
	VimInsert VimMode = "INSERT"
	VimNormal VimMode = "NORMAL"
	VimVisual VimMode = "VISUAL"
)

// Pane holds the retained editor state for one document.
type Pane struct {
	Doc      *document.Document
	Settings *settings.Settings
	State    *editor.State

	FindOpen      *ui.Signal[bool]
	FindQuery     *ui.Signal[string]
	ReplaceText   *ui.Signal[string]
	MatchCase     *ui.Signal[bool]
	HeadingPicker *ui.Signal[bool]
	TablePicker   *ui.Signal[bool]
	CalloutPicker *ui.Signal[bool]
	ImagePicker   *ui.Signal[bool]
	MorePicker    *ui.Signal[bool]
	VimState      *ui.Signal[VimMode]

	yankBuf     string
	pendingOp   string
	onEdit      func()
	onRefresh   func()
	onPickImage func()
}

// NewPane builds editor state for doc using current settings.
func NewPane(doc *document.Document, cfg *settings.Settings) *Pane {
	ln := editor.LineNumbersOff
	if cfg.EditorLineNumbers() {
		ln = editor.LineNumbersOn
	}
	st := &editor.State{
		Buffer:      doc.Buffer(),
		SoftWrap:    cfg.EditorSoftWrap(),
		Font:        editor.Font{Size: cfg.EditorFontSize()},
		LineHeight:  cfg.EditorLineHeight(),
		LineNumbers: ln,
		TabSize:     cfg.EditorTabSize(),
		Indent:      editor.IndentSpaces,
	}
	mode := VimInsert
	if cfg.EditorVimMode() {
		mode = VimNormal
	}
	return &Pane{
		Doc:           doc,
		Settings:      cfg,
		State:         st,
		FindOpen:      ui.NewSignal(false),
		FindQuery:     ui.NewSignal(""),
		ReplaceText:   ui.NewSignal(""),
		MatchCase:     ui.NewSignal(false),
		HeadingPicker: ui.NewSignal(false),
		TablePicker:   ui.NewSignal(false),
		CalloutPicker: ui.NewSignal(false),
		ImagePicker:   ui.NewSignal(false),
		MorePicker:    ui.NewSignal(false),
		VimState:      ui.NewSignal(mode),
	}
}

// SetOnRefresh registers a callback invoked when the toolbar hides itself.
func (p *Pane) SetOnRefresh(fn func()) {
	p.onRefresh = fn
}

// SetOnPickImage registers the device image picker callback.
func (p *Pane) SetOnPickImage(fn func()) {
	p.onPickImage = fn
}

// ApplySettings syncs live settings onto the editor.State.
func (p *Pane) ApplySettings(cfg *settings.Settings) {
	p.Settings = cfg
	p.State.SoftWrap = cfg.EditorSoftWrap()
	p.State.Font.Size = cfg.EditorFontSize()
	p.State.LineHeight = cfg.EditorLineHeight()
	p.State.TabSize = cfg.EditorTabSize()
	if cfg.EditorLineNumbers() {
		p.State.LineNumbers = editor.LineNumbersOn
	} else {
		p.State.LineNumbers = editor.LineNumbersOff
	}
	if !cfg.EditorVimMode() {
		p.VimState.Set(VimInsert)
	}
}

// SetOnEdit registers a callback invoked on buffer edits.
func (p *Pane) SetOnEdit(fn func()) {
	p.onEdit = fn
}

// View mounts the formatting toolbar (if visible), FindBar (if open), and source editor.
func (p *Pane) View() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Position(s.Relative)).Children(func() {
		ui.Show(p.Settings.ToolbarVisible, func() {
			p.toolbar()
		})
		ui.Show(p.FindOpen.Get, func() {
			p.findBar()
		})
		el := editor.View(p.State).
			Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0))
		el.OnKey(func(ev ui.KeyEvent) bool {
			if p.Settings.EditorVimMode() {
				return p.handleVimKey(ev)
			}
			return false
		})

		// Popovers
		ui.Show(p.HeadingPicker.Get, func() {
			p.headingPickerPopover()
		})
		ui.Show(p.TablePicker.Get, func() {
			p.tablePickerPopover()
		})
		ui.Show(p.CalloutPicker.Get, func() {
			p.calloutPickerPopover()
		})
		ui.Show(p.ImagePicker.Get, func() {
			p.imagePickerPopover()
		})
		ui.Show(p.MorePicker.Get, func() {
			p.morePickerPopover()
		})
	})
}

func (p *Pane) closePopovers() {
	p.HeadingPicker.Set(false)
	p.TablePicker.Set(false)
	p.CalloutPicker.Set(false)
	p.ImagePicker.Set(false)
	p.MorePicker.Set(false)
}

func (p *Pane) toolbar() {
	fullEditor := p.Settings.GetViewMode() == settings.ViewEdit
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(36),
		s.PaddingLeft(8),
		s.PaddingRight(8),
		s.Gap(2),
		s.Align(s.Center),
		s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		components.BorderBottom(s.Palette.Border),
	).Children(func() {
		// Fast Heading H1–H6 dropdown
		ui.ButtonBase().Style(
			s.Height(28),
			s.PaddingLeft(7),
			s.PaddingRight(5),
			s.Radius(5),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.Dynamic(func() s.Attr {
				if p.HeadingPicker.Get() {
					return s.Of(s.Background(s.Palette.SurfacePressed))
				}
				return s.Of()
			}),
		).Label("Headings (H1–H6)").Tooltip("Headings (H1–H6)").OnClick(func() {
			open := !p.HeadingPicker.Peek()
			p.closePopovers()
			p.HeadingPicker.Set(open)
		}).Children(func() {
			ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
				ui.Text("H").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				icons.View(icons.ChevronDown, 12, s.Palette.TextMuted)
			})
		})
		components.ToolbarDivider()

		// Primary inline formatting
		components.IconButton(icons.Bold, "Bold (Ctrl+B)", nil, func() { p.WrapSelection("**", "**") })
		components.IconButton(icons.Italic, "Italic (Ctrl+I)", nil, func() { p.WrapSelection("*", "*") })
		components.IconButton(icons.Underline, "Underline (Ctrl+U)", nil, func() { p.WrapSelection("<u>", "</u>") })
		components.IconButton(icons.Strikethrough, "Strikethrough", nil, func() { p.WrapSelection("~~", "~~") })
		components.IconButton(icons.InlineCode, "Inline Code (Ctrl+E)", nil, func() { p.WrapSelection("`", "`") })
		components.IconButton(icons.Callout, "Insert Alert / Callout", p.CalloutPicker.Get, func() {
			open := !p.CalloutPicker.Peek()
			p.closePopovers()
			p.CalloutPicker.Set(open)
		})
		components.ToolbarDivider()

		// Lists
		components.IconButton(icons.BulletList, "Bullet List", nil, func() { p.ToggleLinePrefix("- ") })
		components.IconButton(icons.OrderedList, "Numbered List", nil, func() { p.ToggleOrderedList() })
		components.IconButton(icons.Checklist, "Checklist", nil, func() { p.ToggleLinePrefix("- [ ] ") })
		components.ToolbarDivider()

		// Core blocks & insert — fill split toolbar space cleanly
		components.IconButton(icons.Quote, "Blockquote", nil, func() { p.ToggleLinePrefix("> ") })
		components.IconButton(icons.CodeBlock, "Code Block", nil, func() { p.InsertCodeFence() })
		components.IconButton(icons.Link, "Insert Link (Ctrl+K)", nil, func() { p.InsertLink() })
		components.IconButton(icons.Image, "Insert Image", p.ImagePicker.Get, func() {
			open := !p.ImagePicker.Peek()
			p.closePopovers()
			p.ImagePicker.Set(open)
		})
		components.IconButton(icons.Table, "Insert Table", p.TablePicker.Get, func() {
			open := !p.TablePicker.Peek()
			p.closePopovers()
			p.TablePicker.Set(open)
		})

		if fullEditor {
			// Full Editor mode: show every supported syntax button in one single row
			components.ToolbarDivider()
			components.IconButton(icons.Highlight, "Highlight (<mark>)", nil, func() { p.WrapSelection("<mark>", "</mark>") })
			components.IconButton(icons.Sub, "Subscript (<sub>)", nil, func() { p.WrapSelection("<sub>", "</sub>") })
			components.IconButton(icons.Sup, "Superscript (<sup>)", nil, func() { p.WrapSelection("<sup>", "</sup>") })
			components.IconButton(icons.Keyboard, "Keyboard Key (<kbd>)", nil, func() { p.WrapSelection("<kbd>", "</kbd>") })
			components.IconButton(icons.Rule, "Horizontal Rule", nil, func() { p.InsertHorizontalRule() })
			components.IconButton(icons.InlineMath, "Inline Math ($…$)", nil, func() { p.InsertInlineMath() })
			components.IconButton(icons.Math, "Display Math ($$…$$)", nil, func() { p.InsertDisplayMath() })
			components.IconButton(icons.Diagram, "Mermaid Diagram", nil, func() { p.InsertMermaid() })
		} else {
			// Split mode: put remaining syntax behind '+' More Insert menu
			ui.Box().Style(s.Grow(1))
			components.IconButton(icons.Plus, "More Insert Options", p.MorePicker.Get, func() {
				open := !p.MorePicker.Peek()
				p.closePopovers()
				p.MorePicker.Set(open)
			})
		}
	})
}

func (p *Pane) imagePickerPopover() {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(38),
		s.Left(360),
		s.Width(210),
		s.Padding(6),
		s.Radius(8),
		s.Background(s.Palette.Background),
		components.BorderAll(s.Palette.Border),
		s.Shadow(components.ModalShadow),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			components.MenuRow(icons.Globe, "From URL / Link", "", func() {
				p.ImagePicker.Set(false)
				p.State.Insert("![image](https://)")
			})
			components.MenuRow(icons.Upload, "From Device…", "", func() {
				p.ImagePicker.Set(false)
				if p.onPickImage != nil {
					p.onPickImage()
				}
			})
		})
	})
}

func (p *Pane) headingPickerPopover() {
	headings := []struct {
		level    int
		label    string
		shortcut string
		icon     icons.Name
	}{
		{1, "Heading 1", "Ctrl+1", icons.H1},
		{2, "Heading 2", "Ctrl+2", icons.H2},
		{3, "Heading 3", "Ctrl+3", icons.H3},
		{4, "Heading 4", "", icons.H4},
		{5, "Heading 5", "", icons.H5},
		{6, "Heading 6", "", icons.H6},
	}
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(38),
		s.Left(8),
		s.Width(180),
		s.Padding(6),
		s.Radius(8),
		s.Background(s.Palette.Background),
		components.BorderAll(s.Palette.Border),
		s.Shadow(components.ModalShadow),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for _, h := range headings {
				lvl, label, sc, ic := h.level, h.label, h.shortcut, h.icon
				components.MenuRow(ic, label, sc, func() {
					p.InsertHeading(lvl)
					p.HeadingPicker.Set(false)
				})
			}
		})
	})
}

func (p *Pane) morePickerPopover() {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(38),
		s.Right(8),
		s.Width(200),
		s.Padding(6),
		s.Radius(8),
		s.Background(s.Palette.Background),
		components.BorderAll(s.Palette.Border),
		s.Shadow(components.ModalShadow),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			closeThen := func(fn func()) func() {
				return func() {
					p.MorePicker.Set(false)
					fn()
				}
			}
			components.MenuRow(icons.Highlight, "Highlight (<mark>)", "", closeThen(func() { p.WrapSelection("<mark>", "</mark>") }))
			components.MenuRow(icons.Sub, "Subscript (<sub>)", "", closeThen(func() { p.WrapSelection("<sub>", "</sub>") }))
			components.MenuRow(icons.Sup, "Superscript (<sup>)", "", closeThen(func() { p.WrapSelection("<sup>", "</sup>") }))
			components.MenuRow(icons.Keyboard, "Keyboard (<kbd>)", "", closeThen(func() { p.WrapSelection("<kbd>", "</kbd>") }))
			components.MenuSeparator()
			components.MenuRow(icons.Rule, "Horizontal Rule", "", closeThen(p.InsertHorizontalRule))
			components.MenuRow(icons.InlineMath, "Inline Math ($…$)", "", closeThen(p.InsertInlineMath))
			components.MenuRow(icons.Math, "Display Math ($$…$$)", "", closeThen(p.InsertDisplayMath))
			components.MenuRow(icons.Diagram, "Mermaid Diagram", "", closeThen(p.InsertMermaid))
		})
	})
}

func (p *Pane) tablePickerPopover() {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(38),
		s.Left(360),
		s.Padding(10),
		s.Radius(8),
		s.Background(s.Palette.Background),
		components.BorderAll(s.Palette.Border),
		s.Shadow(components.ModalShadow),
	).Children(func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text("Insert Table").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			for r := 2; r <= 5; r++ {
				rows := r
				ui.Row().Style(s.Gap(4)).Children(func() {
					for c := 2; c <= 5; c++ {
						cols := c
						ui.ButtonBase().Style(
							s.Width(40),
							s.Height(26),
							s.Radius(4),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Background(s.Palette.Surface),
							components.BorderAll(s.Palette.Border),
							s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
						).OnClick(func() {
							p.InsertTable(rows, cols)
							p.TablePicker.Set(false)
						}).Children(func() {
							ui.Text(fmt.Sprintf("%d×%d", rows, cols)).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
						})
					}
				})
			}
		})
	})
}

func (p *Pane) calloutPickerPopover() {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(38),
		s.Left(190),
		s.Width(170),
		s.Padding(6),
		s.Radius(8),
		s.Background(s.Palette.Background),
		components.BorderAll(s.Palette.Border),
		s.Shadow(components.ModalShadow),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for _, ck := range CalloutKinds {
				kind, label, ic := ck.Kind, ck.Label, ck.Icon
				components.MenuRow(ic, label, "", func() {
					p.InsertCallout(kind)
					p.CalloutPicker.Set(false)
				})
			}
		})
	})
}

func (p *Pane) findBar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(36),
		s.PaddingLeft(8),
		s.PaddingRight(8),
		s.Gap(6),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		components.BorderBottom(s.Palette.Border),
	).Children(func() {
		icons.View(icons.Search, 14, s.Palette.TextMuted)
		fi := ui.TextInput(p.FindQuery).Placeholder("Find…").Style(s.Width(170), s.Height(26))
		fi.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEscape {
				p.FindOpen.Set(false)
				return true
			}
			if ev.Key == ui.KeyEnter {
				if ev.Mods == ui.Shift {
					p.findPrev()
				} else {
					p.findNext()
				}
				return true
			}
			return false
		})

		// Match count
		ui.Text(func() string {
			q := p.FindQuery.Get()
			if q == "" {
				return ""
			}
			src := p.State.Buffer.String()
			hay := src
			ndl := q
			if !p.MatchCase.Get() {
				hay = strings.ToLower(src)
				ndl = strings.ToLower(q)
			}
			n := strings.Count(hay, ndl)
			if n == 0 {
				return "0 matches"
			}
			return fmt.Sprintf("%d", n)
		}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MinWidth(28))

		// Case-sensitive toggle
		ui.ButtonBase().Style(
			s.Width(26),
			s.Height(24),
			s.Radius(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Dynamic(func() s.Attr {
				if p.MatchCase.Get() {
					return s.Of(s.Background(s.Palette.SurfacePressed))
				}
				return s.Of()
			}),
		).Label("Match Case").Tooltip("Match Case").OnClick(func() {
			p.MatchCase.Set(!p.MatchCase.Peek())
		}).Children(func() {
			ui.Text("Aa").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		})

		components.SmallIconButton(icons.Back, "Find Previous", func() {
			p.findPrev()
		})
		components.SmallIconButton(icons.ChevronDown, "Find Next (Enter)", func() {
			p.findNext()
		})
		ri := ui.TextInput(p.ReplaceText).Placeholder("Replace…").Style(s.Width(150), s.Height(26))
		ri.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEscape {
				p.FindOpen.Set(false)
				return true
			}
			return false
		})
		ui.Button("Replace").Style(s.Height(24), s.PaddingLeft(8), s.PaddingRight(8)).OnClick(func() {
			p.replaceOne()
		})
		ui.Button("All").Style(s.Height(24), s.PaddingLeft(8), s.PaddingRight(8)).OnClick(func() {
			p.replaceAll()
		})
		ui.Box().Style(s.Grow(1))
		components.SmallIconButton(icons.Close, "Close Find (Esc)", func() {
			p.FindOpen.Set(false)
		})
	})
}

func (p *Pane) findNext() {
	q := p.FindQuery.Peek()
	if q == "" {
		return
	}
	src := p.State.Buffer.String()
	hay, ndl := src, q
	if !p.MatchCase.Peek() {
		hay = strings.ToLower(src)
		ndl = strings.ToLower(q)
	}
	cur := p.State.Selection().End()
	if cur < len(hay) {
		if idx := strings.Index(hay[cur:], ndl); idx >= 0 {
			start := cur + idx
			p.State.Select(start, start+len(q))
			p.State.ScrollTo(p.State.Buffer.Pos(start).Line)
			return
		}
	}
	if idx := strings.Index(hay, ndl); idx >= 0 {
		p.State.Select(idx, idx+len(q))
		p.State.ScrollTo(p.State.Buffer.Pos(idx).Line)
	}
}

func (p *Pane) findPrev() {
	q := p.FindQuery.Peek()
	if q == "" {
		return
	}
	src := p.State.Buffer.String()
	hay, ndl := src, q
	if !p.MatchCase.Peek() {
		hay = strings.ToLower(src)
		ndl = strings.ToLower(q)
	}
	cur := p.State.Selection().Start()
	if cur > 0 {
		if idx := strings.LastIndex(hay[:cur], ndl); idx >= 0 {
			p.State.Select(idx, idx+len(q))
			p.State.ScrollTo(p.State.Buffer.Pos(idx).Line)
			return
		}
	}
	if idx := strings.LastIndex(hay, ndl); idx >= 0 {
		p.State.Select(idx, idx+len(q))
		p.State.ScrollTo(p.State.Buffer.Pos(idx).Line)
	}
}

func (p *Pane) replaceOne() {
	q := p.FindQuery.Peek()
	if q == "" {
		return
	}
	sel := p.State.SelectedText()
	match := sel == q
	if !p.MatchCase.Peek() {
		match = strings.EqualFold(sel, q)
	}
	if match {
		p.State.Insert(p.ReplaceText.Peek())
	}
	p.findNext()
}

func (p *Pane) replaceAll() {
	q := p.FindQuery.Peek()
	if q == "" {
		return
	}
	rep := p.ReplaceText.Peek()
	src := p.State.Buffer.String()
	updated := strings.ReplaceAll(src, q, rep)
	if !p.MatchCase.Peek() {
		lowSrc := strings.ToLower(src)
		lowQ := strings.ToLower(q)
		var b strings.Builder
		pos := 0
		for {
			idx := strings.Index(lowSrc[pos:], lowQ)
			if idx < 0 {
				b.WriteString(src[pos:])
				break
			}
			b.WriteString(src[pos : pos+idx])
			b.WriteString(rep)
			pos += idx + len(q)
		}
		updated = b.String()
	}
	if updated != src {
		p.State.Buffer.Transact(func() {
			p.State.Buffer.NameStep("Replace All")
			p.State.Buffer.Edit(editor.Edit{Start: 0, End: len(src), Text: updated})
		})
	}
}

// ToggleFind toggles the Find & Replace bar.
func (p *Pane) ToggleFind() {
	open := !p.FindOpen.Peek()
	p.FindOpen.Set(open)
	if open {
		if sel := p.State.SelectedText(); sel != "" && !strings.Contains(sel, "\n") {
			p.FindQuery.Set(sel)
		}
	}
}

// VimModeText returns the active Vim mode label for the status bar.
func (p *Pane) VimModeText() string {
	if !p.Settings.EditorVimMode() {
		return ""
	}
	return string(p.VimState.Get())
}

// handleVimKey implements core opt-in Vim normal/insert/visual commands on editor.State.
func (p *Pane) handleVimKey(ev ui.KeyEvent) bool {
	if ev.Key == ui.KeyEscape {
		p.pendingOp = ""
		p.VimState.Set(VimNormal)
		return true
	}
	mode := p.VimState.Peek()
	if mode == VimInsert {
		return false
	}
	if ev.Mods != 0 && ev.Mods != ui.Shift {
		return false
	}

	pos := p.State.CursorPos()
	buf := p.State.Buffer

	switch ev.Key {
	case ui.KeyI:
		if p.pendingOp == "" {
			p.VimState.Set(VimInsert)
			return true
		}
	case ui.KeyA:
		if pos.Col < len(buf.Line(pos.Line)) {
			p.State.GoTo(editor.Pos{Line: pos.Line, Col: pos.Col + 1})
		}
		p.VimState.Set(VimInsert)
		return true
	case ui.KeyO:
		if ev.Mods == ui.Shift {
			off := buf.Offset(editor.Pos{Line: pos.Line, Col: 0})
			buf.Edit(editor.Edit{Start: off, End: off, Text: "\n"})
			p.State.GoTo(editor.Pos{Line: pos.Line, Col: 0})
		} else {
			lineLen := len(buf.Line(pos.Line))
			off := buf.Offset(editor.Pos{Line: pos.Line, Col: lineLen})
			buf.Edit(editor.Edit{Start: off, End: off, Text: "\n"})
			p.State.GoTo(editor.Pos{Line: pos.Line + 1, Col: 0})
		}
		p.VimState.Set(VimInsert)
		return true
	case ui.KeyH:
		if pos.Col > 0 {
			p.State.GoTo(editor.Pos{Line: pos.Line, Col: pos.Col - 1})
		}
		return true
	case ui.KeyL:
		if pos.Col < len(buf.Line(pos.Line)) {
			p.State.GoTo(editor.Pos{Line: pos.Line, Col: pos.Col + 1})
		}
		return true
	case ui.KeyJ:
		p.GoToLine(pos.Line + 1)
		return true
	case ui.KeyK:
		p.GoToLine(pos.Line - 1)
		return true
	case ui.Key0:
		p.State.GoTo(editor.Pos{Line: pos.Line, Col: 0})
		return true
	case ui.KeyG:
		if ev.Mods == ui.Shift {
			p.GoToLine(buf.LineCount() - 1)
			p.pendingOp = ""
			return true
		}
		if p.pendingOp == "g" {
			p.GoToLine(0)
			p.pendingOp = ""
			return true
		}
		p.pendingOp = "g"
		return true
	case ui.KeyD:
		if p.pendingOp == "d" {
			p.yankBuf = buf.Line(pos.Line) + "\n"
			start := buf.Offset(editor.Pos{Line: pos.Line, Col: 0})
			end := start + len(buf.Line(pos.Line))
			if pos.Line < buf.LineCount()-1 {
				end++
			}
			buf.Edit(editor.Edit{Start: start, End: end, Text: ""})
			p.pendingOp = ""
			return true
		}
		p.pendingOp = "d"
		return true
	case ui.KeyY:
		if p.pendingOp == "y" {
			p.yankBuf = buf.Line(pos.Line) + "\n"
			p.pendingOp = ""
			return true
		}
		p.pendingOp = "y"
		return true
	case ui.KeyP:
		if p.yankBuf != "" {
			lineLen := len(buf.Line(pos.Line))
			off := buf.Offset(editor.Pos{Line: pos.Line, Col: lineLen})
			buf.Edit(editor.Edit{Start: off, End: off, Text: "\n" + strings.TrimSuffix(p.yankBuf, "\n")})
			p.GoToLine(pos.Line + 1)
		}
		return true
	case ui.KeyX:
		off := buf.Offset(pos)
		if pos.Col < len(buf.Line(pos.Line)) {
			buf.Edit(editor.Edit{Start: off, End: off + 1, Text: ""})
		}
		return true
	case ui.KeyV:
		p.VimState.Set(VimVisual)
		return true
	case ui.KeyU:
		buf.Undo()
		return true
	}
	return false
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

var orderedPrefixRe = regexp.MustCompile(`^([ \t]*)(\d+)\.\s+`)

// ToggleOrderedList numbers selected lines sequentially (1., 2., 3., ...) per
// indentation level (preserving leading spaces/tabs), or removes ordered
// prefixes when all selected lines already start with one.
func (p *Pane) ToggleOrderedList() {
	st := p.State
	buf := st.Buffer
	sel := st.Selection()
	startOff, endOff := sel.Start(), sel.End()
	startLine := buf.Pos(startOff).Line
	endLine := buf.Pos(endOff).Line
	if endOff > startOff && buf.Pos(endOff).Col == 0 && endLine > startLine {
		endLine--
	}

	// Collect non-empty lines in range
	allOrdered := true
	hasContent := false
	for line := startLine; line <= endLine; line++ {
		text := buf.Line(line)
		if strings.TrimSpace(text) == "" {
			continue
		}
		hasContent = true
		if !orderedPrefixRe.MatchString(text) {
			allOrdered = false
			break
		}
	}

	if hasContent && allOrdered {
		buf.Transact(func() {
			buf.NameStep("Remove Ordered List")
			for line := endLine; line >= startLine; line-- {
				lineText := buf.Line(line)
				m := orderedPrefixRe.FindStringSubmatchIndex(lineText)
				if m != nil {
					indent := lineText[m[2]:m[3]]
					off := buf.Offset(editor.Pos{Line: line, Col: 0})
					buf.Edit(editor.Edit{Start: off, End: off + m[1], Text: indent})
				}
			}
		})
		return
	}

	// Track active counters by indentation width, seeded from lines above selection.
	counters := map[int]int{}
	for prev := startLine - 1; prev >= 0; prev-- {
		lineText := buf.Line(prev)
		if strings.TrimSpace(lineText) == "" {
			break
		}
		if m := orderedPrefixRe.FindStringSubmatch(lineText); m != nil {
			lvl := indentWidth(m[1])
			if _, seen := counters[lvl]; !seen {
				if n, err := strconv.Atoi(m[2]); err == nil && n > 0 {
					counters[lvl] = n
				}
			}
		}
	}

	// Precompute replacements forward so each indent level increments properly.
	type lineEdit struct {
		line   int
		endCol int
		text   string
	}
	var edits []lineEdit
	prevLvl := -1
	for line := startLine; line <= endLine; line++ {
		lineText := buf.Line(line)
		if strings.TrimSpace(lineText) == "" {
			continue
		}
		indent := leadingIndent(lineText)
		lvl := indentWidth(indent)
		if prevLvl >= 0 && lvl < prevLvl {
			// Reset deeper sub-list counters when returning to an outer level.
			for k := range counters {
				if k > lvl {
					delete(counters, k)
				}
			}
		}
		prevLvl = lvl
		counters[lvl]++
		prefix := indent + strconv.Itoa(counters[lvl]) + ". "
		if m := orderedPrefixRe.FindStringSubmatchIndex(lineText); m != nil {
			edits = append(edits, lineEdit{line: line, endCol: m[1], text: prefix})
		} else {
			edits = append(edits, lineEdit{line: line, endCol: len(indent), text: prefix})
		}
	}

	buf.Transact(func() {
		buf.NameStep("Ordered List")
		for i := len(edits) - 1; i >= 0; i-- {
			ed := edits[i]
			off := buf.Offset(editor.Pos{Line: ed.line, Col: 0})
			buf.Edit(editor.Edit{Start: off, End: off + ed.endCol, Text: ed.text})
		}
	})
}

func leadingIndent(line string) string {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return line[:i]
}

func indentWidth(indent string) int {
	w := 0
	for i := 0; i < len(indent); i++ {
		if indent[i] == '\t' {
			w += 2
		} else {
			w++
		}
	}
	return w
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
	trimmed := strings.TrimLeft(line, "#")
	trimmed = strings.TrimLeft(trimmed, " ")
	buf.Transact(func() {
		buf.NameStep("Heading")
		buf.Edit(editor.Edit{Start: off, End: off + len(line), Text: prefix + trimmed})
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

// InsertHorizontalRule inserts a thematic break.
func (p *Pane) InsertHorizontalRule() {
	p.State.Insert("\n---\n\n")
}

// InsertInlineMath wraps selection as inline LaTeX math.
func (p *Pane) InsertInlineMath() {
	text := p.State.SelectedText()
	if text == "" {
		text = "x^2"
	}
	p.State.Insert("$" + text + "$")
}

// InsertDisplayMath inserts a display LaTeX math block.
func (p *Pane) InsertDisplayMath() {
	text := p.State.SelectedText()
	if text == "" {
		text = `E = mc^2`
	}
	p.State.Insert("\n$$\n" + text + "\n$$\n")
}

// InsertMermaid inserts a starter Mermaid flowchart block.
func (p *Pane) InsertMermaid() {
	p.State.Insert("\n```mermaid\nflowchart LR\n  A[Start] --> B[End]\n```\n")
}

// InsertImage inserts a Markdown image reference.
func (p *Pane) InsertImage(path string) {
	if path == "" {
		path = "image.png"
	}
	p.State.Insert("![image](" + path + ")")
}

// InsertCallout inserts a GitHub-style alert callout block.
func (p *Pane) InsertCallout(kind string) {
	st := p.State
	text := st.SelectedText()
	if text == "" {
		text = "Write your note here."
	}
	lines := strings.Split(text, "\n")
	var b strings.Builder
	b.WriteString("> [!" + strings.ToUpper(kind) + "]\n")
	for _, l := range lines {
		b.WriteString("> " + l + "\n")
	}
	st.Insert(b.String())
}

// InsertTable inserts a Markdown table of the given rows and columns.
func (p *Pane) InsertTable(rows, cols int) {
	if rows < 2 {
		rows = 2
	}
	if cols < 2 {
		cols = 2
	}
	var b strings.Builder
	b.WriteString("|")
	for c := 1; c <= cols; c++ {
		fmt.Fprintf(&b, " Header %d |", c)
	}
	b.WriteString("\n|")
	for range cols {
		b.WriteString(" --- |")
	}
	for r := 1; r < rows; r++ {
		b.WriteString("\n|")
		for range cols {
			b.WriteString(" Cell |")
		}
	}
	b.WriteByte('\n')
	p.State.Insert(b.String())
}

// StatusText is a reactive status string for the status bar.
func (p *Pane) StatusText() string {
	st := p.State
	pos := st.CursorPos()
	return fmt.Sprintf("Ln %d, Col %d · %d lines", pos.Line+1, pos.Col+1, st.Buffer.LineCount())
}
