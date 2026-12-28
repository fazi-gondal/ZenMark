// Package shell owns the Markpad-style titlebar, tab strip, sidebar chrome, and status bar.
package shell

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/document"
	"zenmark/internal/files"
	"zenmark/internal/markdown"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	"zenmark/internal/ui/components"
	"zenmark/internal/ui/icons"
)

// TitleBarActions connects titlebar controls to app logic.
type TitleBarActions struct {
	OnToggleHome    func()
	OnNewFile       func()
	OnOpenFile      func()
	OnOpenFolder    func()
	OnSave          func()
	OnSaveAs        func()
	OnReload        func()
	OnExportHTML    func()
	OnExportPDF     func()
	OnSelectTab     func(index int)
	OnCloseTab      func(index int)
	OnSetViewMode   func(mode settings.ViewMode)
	OnSwapPanes     func()
	OnToggleSync    func()
	OnToggleWidth   func()
	OnToggleSidebar func()
	OnToggleFind    func()
	OnToggleZen     func()
	OnOpenSettings  func()
	OnCycleTheme    func()
	OnOpenTag       func()
	OnExit          func()
}

// TitleBar renders Markpad's crisp custom top bar with tabs and view-mode switcher.
func TitleBar(
	sess *session.Session,
	cfg *settings.Settings,
	showHome *ui.Signal[bool],
	menuOpen *ui.Signal[bool],
	act TitleBarActions,
) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(38),
		s.PaddingLeft(6),
		s.PaddingRight(6),
		s.Gap(4),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		components.BorderBottom(s.Palette.Border),
	).Children(func() {
		// Left: App menu + Home toggle + Sidebar toggle
		components.IconButton(icons.MoreVertical, "Menu", menuOpen.Get, func() {
			menuOpen.Set(!menuOpen.Peek())
		})
		components.IconButton(icons.Home, "Home", showHome.Get, act.OnToggleHome)
		components.IconButton(icons.Sidebar, "Toggle Sidebar (Outline / Files)", cfg.TOCVisible, act.OnToggleSidebar)

		// Window tag chip if set
		if tag := sess.WindowTag(); tag != nil {
			ui.ButtonBase().Style(
				s.Height(24),
				s.PaddingLeft(8),
				s.PaddingRight(8),
				s.Radius(12),
				s.Background(s.Palette.Background),
				components.BorderAll(s.Palette.Border),
			).OnClick(act.OnOpenTag).Children(func() {
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					components.ColorDot(tag.Color, 8)
					ui.Text(tag.Name).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				})
			})
		}

		components.ToolbarDivider()

		// Center: Tabs
		tabs := sess.Tabs()
		activeIdx := sess.ActiveIndex()
		paths := make([]string, 0, len(tabs))
		for _, t := range tabs {
			if p := t.Doc.Path(); p != "" {
				paths = append(paths, p)
			}
		}
		suffixes := session.DuplicateSuffixes(paths)

		ui.Row().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
			s.Gap(2),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			for i, tab := range tabs {
				idx := i
				isActive := !showHome.Peek() && idx == activeIdx
				label := tab.Doc.Title()
				if suf := suffixes[tab.Doc.Path()]; suf != "" {
					label = label + " — " + suf
				}
				if len(label) > 28 {
					label = label[:26] + "…"
				}
				tabBg := s.Transparent
				weight := s.Regular
				if isActive {
					tabBg = s.Palette.Background
					weight = s.Medium
				}
				ui.Row().Style(
					s.Height(28),
					s.PaddingLeft(10),
					s.PaddingRight(4),
					s.Gap(6),
					s.Radius(6),
					s.Align(s.Center),
					s.Background(tabBg),
					s.When(isActive, components.BorderAll(s.Palette.Border)),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
					ui.ButtonBase().Style(
						s.Height(s.Fill),
						s.Background(s.Transparent),
						s.Align(s.Center),
					).OnClick(func() {
						if act.OnSelectTab != nil {
							act.OnSelectTab(idx)
						}
					}).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							icons.View(icons.FileText, 13, s.Palette.TextMuted)
							ui.Text(label).Style(s.FontSize(12), s.FontWeight(weight), s.TextColor(s.Palette.Text))
							if tab.Doc.Modified() {
								components.ColorDot("#0969da", 6)
							}
						})
					})
					components.SmallIconButton(icons.Close, "Close tab", func() {
						if act.OnCloseTab != nil {
							act.OnCloseTab(idx)
						}
					})
				})
			}
			components.SmallIconButton(icons.Plus, "New file (Ctrl+N)", act.OnNewFile)
		})

		// Right: View Mode Segmented Control (Edit / Split / Preview)
		mode := cfg.GetViewMode()
		ui.Row().Style(
			s.Gap(1),
			s.Padding(2),
			s.Radius(6),
			s.Background(s.Palette.Background),
			components.BorderAll(s.Palette.Border),
		).Children(func() {
			viewModeBtn := func(m settings.ViewMode, icon icons.Name, tip string) {
				active := func() bool { return cfg.GetViewMode() == m }
				_ = mode
				ui.ButtonBase().Style(
					s.Width(26),
					s.Height(22),
					s.Radius(4),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(s.Transparent),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Dynamic(func() s.Attr {
						if active() {
							return s.Of(s.Background(s.Palette.SurfacePressed))
						}
						return s.Of()
					}),
				).Label(tip).Tooltip(tip).OnClick(func() {
					if act.OnSetViewMode != nil {
						act.OnSetViewMode(m)
					}
				}).Children(func() {
					icons.View(icon, 14, s.Palette.Text)
				})
			}
			if cfg.GetSplitEditorSide() == "right" {
				viewModeBtn(settings.ViewPreview, icons.LayoutPreview, "Preview only")
				viewModeBtn(settings.ViewSplit, icons.LayoutSplit, "Split view")
				viewModeBtn(settings.ViewEdit, icons.LayoutEdit, "Editor only")
			} else {
				viewModeBtn(settings.ViewEdit, icons.LayoutEdit, "Editor only")
				viewModeBtn(settings.ViewSplit, icons.LayoutSplit, "Split view")
				viewModeBtn(settings.ViewPreview, icons.LayoutPreview, "Preview only")
			}
		})

		components.IconButton(icons.Swap, "Swap Editor & Preview Panes", nil, act.OnSwapPanes)
		components.IconButton(icons.LinkScroll, "Toggle Synchronized Scrolling", cfg.SyncScrollEnabled, act.OnToggleSync)
		components.IconButton(icons.FullWidth, "Toggle Full-Width Preview", cfg.GetFullWidthPreview, act.OnToggleWidth)
		components.IconButton(icons.Search, "Find (Ctrl+F)", nil, act.OnToggleFind)
		components.IconButton(icons.Zen, "Zen Mode (Ctrl+Shift+Z)", cfg.IsZen, act.OnToggleZen)
		components.IconButton(icons.Sun, "Cycle Theme (System / Light / Dark)", nil, act.OnCycleTheme)
		components.IconButton(icons.Settings, "Settings", nil, act.OnOpenSettings)
	})
}

