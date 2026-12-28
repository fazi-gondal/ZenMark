// Package workspace composes Sidebar, Editor, and Preview inside MyGo's native
// resizable ui.SplitPercent with Edit / Split / Preview modes, pane swap, and Zen Mode.
package workspace

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/document"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	"zenmark/internal/theme"
	"zenmark/internal/ui/components"
	uieditor "zenmark/internal/ui/editor"
	"zenmark/internal/ui/icons"
	"zenmark/internal/ui/preview"
	"zenmark/internal/ui/shell"
)

// Workspace is the active editing & reading surface for one document.
type Workspace struct {
	Doc      *document.Document
	Settings *settings.Settings
	Session  *session.Session
	Theme    theme.Theme
	Editor   *uieditor.Pane
	Preview  *preview.Pane

	OnOpenFile   func(path string)
	OnOpenFolder func()
	OnRefresh    func()
	splitPct     *ui.Signal[float32]
}

// ratioToPercent converts a 0.0–1.0 ratio (or legacy 20–80 percent) to a valid 20–80 percent.
func ratioToPercent(r float32) float32 {
	if r <= 0 {
		return 50
	}
	if r <= 1.0 {
		r *= 100
	}
	if r < 20 {
		return 20
	}
	if r > 80 {
		return 80
	}
	return r
}

// New builds a workspace for the active doc.
func New(doc *document.Document, cfg *settings.Settings, sess *session.Session, th theme.Theme) *Workspace {
	ed := uieditor.NewPane(doc, cfg)
	pr := preview.NewPane(doc, cfg, th)
	return &Workspace{
		Doc:      doc,
		Settings: cfg,
		Session:  sess,
		Theme:    th,
		Editor:   ed,
		Preview:  pr,
		splitPct: ui.NewSignal(ratioToPercent(cfg.GetSplitRatio())),
	}
}

// ApplyTheme updates preview theme without recreating editor state.
func (w *Workspace) ApplyTheme(th theme.Theme) {
	w.Theme = th
	w.Preview = preview.NewPane(w.Doc, w.Settings, th)
	w.Preview.OnOpenMD = w.OnOpenFile
}

// View renders the sidebar + active mode panes + Zen exit pill.
func (w *Workspace) View() {
	// Persist split divider changes back to settings.
	ui.Watch(w.splitPct.Get, func(pct, _ float32) {
		w.Settings.SetSplitRatio(pct / 100.0)
	})

	// Synchronize preview scroll when document content or caret changes while sync scroll is enabled.
	if w.Editor != nil && w.Editor.State != nil && w.Doc != nil {
		ui.Watch(func() float64 {
			_ = w.Doc.TextReactive()
			if !w.Settings.SyncScrollEnabled() {
				return -1
			}
			return w.Editor.ScrollFraction()
		}, func(frac, prev float64) {
			if frac < 0 || frac == prev || w.Preview == nil {
				return
			}
			w.Preview.ScrollToFraction(frac)
		})
	}

	ui.Row().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinHeight(0),
		s.MinWidth(0),
		s.Overflow(s.Clip),
		s.Position(s.Relative),
	).Children(func() {
		// Collapsible left Sidebar (Outline / Folder Explorer)
		ui.Show(w.Settings.TOCVisible, func() {
			shell.Sidebar(
				w.Doc,
				w.Session,
				w.Settings,
				func(line int, slug string) {
					w.Editor.GoToLine(line)
					if w.Preview != nil && slug != "" {
						w.Preview.ScrollToAnchor(slug)
					}
				},
				w.OnOpenFile,
				w.OnOpenFolder,
				w.OnRefresh,
			)
		})

		// Main pane area — strictly constrained with MinHeight(0)/MinWidth(0) so
		// inner ScrollView containers scroll instead of expanding the window layout.
		ui.Column().Style(
			s.Grow(1),
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinHeight(0),
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.Position(s.Relative),
		).Children(func() {
			if w.Settings.IsZen() {
				w.Editor.View()
				// Floating Zen exit button
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(12),
					s.Right(12),
				).Children(func() {
					components.IconButton(icons.ZenExit, "Exit Zen Mode (Ctrl+Shift+Z)", nil, func() {
						w.Settings.ToggleZen()
						if w.OnRefresh != nil {
							w.OnRefresh()
						}
					})
				})
				return
			}

			mode := w.Settings.GetViewMode()
			switch mode {
			case settings.ViewEdit:
				w.Editor.View()
			case settings.ViewPreview:
				w.Preview.View()
			default:
				editorRight := w.Settings.GetSplitEditorSide() == "right"
				leftPane := func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
						w.Editor.View()
					})
				}
				rightPane := func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
						w.Preview.View()
					})
				}
				if editorRight {
					leftPane, rightPane = rightPane, leftPane
				}
				ui.SplitPercent(
					w.splitPct,
					leftPane,
					rightPane,
				).Reset(50).Limits(ui.SplitLimits{FirstMin: 220, SecondMin: 220}).Style(
					s.Grow(1),
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.MinHeight(0),
					s.MinWidth(0),
				)
			}
		})
	})
}
