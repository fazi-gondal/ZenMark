// Package app wires ZenMark lifecycle, windows, menus, and services.
package app

import (
	"fmt"
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/document"
	"zenmark/internal/export"
	"zenmark/internal/files"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	"zenmark/internal/ui/workspace"
)

// App is the running ZenMark application state.
type App struct {
	Settings *settings.Settings
	Session  *session.Session
	Doc      *document.Document
	WS       *workspace.Workspace
	Window   *mygo.Window
	Watcher  *files.Watcher
	gen      *ui.Signal[int]
}

// New constructs the app with a welcome document (or restored session).
func New() *App {
	cfg := settings.Default()
	sess := session.New()
	a := &App{
		Settings: cfg,
		Session:  sess,
		gen:      ui.NewSignal(0),
		Watcher:  files.NewWatcher(0), // default 2s
	}
	a.Watcher.OnChange(func(path string) {
		// Reload only if active doc matches and is clean.
		doc := a.Session.Active()
		if doc == nil || doc.Path() != path || doc.Modified() {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		// Replace buffer text without leaving dirty if content matches intent.
		buf := doc.Buffer()
		buf.Reset(string(data))
		buf.MarkSaved()
		a.bump()
	})
	a.Watcher.Start()

	// Restore previous session paths, or open welcome.
	restored := false
	for _, path := range sess.RestorePaths() {
		doc, err := files.ReadPath(path)
		if err != nil {
			continue
		}
		sess.Open(doc)
		a.Watcher.Watch(path)
		restored = true
	}
	if !restored {
		doc := document.New("")
		sess.Open(doc)
	}
	a.Doc = sess.Active()
	a.WS = a.buildWorkspace(a.Doc)
	return a
}

func (a *App) buildWorkspace(doc *document.Document) *workspace.Workspace {
	ws := workspace.New(doc, a.Settings, a.Session)
	ws.OnSelectTab = func(i int) {
		a.Session.SetActive(i)
		a.bindActive()
	}
	ws.OnCloseTab = func(i int) {
		doc := a.Session.Close(i)
		if doc == nil {
			doc = document.New("")
			a.Session.Open(doc)
		}
		a.bindActive()
	}
	return ws
}

func (a *App) bindActive() {
	doc := a.Session.Active()
	if doc == nil {
		doc = document.New("")
		a.Session.Open(doc)
	}
	a.Doc = doc
	a.WS = a.buildWorkspace(doc)
	if a.Window != nil {
		a.Window.SetTitle(doc.WindowTitle())
	}
	if path := doc.Path(); path != "" {
		a.Watcher.Watch(path)
	}
	_ = a.Session.Save()
	a.bump()
}

func (a *App) bump() {
	a.gen.Update(func(n int) int { return n + 1 })
}

// View is the window content.
func (a *App) View() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Dynamic(func() {
			_ = a.gen.Get()
			a.WS.View()
		})
	})
}

// OpenWindow creates the main window and menu bar.
func (a *App) OpenWindow() {
	a.installMenu()
	a.Window = mygo.NewWindow(mygo.WindowOptions{
		Title:     a.Doc.WindowTitle(),
		Width:     1200,
		Height:    680,
		MinWidth:  720,
		MinHeight: 420,
		Content:   ui.View(a.View),
	})
}