// AppMenuPopover renders the dropdown attached to the titlebar menu button.
func AppMenuPopover(open *ui.Signal[bool], act TitleBarActions) {
	ui.Show(open.Get, func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(40),
			s.Left(8),
			s.Width(230),
			s.Padding(6),
			s.Radius(8),
			s.Background(s.Palette.Background),
			components.BorderAll(s.Palette.Border),
			s.Shadow(components.ModalShadow),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
				closeThen := func(fn func()) func() {
					return func() {
						open.Set(false)
						if fn != nil {
							fn()
						}
					}
				}
				components.MenuRow(icons.Home, "Home", "", closeThen(act.OnToggleHome))
				components.MenuRow(icons.FilePlus, "New File", "Ctrl+N", closeThen(act.OnNewFile))
				components.MenuRow(icons.FolderOpen, "Open File…", "Ctrl+O", closeThen(act.OnOpenFile))
				components.MenuRow(icons.Folder, "Open Folder…", "", closeThen(act.OnOpenFolder))
				components.MenuSeparator()
				components.MenuRow(icons.Save, "Save", "Ctrl+S", closeThen(act.OnSave))
				components.MenuRow(icons.Save, "Save As…", "Ctrl+Shift+S", closeThen(act.OnSaveAs))
				components.MenuRow(icons.Refresh, "Reload from Disk", "F5", closeThen(act.OnReload))
				components.MenuSeparator()
				components.MenuRow(icons.ExportHTML, "Export HTML…", "", closeThen(act.OnExportHTML))
				components.MenuRow(icons.ExportPDF, "Export PDF…", "Ctrl+Shift+E", closeThen(act.OnExportPDF))
				components.MenuSeparator()
				components.MenuRow(icons.Tag, "Set Window Tag…", "", closeThen(act.OnOpenTag))
				components.MenuRow(icons.Settings, "Settings…", "Ctrl+,", closeThen(act.OnOpenSettings))
				components.MenuSeparator()
				components.MenuRow(icons.Exit, "Exit", "", closeThen(act.OnExit))
			})
		})
	})
}

