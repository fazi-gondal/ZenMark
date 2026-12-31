// Package dialogs provides ZenMark's Settings modal, Window Tag editor, and
// External Conflict DiffOverlay built on MyGo native controls.
package dialogs

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"zenmark/internal/document"
	"zenmark/internal/session"
	"zenmark/internal/settings"
	"zenmark/internal/theme"
	"zenmark/internal/ui/components"
	"zenmark/internal/ui/icons"
)

// SettingsActions connect Settings modal controls back to the app.
type SettingsActions struct {
	OnClose       func()
	OnChanged     func()
	OnImportTheme func()
	OnPickMath    func()
}

// SettingsModal renders Markpad-style categorized preferences.
func SettingsModal(
	open *ui.Signal[bool],
	activeTab *ui.Signal[string],
	rev *ui.Signal[int],
	cfg *settings.Settings,
	act SettingsActions,
) {
	ui.Show(open.Get, func() {
		components.ModalFrame("Settings", 680, func() {
			open.Set(false)
			if act.OnClose != nil {
				act.OnClose()
			}
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(460)).Children(func() {
				// Left category nav
				ui.Column().Style(
					s.Width(170),
					s.Height(s.Fill),
					s.Padding(10),
					s.Gap(2),
					s.Background(s.Palette.Surface),
					components.BorderRight(s.Palette.Border),
				).Children(func() {
					navItem := func(id, label string, ic icons.Name) {
						ui.ButtonBase().Style(
							s.Width(s.Fill),
							s.Height(32),
							s.PaddingLeft(10),
							s.PaddingRight(10),
							s.Radius(6),
							s.Background(s.Transparent),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.Dynamic(func() s.Attr {
								if activeTab.Get() == id {
									return s.Of(s.Background(s.Palette.Background), components.BorderAll(s.Palette.Border))
								}
								return s.Of()
							}),
						).OnClick(func() {
							activeTab.Set(id)
						}).Children(func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
								icons.View(ic, 14, s.Palette.TextMuted)
								ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
							})
						})
					}
					navItem("appearance", "Appearance", icons.Palette)
					navItem("editor", "Editor", icons.LayoutEdit)
					navItem("preview", "Preview & Math", icons.Sparkles)
					navItem("about", "About", icons.Info)
				})

				// Right content pane — wrapped in ui.Dynamic on rev so toggles & steppers flip immediately.
				ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
					ui.Dynamic(func() {
						if rev != nil {
							_ = rev.Get()
						}
						ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
							changed := func() {
								if act.OnChanged != nil {
									act.OnChanged()
								}
							}
							ui.Show(func() bool { return activeTab.Get() == "appearance" }, func() {
								sectionTitle("Theme")
								ui.Row().Style(s.Gap(8)).Children(func() {
									themeChoice := func(m settings.ThemeMode, label string, ic icons.Name) {
										ui.ButtonBase().Style(
											s.Height(32),
											s.PaddingLeft(12),
											s.PaddingRight(12),
											s.Radius(6),
											components.BorderAll(s.Palette.Border),
											s.Background(s.Palette.Surface),
											s.When(cfg.Theme() == m, s.Background(s.Palette.SurfacePressed)),
											s.Hover(s.Background(s.Palette.SurfaceHover)),
										).OnClick(func() {
											cfg.SetThemeMode(m)
											changed()
										}).Children(func() {
											ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
												icons.View(ic, 14, s.Palette.Text)
												ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
											})
										})
									}
									themeChoice(settings.ThemeSystem, "System", icons.Monitor)
									themeChoice(settings.ThemeLight, "Light", icons.Sun)
									themeChoice(settings.ThemeDark, "Dark", icons.Moon)
								})
								components.SecondaryButton(icons.Palette, "Import VS Code Theme (.json)…", act.OnImportTheme)

								userThemes := theme.ListUser()
								if len(userThemes) > 0 {
									sectionTitle("Imported Themes")
									ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
										for _, ut := range userThemes {
											name := ut.Name
											ui.Button(name).Style(s.Height(28), s.PaddingLeft(10), s.PaddingRight(10)).OnClick(func() {
												cfg.SetCustomThemeName(name)
												changed()
											})
										}
									})
								}

								sectionTitle("Layout")
								toggleRow("Show editor toolbar", "Display the formatting toolbar above the source editor", cfg.ToolbarVisible(), func() {
									cfg.ToggleToolbar()
									changed()
								})
								toggleRow("Full-width preview", "Stretch rendered Markdown across the full pane width", cfg.GetFullWidthPreview(), func() {
									cfg.ToggleFullWidth()
									changed()
								})
								toggleRow("Swap split panes", "Place the source editor on the right side in Split View", cfg.GetSplitEditorSide() == "right", func() {
									cfg.ToggleSwapPanes()
									changed()
								})
								toggleRow("Alternating table rows", "Subtle zebra striping on GFM tables", cfg.GetAlternatingTableRows(), func() {
									cfg.SetAlternatingTableRows(!cfg.GetAlternatingTableRows())
									changed()
								})
							})

							ui.Show(func() bool { return activeTab.Get() == "editor" }, func() {
								sectionTitle("Typography")
								stepperRow("Font size", fmt.Sprintf("%.0f px", cfg.EditorFontSize()),
									func() { cfg.SetFontSize(cfg.EditorFontSize() - 1); changed() },
									func() { cfg.SetFontSize(cfg.EditorFontSize() + 1); changed() },
								)
								stepperRow("Line height", fmt.Sprintf("%.2f", cfg.EditorLineHeight()),
									func() { cfg.SetLineHeight(cfg.EditorLineHeight() - 0.05); changed() },
									func() { cfg.SetLineHeight(cfg.EditorLineHeight() + 0.05); changed() },
								)

								sectionTitle("Behavior")
								toggleRow("Soft wrap", "Wrap long lines inside the source editor", cfg.EditorSoftWrap(), func() {
									cfg.SetSoftWrap(!cfg.EditorSoftWrap())
									changed()
								})
								toggleRow("Line numbers", "Show line number gutter", cfg.EditorLineNumbers(), func() {
									cfg.SetLineNumbers(!cfg.EditorLineNumbers())
									changed()
								})
								toggleRow("Vim mode", "Enable opt-in Vim normal/insert/visual keybindings", cfg.EditorVimMode(), func() {
									cfg.ToggleVimMode()
									changed()
								})
								toggleRow("Auto-reload clean files", "Reload files silently when modified on disk", cfg.GetAutoReload(), func() {
									cfg.SetAutoReload(!cfg.GetAutoReload())
									changed()
								})
							})

							ui.Show(func() bool { return activeTab.Get() == "preview" }, func() {
								sectionTitle("Preview")
								stepperRow("Preview font size", fmt.Sprintf("%.0f px", cfg.GetPreviewFontSize()),
									func() { cfg.SetPreviewFontSize(cfg.GetPreviewFontSize() - 1); changed() },
									func() { cfg.SetPreviewFontSize(cfg.GetPreviewFontSize() + 1); changed() },
								)
								stepperRow("Zoom", fmt.Sprintf("%.0f%%", cfg.GetZoomPercent()),
									func() { cfg.SetZoom(cfg.GetZoomPercent() - 10); changed() },
									func() { cfg.SetZoom(cfg.GetZoomPercent() + 10); changed() },
								)
								toggleRow("Synchronized scrolling", "Keep editor and preview scroll positions linked", cfg.SyncScrollEnabled(), func() {
									cfg.ToggleSyncScroll()
									changed()
								})
								toggleRow("Every newline breaks line", "Render single newlines as hard breaks", cfg.GetSoftBreaks(), func() {
									cfg.SetSoftBreaks(!cfg.GetSoftBreaks())
									changed()
								})

								sectionTitle("Advanced LaTeX (untie)")
								ui.Row().Style(s.Gap(8)).Children(func() {
									dialectBtn := func(id, label string) {
										active := cfg.GetMathDialect() == id
										ui.ButtonBase().Style(
											s.Height(28),
											s.PaddingLeft(12),
											s.PaddingRight(12),
											s.Radius(6),
											components.BorderAll(s.Palette.Border),
											s.Background(s.Palette.Surface),
											s.When(active, s.Background(s.Palette.SurfacePressed)),
											s.Hover(s.Background(s.Palette.SurfaceHover)),
										).OnClick(func() {
											cfg.SetMathDialect(id)
											changed()
										}).Children(func() {
											ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
										})
									}
									dialectBtn("tex", "TeX Dialect")
									dialectBtn("typst", "Typst Dialect")
								})
								ui.Text("Active font: embedded STIX Two Math (OFL)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
								components.SecondaryButton(icons.FolderOpen, "Custom MATH Font (.otf/.ttc)…", act.OnPickMath)
							})

							ui.Show(func() bool { return activeTab.Get() == "about" }, func() {
								ui.Column().Style(s.Gap(10)).Children(func() {
									ui.Text("ZenMark").Style(s.FontSize(22), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
									ui.Text("Standalone native cross-platform Markdown editor created by Faizan Gondal.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
									components.MenuSeparator()
									ui.Text("• Author: Faizan Gondal").Style(s.FontSize(12), s.TextColor(s.Palette.Text))
									ui.Text("• UI Framework: MyGo v1.0.0-beta.18").Style(s.FontSize(12), s.TextColor(s.Palette.Text))
									ui.Text("• Mermaid Diagrams: pele-go (pure Go vector SVG)").Style(s.FontSize(12), s.TextColor(s.Palette.Text))
									ui.Text("• LaTeX Math: untie + embedded STIX Two Math").Style(s.FontSize(12), s.TextColor(s.Palette.Text))
									ui.Text("• PDF Export: Native system WebView PrintToPDF").Style(s.FontSize(12), s.TextColor(s.Palette.Text))
								})
							})
						})
					})
				})
			})
		})
	})
}

