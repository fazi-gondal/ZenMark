// Package app wires ZenMark's lifecycle, windows, menus, shortcuts, watcher, and UI shell.
package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/document"
	"zenmark/internal/export"
	"zenmark/internal/files"
	"zenmark/internal/mathx"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	"zenmark/internal/theme"
	"zenmark/internal/ui/dialogs"
	"zenmark/internal/ui/home"
	"zenmark/internal/ui/shell"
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

	gen          *ui.Signal[int]
	themeKey     *ui.Signal[string]
	showHome     *ui.Signal[bool]
	menuOpen     *ui.Signal[bool]
	settingsOpen *ui.Signal[bool]
	settingsTab  *ui.Signal[string]
	tagOpen          *ui.Signal[bool]
	tagName          *ui.Signal[string]
	tagColor         *ui.Signal[string]
	closeConfirmOpen *ui.Signal[bool]
	closeConfirmIdx  int
}

// New constructs the app with restored session documents or opens the Home screen.
func New() *App {
	cfg := settings.Default()
	sess := session.New()
	_ = files.DefaultSaveDir()

	// Load custom MATH font if configured; otherwise embedded STIX Two Math stays active.
	if fp := cfg.GetMathFontPath(); fp != "" {
		_ = mathx.ConfigureFontFile(fp)
	}

	a := &App{
		Settings:     cfg,
		Session:      sess,
		Watcher:      files.NewWatcher(0),
		gen:          ui.NewSignal(0),
		themeKey:     ui.NewSignal(""),
		showHome:         ui.NewSignal(true),
		menuOpen:         ui.NewSignal(false),
		settingsOpen:     ui.NewSignal(false),
		settingsTab:      ui.NewSignal("appearance"),
		tagOpen:          ui.NewSignal(false),
		tagName:          ui.NewSignal(""),
		tagColor:         ui.NewSignal(session.TagColors[0]),
		closeConfirmOpen: ui.NewSignal(false),
		closeConfirmIdx:  -1,
	}

	a.Watcher.OnChange(func(path string) {
		doc := a.Session.Active()
		if doc == nil || doc.Path() != path {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		disk := string(data)
		if disk == doc.Text() {
			return
		}
		update := func() {
			if !doc.Modified() && a.Settings.GetAutoReload() {
				doc.ReplaceWithDisk(disk)
			} else {
				doc.SetExternalConflict(disk)
			}
			a.bump()
		}
		if a.Window != nil {
			a.Window.Update(update)
		} else {
			update()
		}
	})
	a.Watcher.Start()

	if cfg.RestoreSession {
		for _, path := range sess.RestorePaths() {
			doc, err := files.ReadPath(path)
			if err != nil {
				continue
			}
			sess.Open(doc)
			a.Watcher.Watch(path)
		}
	}
	if active := sess.Active(); active != nil {
		a.Doc = active
		a.WS = a.buildWorkspace(active)
	}
	return a
}

func (a *App) activeTheme() theme.Theme {
	switch a.Settings.Theme() {
	case settings.ThemeLight:
		return theme.Light()
	case settings.ThemeDark:
		return theme.Dark()
	case settings.ThemeCustom:
		return theme.Find(a.Settings.GetCustomThemeName(), a.systemIsDark())
	default:
		if a.systemIsDark() {
			return theme.Dark()
		}
		return theme.Light()
	}
}

func (a *App) systemIsDark() bool {
	if a.Window != nil {
		return mygo.Theme.IsDark()
	}
	return false
}

func (a *App) syncThemeKey() {
	th := a.activeTheme()
	a.themeKey.Set(fmt.Sprintf("%s|%v", th.Name, th.Dark))
}

func (a *App) buildWorkspace(doc *document.Document) *workspace.Workspace {
	ws := workspace.New(doc, a.Settings, a.Session, a.activeTheme())
	ws.OnOpenFile = func(path string) {
		a.OpenPath(path)
	}
	ws.OnOpenFolder = func() {
		a.OpenFolder(a.Window)
	}
	ws.OnRefresh = func() {
		a.bump()
	}
	ws.Editor.SetOnRefresh(func() {
		a.bump()
	})
	ws.Editor.SetOnPickImage(func() {
		a.PickAndInsertImage()
	})
	ws.Preview.OnOpenMD = func(path string) {
		a.OpenPath(path)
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
	a.showHome.Set(false)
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

func (a *App) titleBarActions() shell.TitleBarActions {
	return shell.TitleBarActions{
		OnToggleHome: func() {
			a.showHome.Set(!a.showHome.Peek())
			a.bump()
		},
		OnNewFile:    a.NewDocument,
		OnOpenFile:   func() { a.OpenDocument(a.Window) },
		OnOpenFolder: func() { a.OpenFolder(a.Window) },
		OnSave:       func() { a.SaveDocument(a.Window) },
		OnSaveAs:     func() { a.SaveDocumentAs(a.Window) },
		OnReload:     a.ReloadActive,
		OnExportHTML: func() { a.ExportHTML(a.Window) },
		OnExportPDF:  func() { a.ExportPDF(a.Window) },
		OnSelectTab: func(i int) {
			a.Session.SetActive(i)
			a.bindActive()
		},
		OnCloseTab: func(i int) {
			a.closeTabAt(i)
		},
		OnSetViewMode: func(m settings.ViewMode) {
			a.Settings.SetViewMode(m)
			a.showHome.Set(false)
			a.bump()
		},
		OnSwapPanes: func() {
			a.Settings.ToggleSwapPanes()
			a.bump()
		},
		OnToggleSync: func() {
			a.Settings.ToggleSyncScroll()
			a.bump()
		},
		OnToggleWidth: func() {
			a.Settings.ToggleFullWidth()
			a.bump()
		},
		OnToggleSidebar: func() {
			a.Settings.ToggleTOC()
			a.bump()
		},
		OnToggleFind: func() {
			if a.WS != nil && a.WS.Editor != nil {
				a.WS.Editor.ToggleFind()
			}
		},
		OnToggleZen: func() {
			a.Settings.ToggleZen()
			a.bump()
		},
		OnOpenSettings: func() {
			a.settingsOpen.Set(true)
		},
		OnCycleTheme: func() {
			next := settings.ThemeLight
			switch a.Settings.Theme() {
			case settings.ThemeSystem:
				next = settings.ThemeLight
			case settings.ThemeLight:
				next = settings.ThemeDark
			default:
				next = settings.ThemeSystem
			}
			a.Settings.SetThemeMode(next)
			if a.WS != nil {
				a.WS.ApplyTheme(a.activeTheme())
			}
			a.syncThemeKey()
			a.bump()
		},
		OnOpenTag: func() {
			if tag := a.Session.WindowTag(); tag != nil {
				a.tagName.Set(tag.Name)
				a.tagColor.Set(tag.Color)
			}
			a.tagOpen.Set(true)
		},
		OnExit: func() {
			if a.Window != nil {
				a.Window.Close()
			}
		},
	}
}

// View renders the entire ZenMark native MyGo window.
func (a *App) View() {
	// Register window-level shortcuts matching Markpad.
	ui.Shortcut(ui.Ctrl, ui.KeyN, func() { a.NewDocument() })
	ui.Shortcut(ui.Ctrl, ui.KeyO, func() { a.OpenDocument(a.Window) })
	ui.Shortcut(ui.Ctrl, ui.KeyS, func() { a.SaveDocument(a.Window) })
	ui.Shortcut(ui.Ctrl, ui.KeyF, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.ToggleFind()
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyB, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.WrapSelection("**", "**")
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyI, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.WrapSelection("*", "*")
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyE, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.WrapSelection("`", "`")
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyK, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.InsertLink()
		}
	})
	ui.Shortcut(ui.Ctrl, ui.Key0, func() {
		a.Settings.SetZoom(100)
		if a.WS != nil {
			a.WS.ApplyTheme(a.activeTheme())
		}
		a.bump()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyEqual, func() {
		a.Settings.SetZoom(a.Settings.GetZoomPercent() + 10)
		if a.WS != nil {
			a.WS.ApplyTheme(a.activeTheme())
		}
		a.bump()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyMinus, func() {
		a.Settings.SetZoom(a.Settings.GetZoomPercent() - 10)
		if a.WS != nil {
			a.WS.ApplyTheme(a.activeTheme())
		}
		a.bump()
	})
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyZ, func() {
		a.Settings.ToggleZen()
		a.bump()
	})
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyP, func() {
		a.Settings.TogglePreview()
		a.bump()
	})
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyO, func() {
		a.Settings.ToggleTOC()
		a.bump()
	})
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyS, func() { a.SaveDocumentAs(a.Window) })
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyE, func() { a.ExportPDF(a.Window) })
	ui.Shortcut(ui.Ctrl, ui.KeyW, func() {
		a.closeTabAt(a.Session.ActiveIndex())
	})
	ui.Shortcut(ui.Ctrl, ui.KeyComma, func() { a.settingsOpen.Set(true) })
	ui.Shortcut(ui.Ctrl, ui.Key1, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.InsertHeading(1)
		}
	})
	ui.Shortcut(ui.Ctrl, ui.Key2, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.InsertHeading(2)
		}
	})
	ui.Shortcut(ui.Ctrl, ui.Key3, func() {
		if a.WS != nil && a.WS.Editor != nil {
			a.WS.Editor.InsertHeading(3)
		}
	})
	ui.Shortcut(0, ui.KeyF5, func() { a.ReloadActive() })

	ui.DynamicOn(a.themeKey.Get, func(_ string) {
		th := a.activeTheme()
		ui.Themed(th.ToMyGoTheme()).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			act := a.titleBarActions()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.MinHeight(0),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Position(s.Relative),
				s.Background(s.Palette.Background),
			).Children(func() {
				// Top TitleBar — fixed height slot
				ui.Column().Style(s.Width(s.Fill), s.Shrink(0)).Children(func() {
					ui.Dynamic(func() {
						_ = a.gen.Get()
						if !a.Settings.IsZen() {
							shell.TitleBar(a.Session, a.Settings, a.showHome, a.menuOpen, act)
						}
					})
				})

				// Main workspace / HomePage — strictly bounded flex slot so inner
				// ScrollView and code editor scroll within the window height.
				ui.Column().Style(
					s.Grow(1),
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.MinHeight(0),
					s.MinWidth(0),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Dynamic(func() {
						_ = a.gen.Get()
						if a.showHome.Get() || a.Doc == nil {
							home.View(a.Session, home.Actions{
								OnOpenFile:   act.OnOpenFile,
								OnNewFile:    act.OnNewFile,
								OnOpenFolder: act.OnOpenFolder,
								OnOpenRecent: func(p string) { a.OpenPath(p) },
								OnRemoveRec: func(p string) {
									a.Session.RemoveRecent(p)
									a.bump()
								},
								OnOpenTag: func(tag session.PinnedTag) {
									a.Session.SetWindowTag(tag.Name, tag.Color)
									for _, p := range tag.Files {
										a.OpenPath(p)
									}
									a.bump()
								},
								OnUnpinTag: func(name string) {
									a.Session.UnpinTag(name)
									a.bump()
								},
								Version: "0.1.0",
							})
						} else {
							a.WS.View()
						}
					})
				})

				// Bottom StatusBar — fixed height slot
				ui.Column().Style(s.Width(s.Fill), s.Shrink(0)).Children(func() {
					ui.Dynamic(func() {
						_ = a.gen.Get()
						if !a.Settings.IsZen() {
							var cursorFn func() string
							var vimFn func() string
							if a.WS != nil && a.WS.Editor != nil {
								cursorFn = a.WS.Editor.StatusText
								vimFn = a.WS.Editor.VimModeText
							}
							shell.StatusBar(a.Doc, a.Settings, cursorFn, vimFn, func() {
								a.Settings.SetZoom(100)
								if a.WS != nil {
									a.WS.ApplyTheme(a.activeTheme())
								}
								a.bump()
							})
						}
					})
				})

				// Floating popovers & modals
				shell.AppMenuPopover(a.menuOpen, act)
				dialogs.SettingsModal(a.settingsOpen, a.settingsTab, a.gen, a.Settings, dialogs.SettingsActions{
					OnChanged: func() {
						if a.WS != nil {
							a.WS.Editor.ApplySettings(a.Settings)
							a.WS.ApplyTheme(a.activeTheme())
						}
						a.syncThemeKey()
						a.bump()
					},
					OnImportTheme: a.ImportTheme,
					OnPickMath:    a.PickMathFont,
				})
				dialogs.TagEditorModal(a.tagOpen, a.tagName, a.tagColor, a.Session, func() {
					a.bump()
				})
				dialogs.UnsavedChangesModal(
					a.closeConfirmOpen,
					func() string {
						tabs := a.Session.Tabs()
						if a.closeConfirmIdx >= 0 && a.closeConfirmIdx < len(tabs) && tabs[a.closeConfirmIdx].Doc != nil {
							return tabs[a.closeConfirmIdx].Doc.Title()
						}
						return "Untitled"
					},
					func() {
						idx := a.closeConfirmIdx
						a.closeConfirmOpen.Set(false)
						a.closeConfirmIdx = -1
						tabs := a.Session.Tabs()
						if idx < 0 || idx >= len(tabs) || tabs[idx].Doc == nil {
							return
						}
						target := tabs[idx].Doc
						w := a.Window
						go func() {
							path, err := files.Save(w, target)
							if err != nil {
								log.Printf("save before close: %v", err)
								return
							}
							if path == "" {
								return // user canceled Save dialog
							}
							a.runOnUI(w, func() {
								a.forceCloseTab(idx)
							})
						}()
					},
					func() {
						idx := a.closeConfirmIdx
						a.closeConfirmOpen.Set(false)
						a.closeConfirmIdx = -1
						a.forceCloseTab(idx)
					},
					func() {
						a.closeConfirmOpen.Set(false)
						a.closeConfirmIdx = -1
					},
				)
				ui.Dynamic(func() {
					_ = a.gen.Get()
					if a.Doc != nil {
						dialogs.DiffOverlay(
							a.Doc,
							func() {
								disk, _ := a.Doc.ExternalConflict()
								a.Doc.ReplaceWithDisk(disk)
								a.bump()
							},
							func() {
								a.Doc.ClearExternalConflict()
								a.bump()
							},
						)
					}
				})
			})
		})
	})
}