func (a *App) installMenu() {
	recentItems := []*mygo.MenuItem{}
	for _, e := range a.Session.Recent() {
		e := e
		recentItems = append(recentItems, &mygo.MenuItem{
			Label: e.Title + " — " + e.Path,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				doc, err := files.ReadPath(e.Path)
				if err != nil {
					log.Printf("recent: %v", err)
					return
				}
				a.Session.Open(doc)
				a.bindActive()
			},
		})
	}
	if len(recentItems) == 0 {
		recentItems = []*mygo.MenuItem{{Label: "(empty)", Disabled: true}}
	}

	fileMenu := &mygo.MenuItem{
		Label: "File",
		Submenu: []*mygo.MenuItem{
			{Label: "New", Accelerator: "CmdOrCtrl+N", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.NewDocument() }},
			{Label: "Open…", Accelerator: "CmdOrCtrl+O", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.OpenDocument(w) }},
			{Label: "Open Recent", Submenu: recentItems},
			mygo.Separator(),
			{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.SaveDocument(w) }},
			{Label: "Save As…", Accelerator: "CmdOrCtrl+Shift+S", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.SaveDocumentAs(w) }},
			{Label: "Close Tab", Accelerator: "CmdOrCtrl+W", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				doc := a.Session.CloseActive()
				if doc == nil {
					doc = document.New("")
					a.Session.Open(doc)
				}
				a.bindActive()
			}},
			mygo.Separator(),
			{Label: "Export HTML…", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.ExportHTML(w) }},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		},
	}
	editMenu := &mygo.MenuItem{Role: mygo.RoleEditMenu}
	viewMenu := &mygo.MenuItem{
		Label: "View",
		Submenu: []*mygo.MenuItem{
			{Label: "Toggle Preview", Accelerator: "CmdOrCtrl+Shift+P", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.TogglePreview()
				a.bump()
			}},
			{Label: "Toggle Outline", Accelerator: "CmdOrCtrl+Shift+O", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.ToggleTOC()
				a.bump()
			}},
			{Label: "Zen Mode", Accelerator: "CmdOrCtrl+Shift+Z", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.ToggleZen()
				a.bump()
			}},
			mygo.Separator(),
			{Label: "Larger Text", Accelerator: "CmdOrCtrl+=", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.SetFontSize(a.Settings.EditorFontSize() + 1)
				a.bindActive()
			}},
			{Label: "Smaller Text", Accelerator: "CmdOrCtrl+-", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.SetFontSize(a.Settings.EditorFontSize() - 1)
				a.bindActive()
			}},
		},
	}
	formatMenu := &mygo.MenuItem{
		Label: "Format",
		Submenu: []*mygo.MenuItem{
			{Label: "Bold", Accelerator: "CmdOrCtrl+B", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.WS.Editor.WrapSelection("**", "**")
			}},
			{Label: "Italic", Accelerator: "CmdOrCtrl+I", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.WS.Editor.WrapSelection("*", "*")
			}},
			{Label: "Inline Code", Accelerator: "CmdOrCtrl+E", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.WS.Editor.WrapSelection("`", "`")
			}},
			mygo.Separator(),
			{Label: "Heading 1", Accelerator: "CmdOrCtrl+1", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(1) }},
			{Label: "Heading 2", Accelerator: "CmdOrCtrl+2", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(2) }},
			{Label: "Heading 3", Accelerator: "CmdOrCtrl+3", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(3) }},
			mygo.Separator(),
			{Label: "Bullet List", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("- ") }},
			{Label: "Task List", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("- [ ] ") }},
			{Label: "Quote", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("> ") }},
			mygo.Separator(),
			{Label: "Insert Link", Accelerator: "CmdOrCtrl+K", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertLink() }},
			{Label: "Code Block", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertCodeFence() }},
			{Label: "Insert Image", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertImage("") }},
		},
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{fileMenu, editMenu, viewMenu, formatMenu}))
}

func (a *App) NewDocument() {
	doc := document.New("")
	a.Session.Open(doc)
	a.bindActive()
}

func (a *App) OpenDocument(w *mygo.Window) {
	doc, err := files.OpenDialog(w)
	if err != nil {
		log.Printf("open: %v", err)
		return
	}
	if doc == nil {
		return
	}
	a.Session.Open(doc)
	a.bindActive()
}

func (a *App) SaveDocument(w *mygo.Window) {
	path, err := files.Save(w, a.Doc)
	if err != nil {
		log.Printf("save: %v", err)
		return
	}
	if path != "" {
		a.Watcher.Watch(path)
		if a.Window != nil {
			a.Window.SetTitle(a.Doc.WindowTitle())
		}
		_ = a.Session.Save()
		a.bump()
	}
}

func (a *App) SaveDocumentAs(w *mygo.Window) {
	path, err := files.SaveAs(w, a.Doc)
	if err != nil {
		log.Printf("save as: %v", err)
		return
	}
	if path != "" {
		a.Watcher.Watch(path)
		if a.Window != nil {
			a.Window.SetTitle(a.Doc.WindowTitle())
		}
		_ = a.Session.Save()
		a.bump()
	}
}

func (a *App) ExportHTML(w *mygo.Window) {
	path, err := export.HTML(w, a.Doc)
	if err != nil {
		log.Printf("export: %v", err)
		return
	}
	if path != "" {
		fmt.Printf("exported HTML to %s\n", path)
	}
}