// Sidebar renders the collapsible left Outline (TOC) and Folder Explorer panel.
func Sidebar(
	doc *document.Document,
	sess *session.Session,
	cfg *settings.Settings,
	onJumpHeading func(line int, slug string),
	onOpenFile func(path string),
	onOpenFolder func(),
	onRefresh func(),
) {
	activeTab := cfg.GetSidebarTab()
	ui.Column().Style(
		s.Width(240),
		s.MinWidth(170),
		s.Height(s.Fill),
		s.Background(s.Palette.Surface),
		components.BorderRight(s.Palette.Border),
	).Children(func() {
		// Sidebar tab switcher
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(34),
			s.PaddingLeft(6),
			s.PaddingRight(6),
			s.Gap(4),
			s.Align(s.Center),
			components.BorderBottom(s.Palette.Border),
		).Children(func() {
			tabBtn := func(id, label string, ic icons.Name) {
				isAct := activeTab == id
				ui.ButtonBase().Style(
					s.Grow(1),
					s.Height(24),
					s.Radius(5),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.When(isAct, s.Background(s.Palette.Background)),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).OnClick(func() {
					cfg.SetSidebarTab(id)
					if onRefresh != nil {
						onRefresh()
					}
				}).Children(func() {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						icons.View(ic, 13, s.Palette.Text)
						ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
					})
				})
			}
			tabBtn("outline", "Outline", icons.ListTree)
			tabBtn("files", "Files", icons.Folder)
		})

		if activeTab == "files" {
			folderView(sess, onOpenFile, onOpenFolder)
			return
		}
		outlineView(doc, onJumpHeading)
	})
}

func outlineView(doc *document.Document, onJumpHeading func(line int, slug string)) {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(2)).Children(func() {
				if doc == nil {
					return
				}
				heads := markdown.Headings(doc.TextReactive())
				if len(heads) == 0 {
					ui.Text("No headings in this document.").Style(
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
						s.Padding(8),
					)
					return
				}
				for _, h := range heads {
					heading := h
					pad := float32(6 + (heading.Level-1)*12)
					weight := s.Regular
					if heading.Level <= 2 {
						weight = s.Medium
					}
					label := strings.TrimSpace(heading.Text)
					if label == "" {
						label = "(empty)"
					}
					ui.ButtonBase().Style(
						s.Width(s.Fill),
						s.Height(26),
						s.PaddingLeft(pad),
						s.PaddingRight(8),
						s.Radius(5),
						s.Background(s.Transparent),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).OnClick(func() {
						if onJumpHeading != nil {
							onJumpHeading(heading.Line, heading.Slug)
						}
					}).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Text(fmt.Sprintf("H%d", heading.Level)).Style(
								s.FontSize(10),
								s.TextColor(s.Palette.TextMuted),
							)
							ui.Text(label).Style(
								s.FontSize(12),
								s.FontWeight(weight),
								s.TextColor(s.Palette.Text),
							)
						})
					})
				}
			})
		})
	})
}