// OpenWindow creates the main ZenMark window.
func (a *App) OpenWindow() {
	// Native menu bar hidden in favor of the custom TitleBar menu.
	// a.installMenu()
	title := "ZenMark"
	if a.Doc != nil {
		title = a.Doc.WindowTitle()
	}
	a.Window = mygo.NewWindow(mygo.WindowOptions{
		Title:     title,
		Width:     1280,
		Height:    650,
		MinWidth:  740,
		MinHeight: 460,
		Content:   ui.View(a.View),
	})
	a.syncThemeKey()
}

func (a *App) installMenu() {
	recentItems := []*mygo.MenuItem{}
	for _, e := range a.Session.Recent() {
		entry := e
		recentItems = append(recentItems, &mygo.MenuItem{
			Label: entry.Title + " — " + entry.Path,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.OpenPath(entry.Path)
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
			{Label: "Open Folder…", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.OpenFolder(w) }},
			{Label: "Open Recent", Submenu: recentItems},
			mygo.Separator(),
			{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.SaveDocument(w) }},
			{Label: "Save As…", Accelerator: "CmdOrCtrl+Shift+S", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.SaveDocumentAs(w) }},
			{Label: "Reload from Disk", Accelerator: "F5", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.ReloadActive() }},
			{Label: "Close Tab", Accelerator: "CmdOrCtrl+W", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.closeTabAt(a.Session.ActiveIndex())
			}},
			mygo.Separator(),
			{Label: "Export HTML…", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.ExportHTML(w) }},
			{Label: "Export PDF…", Accelerator: "CmdOrCtrl+Shift+E", Click: func(_ *mygo.MenuItem, w *mygo.Window) { a.ExportPDF(w) }},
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
			{Label: "Toggle Sidebar", Accelerator: "CmdOrCtrl+Shift+O", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.ToggleTOC()
				a.bump()
			}},
			{Label: "Zen Mode", Accelerator: "CmdOrCtrl+Shift+Z", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.ToggleZen()
				a.bump()
			}},
			mygo.Separator(),
			{Label: "Zoom In", Accelerator: "CmdOrCtrl+=", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.SetZoom(a.Settings.GetZoomPercent() + 10)
				if a.WS != nil {
					a.WS.ApplyTheme(a.activeTheme())
				}
				a.bump()
			}},
			{Label: "Zoom Out", Accelerator: "CmdOrCtrl+-", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.SetZoom(a.Settings.GetZoomPercent() - 10)
				if a.WS != nil {
					a.WS.ApplyTheme(a.activeTheme())
				}
				a.bump()
			}},
			{Label: "Reset Zoom", Accelerator: "CmdOrCtrl+0", Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Settings.SetZoom(100)
				if a.WS != nil {
					a.WS.ApplyTheme(a.activeTheme())
				}
				a.bump()
			}},
		},
	}
	formatMenu := &mygo.MenuItem{
		Label: "Format",
		Submenu: []*mygo.MenuItem{
			{Label: "Bold", Accelerator: "CmdOrCtrl+B", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.WrapSelection("**", "**") }},
			{Label: "Italic", Accelerator: "CmdOrCtrl+I", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.WrapSelection("*", "*") }},
			{Label: "Strikethrough", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.WrapSelection("~~", "~~") }},
			{Label: "Inline Code", Accelerator: "CmdOrCtrl+E", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.WrapSelection("`", "`") }},
			mygo.Separator(),
			{Label: "Heading 1", Accelerator: "CmdOrCtrl+1", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(1) }},
			{Label: "Heading 2", Accelerator: "CmdOrCtrl+2", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(2) }},
			{Label: "Heading 3", Accelerator: "CmdOrCtrl+3", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertHeading(3) }},
			mygo.Separator(),
			{Label: "Bullet List", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("- ") }},
			{Label: "Task List", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("- [ ] ") }},
			{Label: "Quote", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.ToggleLinePrefix("> ") }},
			{Label: "Insert Callout", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertCallout("NOTE") }},
			mygo.Separator(),
			{Label: "Insert Link", Accelerator: "CmdOrCtrl+K", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertLink() }},
			{Label: "Code Block", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertCodeFence() }},
			{Label: "Insert Table", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertTable(3, 3) }},
			{Label: "Insert Image", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { a.WS.Editor.InsertImage("") }},
		},
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{fileMenu, editMenu, viewMenu, formatMenu}))
}

