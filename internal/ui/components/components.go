// Package components holds Markpad-styled reusable MyGo UI primitives.
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zenmark/internal/ui/icons"
)

// ModalShadow is the shared elevation shadow for popovers and modal dialogs.
var ModalShadow = s.BoxShadow{Blur: 20, Y: 6, Color: s.RGBA(0, 0, 0, 0.16)}

// BorderAll draws a 1px border on all four edges with col.
func BorderAll(col s.Color) s.Attr {
	return s.Of(s.BorderWidth(1), s.BorderColor(col))
}

// BorderBottom draws a 1px bottom border with col.
func BorderBottom(col s.Color) s.Attr {
	return s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(col))
}

// BorderTop draws a 1px top border with col.
func BorderTop(col s.Color) s.Attr {
	return s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(col))
}

// BorderRight draws a 1px right border with col.
func BorderRight(col s.Color) s.Attr {
	return s.Of(s.BorderWidth(0, 1, 0, 0), s.BorderColor(col))
}

// IconButton renders a crisp SVG icon button matching Markpad's Fluent chrome.
func IconButton(icon icons.Name, tooltip string, active func() bool, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(28),
		s.Height(28),
		s.Radius(5),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Dynamic(func() s.Attr {
			if active != nil && active() {
				return s.Of(s.Background(s.Palette.SurfacePressed))
			}
			return s.Of()
		}),
	).Label(tooltip).Tooltip(tooltip).OnClick(onClick)
	btn.Children(func() {
		icons.View(icon, 15, s.Palette.Text)
	})
	return btn
}

// SmallIconButton renders a compact 20x20 icon button (e.g. tab close, recent remove).
func SmallIconButton(icon icons.Name, tooltip string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(20),
		s.Height(20),
		s.Radius(4),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	).Label(tooltip).Tooltip(tooltip).OnClick(onClick)
	btn.Children(func() {
		icons.View(icon, 12, s.Palette.TextMuted)
	})
	return btn
}

// PrimaryButton renders a Fluent-style primary action button with icon + label.
func PrimaryButton(icon icons.Name, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(36),
		s.PaddingLeft(16),
		s.PaddingRight(16),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Palette.Accent),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
	).OnClick(onClick)
	btn.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			icons.View(icon, 15, s.Palette.AccentText)
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.AccentText))
		})
	})
	return btn
}

// SecondaryButton renders a Fluent-style bordered secondary button with icon + label.
func SecondaryButton(icon icons.Name, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(36),
		s.PaddingLeft(16),
		s.PaddingRight(16),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Palette.Surface),
		BorderAll(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	).OnClick(onClick)
	btn.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			icons.View(icon, 15, s.Palette.Text)
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
		})
	})
	return btn
}

// ToolbarDivider draws a subtle vertical separator between button groups.
func ToolbarDivider() {
	ui.Box().Style(
		s.Width(1),
		s.Height(18),
		s.MarginLeft(3),
		s.MarginRight(3),
		s.Background(s.Palette.Border),
	)
}

// ColorDot draws a small colored circle for window tags & pinned groups.
func ColorDot(hexColor string, size float32) {
	col := s.Palette.Accent
	if len(hexColor) >= 4 && hexColor[0] == '#' {
		col = s.Hex(hexColor)
	}
	ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(size/2),
		s.Background(col),
	)
}

// MenuRow draws one icon + label + shortcut item inside a popover menu.
func MenuRow(icon icons.Name, label, shortcut string, onClick func()) {
	ui.ButtonBase().Style(
		s.Width(s.Fill),
		s.Height(30),
		s.PaddingLeft(10),
		s.PaddingRight(10),
		s.Radius(5),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	).OnClick(onClick).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Gap(8),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				icons.View(icon, 14, s.Palette.TextMuted)
				ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
			})
			if shortcut != "" {
				ui.Text(shortcut).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

// MenuSeparator draws a horizontal divider inside a popover menu.
func MenuSeparator() {
	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(1),
		s.MarginTop(4),
		s.MarginBottom(4),
		s.Background(s.Palette.Border),
	)
}

// ModalFrame renders a centered backdrop modal dialog with crisply clipped rounded corners.
func ModalFrame(title string, width float32, onClose func(), body func()) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Background(s.RGBA(0, 0, 0, 0.35)),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		// Outer wrapper carries the drop shadow so inner clipping never cuts it off.
		ui.Box().Style(
			s.Width(width),
			s.MaxHeight(600),
			s.Radius(10),
			s.Shadow(ModalShadow),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxHeight(600),
				s.Radius(10),
				s.Overflow(s.Clip),
				s.Background(s.Palette.Background),
				BorderAll(s.Palette.Border),
			).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(46),
					s.Shrink(0),
					s.PaddingLeft(16),
					s.PaddingRight(10),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					BorderBottom(s.Palette.Border),
					s.Background(s.Palette.Surface),
				).Children(func() {
					ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					SmallIconButton(icons.Close, "Close", onClose)
				})
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).Children(body)
			})
		})
	})
}

// Badge renders a compact pill label (e.g. Vim mode, zoom percent, heading count).
func Badge(text func() string, fg, bg s.Color) {
	ui.Box().Style(
		s.PaddingLeft(6),
		s.PaddingRight(6),
		s.PaddingTop(2),
		s.PaddingBottom(2),
		s.Radius(4),
		s.Background(bg),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg))
	})
}