func folderView(sess *session.Session, onOpenFile func(path string), onOpenFolder func()) {
	folder := sess.LastFolder()
	if folder == "" {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10), s.Align(s.Center)).Children(func() {
			icons.View(icons.FolderOpen, 24, s.Palette.TextMuted)
			ui.Text("No folder open").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			components.SecondaryButton(icons.Folder, "Open Folder", onOpenFolder)
		})
		return
	}
	entries, err := files.ListDir(folder)
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(28),
			s.PaddingLeft(10),
			s.PaddingRight(6),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Text(strings.ToUpper(filepath.Base(folder))).Style(
				s.FontSize(10),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.TextMuted),
			)
			components.SmallIconButton(icons.FolderOpen, "Change folder", onOpenFolder)
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(1)).Children(func() {
				if err != nil {
					ui.Text("Cannot read folder").Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					return
				}
				renderDirEntries(entries, 0, onOpenFile)
			})
		})
	})
}

func renderDirEntries(entries []files.DirEntry, depth int, onOpenFile func(path string)) {
	for _, entry := range entries {
		e := entry
		pad := float32(6 + depth*12)
		if e.IsDir {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(24),
				s.PaddingLeft(pad),
				s.Gap(6),
				s.Align(s.Center),
			).Children(func() {
				icons.View(icons.Folder, 13, s.Palette.TextMuted)
				ui.Text(e.Name).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			})
			if depth < 2 {
				if sub, err := files.ListDir(e.Path); err == nil {
					renderDirEntries(sub, depth+1, onOpenFile)
				}
			}
			continue
		}
		ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(24),
			s.PaddingLeft(pad),
			s.PaddingRight(8),
			s.Radius(4),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).OnClick(func() {
			if onOpenFile != nil {
				onOpenFile(e.Path)
			}
		}).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				ic := icons.FileText
				ext := strings.ToLower(filepath.Ext(e.Name))
				if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif" || ext == ".svg" || ext == ".webp" {
					ic = icons.Image
				}
				icons.View(ic, 13, s.Palette.TextMuted)
				ui.Text(e.Name).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
			})
		})
	}
}

// StatusBar renders Markpad's crisp bottom status bar with counts, cursor, Vim mode, and zoom.
func StatusBar(
	doc *document.Document,
	cfg *settings.Settings,
	cursorText func() string,
	vimMode func() string,
	onResetZoom func(),
) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(24),
		s.PaddingLeft(12),
		s.PaddingRight(12),
		s.Gap(14),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		components.BorderTop(s.Palette.Border),
	).Children(func() {
		muted := s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		// Left cluster: saved indicator + cursor + Vim badge
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if doc == nil {
					return "Ready"
				}
				if doc.ModifiedReactive() {
					return "Modified"
				}
				return "Saved"
			}).Style(muted)
			ui.Show(func() bool { return cfg.EditorVimMode() && vimMode != nil && vimMode() != "" }, func() {
				components.Badge(vimMode, s.Palette.AccentText, s.Palette.Accent)
			})
			if cursorText != nil {
				ui.Text(cursorText).Style(muted)
			}
		})

		// Right cluster: word/char counts + zoom reset
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if doc == nil {
					return ""
				}
				c := markdown.Count(doc.TextReactive())
				return fmt.Sprintf("%d words · %d chars · %d min read", c.Words, c.Characters, c.ReadMins)
			}).Style(muted)
			ui.Show(func() bool { return cfg.GetZoomPercent() != 100 }, func() {
				ui.ButtonBase().Style(
					s.Background(s.Transparent),
					s.PaddingLeft(4),
					s.PaddingRight(4),
					s.Radius(3),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label("Reset zoom (Ctrl+0)").Tooltip("Reset zoom (Ctrl+0)").OnClick(onResetZoom).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%.0f%%", cfg.GetZoomPercent())
					}).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
				})
			})
		})
	})
}