func (a *App) closeTabAt(i int) {
	tabs := a.Session.Tabs()
	if i < 0 || i >= len(tabs) {
		return
	}
	target := tabs[i].Doc
	if target != nil && target.Modified() {
		a.closeConfirmIdx = i
		a.closeConfirmOpen.Set(true)
		return
	}
	a.forceCloseTab(i)
}

func (a *App) forceCloseTab(i int) {
	tabs := a.Session.Tabs()
	if i < 0 || i >= len(tabs) {
		return
	}
	doc := a.Session.Close(i)
	if doc == nil {
		a.Doc = nil
		a.WS = nil
		a.showHome.Set(true)
		_ = a.Session.Save()
		a.bump()
		return
	}
	a.bindActive()
}

func (a *App) NewDocument() {
	doc := document.New("")
	a.Session.Open(doc)
	a.bindActive()
}

func (a *App) OpenPath(path string) {
	doc, err := files.ReadPath(path)
	if err != nil {
		log.Printf("open %s: %v", path, err)
		return
	}
	a.Session.Open(doc)
	a.bindActive()
}

func (a *App) runOnUI(w *mygo.Window, fn func()) {
	if w != nil {
		w.Update(fn)
		return
	}
	if a.Window != nil {
		a.Window.Update(fn)
		return
	}
	fn()
}