func sectionTitle(text string) {
	ui.Text(text).Style(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.TextMuted),
		s.PaddingTop(4),
	)
}

func toggleRow(title, desc string, checked bool, onToggle func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.PaddingTop(4),
		s.PaddingBottom(4),
	).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.Text(desc).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		label := "Off"
		bg := s.Palette.Surface
		fg := s.Palette.Text
		if checked {
			label = "On"
			bg = s.Palette.Accent
			fg = s.Palette.AccentText
		}
		ui.ButtonBase().Style(
			s.Width(52),
			s.Height(26),
			s.Radius(13),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(bg),
			components.BorderAll(s.Palette.Border),
		).OnClick(onToggle).Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(fg))
		})
	})
}

func stepperRow(title, value string, onDec, onInc func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.PaddingTop(4),
		s.PaddingBottom(4),
	).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button("−").Style(s.Width(28), s.Height(26)).OnClick(onDec)
			ui.Text(value).Style(s.Width(64), s.FontSize(12), s.TextAlign(s.Center), s.TextColor(s.Palette.Text))
			ui.Button("+").Style(s.Width(28), s.Height(26)).OnClick(onInc)
		})
	})
}

// TagEditorModal lets the user set, color, and pin the current window tag.
func TagEditorModal(
	open *ui.Signal[bool],
	name *ui.Signal[string],
	color *ui.Signal[string],
	sess *session.Session,
	onApply func(),
) {
	ui.Show(open.Get, func() {
		components.ModalFrame("Window Tag", 380, func() {
			open.Set(false)
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.TextInput(name).Placeholder("e.g. Docs, Work, Specs…").Style(s.Width(s.Fill), s.Height(32))
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					for _, col := range session.TagColors {
						c := col
						ui.ButtonBase().Style(
							s.Width(28),
							s.Height(28),
							s.Radius(14),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								if color.Get() == c {
									return s.Of(s.BorderWidth(2), s.BorderColor(s.Palette.Text))
								}
								return s.Of(components.BorderAll(s.Transparent))
							}),
						).OnClick(func() {
							color.Set(c)
						}).Children(func() {
							components.ColorDot(c, 20)
						})
					}
				})
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					components.SecondaryButton(icons.Trash, "Clear", func() {
						sess.SetWindowTag("", "")
						name.Set("")
						open.Set(false)
						if onApply != nil {
							onApply()
						}
					})
					components.SecondaryButton(icons.Pin, "Save & Pin", func() {
						sess.SetWindowTag(name.Peek(), color.Peek())
						sess.PinCurrentTag()
						open.Set(false)
						if onApply != nil {
							onApply()
						}
					})
					components.PrimaryButton(icons.Check, "Apply", func() {
						sess.SetWindowTag(name.Peek(), color.Peek())
						open.Set(false)
						if onApply != nil {
							onApply()
						}
					})
				})
			})
		})
	})
}

