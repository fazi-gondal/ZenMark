// Package workspace composes tabs, TOC, editor, preview, toolbar, and status bar.
package workspace

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/document"
	"zenmark/internal/markdown"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	uieditor "zenmark/internal/ui/editor"
	"zenmark/internal/ui/preview"
)

// Workspace is the main editing surface for the active document.
type Workspace struct {
	Doc      *document.Document
	Settings *settings.Settings
	Session  *session.Session
	Editor   *uieditor.Pane
	Preview  *preview.Pane

	// Callbacks wired by app for tab chrome.
	OnSelectTab func(index int)
	OnCloseTab  func(index int)
	OnNavigate  func(line int)
}

// New builds a workspace for the active doc.
func New(doc *document.Document, cfg *settings.Settings, sess *session.Session) *Workspace {
	return &Workspace{
		Doc:      doc,
		Settings: cfg,
		Session:  sess,
		Editor:   uieditor.NewPane(doc, cfg),
		Preview:  preview.NewPane(doc),
	}
}

// View draws the full workspace chrome.
func (w *Workspace) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		if !w.Settings.IsZen() {
			w.tabBar()
		}
		if w.Settings.ToolbarVisible() {
			w.toolbar()
		}
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			if w.Settings.TOCVisible() {
				w.tocPane()
			}
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(200)).Children(func() {
				w.Editor.View()
			})
			ui.Show(w.Settings.PreviewVisible, func() {
				ui.Column().Style(
					s.Width(1),
					s.Height(s.Fill),
					s.Background(s.Palette.Border),
				).Children(func() {})
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(200)).Children(func() {
					w.Preview.View()
				})
			})
		})
		if !w.Settings.IsZen() {
			w.statusBar()
		}
	})
}

func (w *Workspace) tabBar() {
	tabs := w.Session.Tabs()
	active := w.Session.ActiveIndex()
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(34),
		s.Gap(2),
		s.PaddingLeft(4),
		s.PaddingRight(4),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
	).Children(func() {
		for i, tab := range tabs {
			i, tab := i, tab
			label := tab.Doc.DisplayTitle()
			if len(label) > 24 {
				label = label[:22] + "…"
			}
			btn := ui.Button(label)
			if i == active {
				btn.Style(
					s.Height(28),
					s.PaddingLeft(10),
					s.PaddingRight(8),
					s.MinWidth(64),
					s.Background(s.Palette.Background),
					s.FontWeight(s.Bold),
				)
			} else {
				btn.Style(
					s.Height(28),
					s.PaddingLeft(10),
					s.PaddingRight(8),
					s.MinWidth(64),
				)
			}
			btn.OnClick(func() {
				if w.OnSelectTab != nil {
					w.OnSelectTab(i)
				}
			})
			ui.Button("×").Style(s.Width(28), s.Height(28)).OnClick(func() {
				if w.OnCloseTab != nil {
					w.OnCloseTab(i)
				}
			})
		}
		ui.Column().Style(s.Grow(1)).Children(func() {})
		if w.Settings.IsZen() {
			return
		}
		ui.Button("Zen").Style(s.Height(28), s.PaddingLeft(8), s.PaddingRight(8)).OnClick(func() {
			w.Settings.ToggleZen()
		})
	})
}

func (w *Workspace) tocPane() {
	ui.Column().Style(
		s.Width(200),
		s.Height(s.Fill),
		s.Padding(8),
		s.Background(s.Palette.Surface),
		s.MinWidth(140),
	).Children(func() {
		ui.Text("Outline").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.PaddingBottom(6))
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				// Reactive: re-read source as buffer version changes via Text()
				src := w.Doc.Text()
				heads := markdown.Headings(src)
				if len(heads) == 0 {
					ui.Text("No headings").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					return
				}
				for _, h := range heads {
					h := h
					pad := float32(4 + (h.Level-1)*10)
					label := strings.TrimSpace(h.Text)
					if label == "" {
						label = "(empty)"
					}
					ui.Button(label).Style(
						s.Width(s.Fill),
						s.PaddingLeft(pad),
						s.PaddingTop(4),
						s.PaddingBottom(4),
						s.FontSize(12),
						s.TextAlign(s.Start),
					).OnClick(func() {
						w.Editor.GoToLine(h.Line)
						if w.OnNavigate != nil {
							w.OnNavigate(h.Line)
						}
					})
				}
			})
		})
	})
}

func (w *Workspace) toolbar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(40),
		s.Padding(4),
		s.PaddingLeft(8),
		s.PaddingRight(8),
		s.Gap(4),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
	).Children(func() {
		toolBtn("B", "Bold", func() { w.Editor.WrapSelection("**", "**") })
		toolBtn("I", "Italic", func() { w.Editor.WrapSelection("*", "*") })
		toolBtn("S", "Strikethrough", func() { w.Editor.WrapSelection("~~", "~~") })
		toolBtn("Code", "Inline code", func() { w.Editor.WrapSelection("`", "`") })
		toolBtn("H1", "Heading 1", func() { w.Editor.InsertHeading(1) })
		toolBtn("H2", "Heading 2", func() { w.Editor.InsertHeading(2) })
		toolBtn("H3", "Heading 3", func() { w.Editor.InsertHeading(3) })
		toolBtn("List", "Bullet list", func() { w.Editor.ToggleLinePrefix("- ") })
		toolBtn("1.", "Numbered list", func() { w.Editor.ToggleLinePrefix("1. ") })
		toolBtn("Task", "Task list", func() { w.Editor.ToggleLinePrefix("- [ ] ") })
		toolBtn("Quote", "Quote", func() { w.Editor.ToggleLinePrefix("> ") })
		toolBtn("Link", "Link", func() { w.Editor.InsertLink() })
		toolBtn("Fence", "Code block", func() { w.Editor.InsertCodeFence() })
		toolBtn("Image", "Image", func() { w.Editor.InsertImage("") })
		ui.Column().Style(s.Grow(1)).Children(func() {})
		toolBtn("TOC", "Toggle outline", func() { w.Settings.ToggleTOC() })
		toolBtn("Preview", "Toggle preview", func() { w.Settings.TogglePreview() })
		toolBtn("A−", "Smaller text", func() {
			w.Settings.SetFontSize(w.Settings.EditorFontSize() - 1)
		})
		toolBtn("A+", "Larger text", func() {
			w.Settings.SetFontSize(w.Settings.EditorFontSize() + 1)
		})
	})
}

func toolBtn(label, tip string, fn func()) {
	ui.Button(label).Style(
		s.MinWidth(32),
		s.Height(28),
		s.Padding(4),
		s.PaddingLeft(8),
		s.PaddingRight(8),
	).Description(tip).OnClick(fn)
}

func (w *Workspace) statusBar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(26),
		s.PaddingLeft(12),
		s.PaddingRight(12),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
	).Children(func() {
		muted := s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text(func() string {
			if w.Doc.Modified() {
				return "Modified"
			}
			return "Saved"
		}).Style(muted)
		ui.Text(func() string { return w.Editor.StatusText() }).Style(muted)
		ui.Text(func() string {
			n := len(markdown.Headings(w.Doc.Text()))
			path := w.Doc.Path()
			if path == "" {
				path = "Untitled"
			}
			return fmt.Sprintf("%s · %d headings", path, n)
		}).Style(muted)
	})
}