func (a *App) OpenDocument(w *mygo.Window) {
	go func() {
		doc, err := files.OpenDialog(w)
		if err != nil || doc == nil {
			if err != nil {
				log.Printf("open: %v", err)
			}
			return
		}
		a.runOnUI(w, func() {
			a.Session.Open(doc)
			a.bindActive()
		})
	}()
}

func (a *App) OpenFolder(w *mygo.Window) {
	go func() {
		dir, err := files.OpenFolderDialog(w)
		if err != nil || dir == "" {
			return
		}
		a.runOnUI(w, func() {
			a.Session.SetLastFolder(dir)
			a.Settings.SetSidebarTab("files")
			if !a.Settings.TOCVisible() {
				a.Settings.ToggleTOC()
			}
			a.bump()
		})
	}()
}

func (a *App) ReloadActive() {
	if a.Doc == nil || a.Doc.Path() == "" {
		return
	}
	data, err := os.ReadFile(a.Doc.Path())
	if err != nil {
		log.Printf("reload: %v", err)
		return
	}
	a.Doc.ReplaceWithDisk(string(data))
	a.bump()
}

func (a *App) SaveDocument(w *mygo.Window) {
	doc := a.Doc
	if doc == nil {
		return
	}
	go func() {
		path, err := files.Save(w, doc)
		if err != nil {
			log.Printf("save: %v", err)
			return
		}
		if path != "" {
			a.runOnUI(w, func() {
				a.Watcher.Watch(path)
				if a.Window != nil {
					a.Window.SetTitle(doc.WindowTitle())
				}
				_ = a.Session.Save()
				a.bump()
			})
		}
	}()
}

