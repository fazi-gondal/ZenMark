// Package home renders Markpad's welcome HomePage with recent files and pinned tags.
package home

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/session"
	"zenmark/internal/ui/components"
	"zenmark/internal/ui/icons"
)

// Actions are callbacks driven by the app shell.
type Actions struct {
	OnOpenFile   func()
	OnNewFile    func()
	OnOpenFolder func()
	OnOpenRecent func(path string)
	OnRemoveRec  func(path string)
	OnOpenTag    func(tag session.PinnedTag)
	OnUnpinTag   func(name string)
	Version      string
}

// View renders the centered Markpad-style HomePage.
func View(sess *session.Session, act Actions) {
	ui.ScrollView().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.PaddingTop(72),
			s.PaddingBottom(48),
			s.PaddingLeft(24),
			s.PaddingRight(24),
			s.Align(s.Center),
			s.Gap(24),
		).Children(func() {
			// Welcome header
			ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					icons.View(icons.FileText, 28, s.Palette.Accent)
					ui.Text("Welcome to ZenMark").Style(
						s.FontSize(26),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
					)
				})
				ui.Text("Light as Notepad, elegant as Markdown.").Style(
					s.FontSize(14),
					s.TextColor(s.Palette.TextMuted),
				)
			})

			// Primary action row
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				components.PrimaryButton(icons.FolderOpen, "Open File", act.OnOpenFile)
				components.SecondaryButton(icons.FilePlus, "New File", act.OnNewFile)
				components.SecondaryButton(icons.Folder, "Open Folder", act.OnOpenFolder)
			})

			// Pinned Tags section
			tags := sess.PinnedTags()
			if len(tags) > 0 {
				ui.Column().Style(s.Width(520), s.MaxWidth(520), s.Gap(8)).Children(func() {
					ui.Text("PINNED TAGS").Style(
						s.FontSize(11),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
						for _, tag := range tags {
							t := tag
							ui.ButtonBase().Style(
								s.Height(34),
								s.PaddingLeft(12),
								s.PaddingRight(8),
								s.Radius(8),
								s.Background(s.Palette.Surface),
								components.BorderAll(s.Palette.Border),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
							).OnClick(func() {
								if act.OnOpenTag != nil {
									act.OnOpenTag(t)
								}
							}).Children(func() {
								ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
									components.ColorDot(t.Color, 10)
									ui.Text(t.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
									ui.Text(fmt.Sprintf("%d", len(t.Files))).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
									components.SmallIconButton(icons.PinOff, "Unpin tag", func() {
										if act.OnUnpinTag != nil {
											act.OnUnpinTag(t.Name)
										}
									})
								})
							})
						}
					})
				})
			}

			// Recent Files section
			recents := sess.Recent()
			ui.Column().Style(s.Width(520), s.MaxWidth(520), s.Gap(6)).Children(func() {
				ui.Text("RECENT FILES").Style(
					s.FontSize(11),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.TextMuted),
				)
				if len(recents) == 0 {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Padding(20),
						s.Radius(8),
						components.BorderAll(s.Palette.Border),
						s.Background(s.Palette.Surface),
						s.Align(s.Center),
					).Children(func() {
						ui.Text("No recent files yet. Open or create a Markdown document to get started.").Style(
							s.FontSize(13),
							s.TextColor(s.Palette.TextMuted),
						)
					})
				} else {
					paths := make([]string, len(recents))
					for i, r := range recents {
						paths[i] = r.Path
					}
					suffixes := session.DuplicateSuffixes(paths)

					ui.Column().Style(
						s.Width(s.Fill),
						s.Radius(8),
						components.BorderAll(s.Palette.Border),
						s.Background(s.Palette.Surface),
					).Children(func() {
						for i, entry := range recents {
							e := entry
							if i > 0 {
								ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
							}
							ui.Row().Style(
								s.Width(s.Fill),
								s.Height(40),
								s.PaddingLeft(12),
								s.PaddingRight(8),
								s.Align(s.Center),
								s.Justify(s.SpaceBetween),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
							).Children(func() {
								ui.ButtonBase().Style(
									s.Grow(1),
									s.Height(s.Fill),
									s.Background(s.Transparent),
									s.Align(s.Center),
								).OnClick(func() {
									if act.OnOpenRecent != nil {
										act.OnOpenRecent(e.Path)
									}
								}).Children(func() {
									ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Grow(1)).Children(func() {
										icons.View(icons.FileText, 15, s.Palette.TextMuted)
										ui.Text(filepath.Base(e.Path)).Style(
											s.FontSize(13),
											s.FontWeight(s.Medium),
											s.TextColor(s.Palette.Text),
										)
										if suf := suffixes[e.Path]; suf != "" {
											ui.Text(suf).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
										} else {
											ui.Text(filepath.Dir(e.Path)).Style(
												s.FontSize(11),
												s.TextColor(s.Palette.TextMuted),
											)
										}
									})
								})
								components.SmallIconButton(icons.Close, "Remove from recent", func() {
									if act.OnRemoveRec != nil {
										act.OnRemoveRec(e.Path)
									}
								})
							})
						}
					})
				}
			})

			// Footer version
			ver := act.Version
			if ver == "" {
				ver = "0.1.0"
			}
			ui.Text("ZenMark v"+ver+" · MyGo + pele-go + untie").Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.PaddingTop(12),
			)
		})
	})
}