// DiffOverlay displays MyGo's native side-by-side DiffView when a dirty file changed on disk.
func DiffOverlay(doc *document.Document, onReload, onKeep func()) {
	if doc == nil {
		return
	}
	disk, conflict := doc.ExternalConflict()
	if !conflict {
		return
	}
	components.ModalFrame("File Changed on Disk — "+doc.Title(), 860, onKeep, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(480)).Children(func() {
			diff := &editor.DiffState{
				Old: editor.NewBuffer(disk),
				New: doc.Buffer(),
			}
			editor.DiffView(diff).Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(52),
				s.PaddingLeft(16),
				s.PaddingRight(16),
				s.Gap(10),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Background(s.Palette.Surface),
				components.BorderTop(s.Palette.Border),
			).Children(func() {
				components.SecondaryButton(icons.Check, "Keep My Edits", onKeep)
				components.PrimaryButton(icons.Refresh, "Reload from Disk", onReload)
			})
		})
	})
}

// UnsavedChangesModal prompts the user to save, discard, or cancel before closing a dirty tab.
// Using an in-app modal keeps closing tabs non-blocking and consistent on both desktop and web.
func UnsavedChangesModal(
	open *ui.Signal[bool],
	title func() string,
	onSave, onDontSave, onCancel func(),
) {
	ui.Show(open.Get, func() {
		components.ModalFrame("Unsaved Changes", 420, onCancel, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
				ui.Text(func() string {
					name := "Untitled"
					if title != nil {
						if t := title(); t != "" {
							name = t
						}
					}
					return "Do you want to save changes to \"" + name + "\"?"
				}).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Text("Your changes will be lost if you close this tab without saving.").Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End)).Children(func() {
					components.SecondaryButton(icons.Close, "Cancel", onCancel)
					components.SecondaryButton(icons.Trash, "Don't Save", onDontSave)
					components.PrimaryButton(icons.Save, "Save", onSave)
				})
			})
		})
	})
}