func (a *App) SaveDocumentAs(w *mygo.Window) {
	doc := a.Doc
	if doc == nil {
		return
	}
	go func() {
		path, err := files.SaveAs(w, doc)
		if err != nil {
			log.Printf("save as: %v", err)
			return
		}
		if path != "" {
			a.runOnUI(w, func() {
				a.Watcher.Watch(path)
				if a.Window != nil {
					a.Window.SetTitle(doc.WindowTitle())
				}
				_ = a.Session.Save()
				a.bump()
			})
		}
	}()
}

func (a *App) ExportHTML(w *mygo.Window) {
	doc := a.Doc
	if doc == nil {
		return
	}
	go func() {
		path, err := export.HTML(w, doc)
		if err != nil {
			log.Printf("export html: %v", err)
			return
		}
		if path != "" {
			fmt.Printf("exported HTML to %s\n", path)
		}
	}()
}

func (a *App) ExportPDF(w *mygo.Window) {
	if a.Doc == nil {
		return
	}
	export.PDFAsync(w, a.Doc, func(path string, err error) {
		if err != nil {
			log.Printf("export pdf: %v", err)
			return
		}
		if path != "" {
			fmt.Printf("exported PDF to %s\n", path)
		}
	})
}

func (a *App) ImportTheme() {
	w := a.Window
	go func() {
		path, err := files.OpenThemeDialog(w)
		if err != nil || path == "" {
			return
		}
		t, err := theme.LoadFile(path)
		if err != nil {
			log.Printf("import theme: %v", err)
			return
		}
		dst := filepath.Join(theme.Dir(), filepath.Base(path))
		if err := theme.SaveFile(dst, t); err != nil {
			log.Printf("save imported theme: %v", err)
			return
		}
		a.runOnUI(w, func() {
			a.Settings.SetCustomThemeName(t.Name)
			if a.WS != nil {
				a.WS.ApplyTheme(a.activeTheme())
			}
			a.bump()
		})
	}()
}

func (a *App) PickAndInsertImage() {
	w := a.Window
	doc := a.Doc
	if doc == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: w,
			Title:  "Select Image",
			Filters: []mygo.FileFilter{
				{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "gif", "svg", "webp"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		src := paths[0]
		data, err := os.ReadFile(src)
		if err != nil {
			log.Printf("read image: %v", err)
			return
		}
		rel, err := files.SavePastedImage(doc.Path(), data, filepath.Ext(src))
		if err != nil {
			log.Printf("save image: %v", err)
			return
		}
		a.runOnUI(w, func() {
			if a.WS != nil && a.WS.Editor != nil {
				a.WS.Editor.InsertImage(rel)
			}
		})
	}()
}

func (a *App) PickMathFont() {
	w := a.Window
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: w,
			Title:  "Select OpenType MATH Font",
			Filters: []mygo.FileFilter{
				{Name: "OpenType Fonts", Extensions: []string{"otf", "ttf", "ttc"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if err := mathx.ConfigureFontFile(paths[0]); err != nil {
			log.Printf("load math font: %v", err)
			return
		}
		a.runOnUI(w, func() {
			a.Settings.SetMathFontPath(paths[0])
			if a.WS != nil {
				a.WS.ApplyTheme(a.activeTheme())
			}
			a.bump()
		})
	}()
}
