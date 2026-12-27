// Package preview renders live Markdown with mermaid (pele-go) and math (untie) hooks.
package preview

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"

	"zenmark/internal/diagram"
	"zenmark/internal/document"
	"zenmark/internal/mathx"
)

// Pane shows a live preview of doc's Markdown source.
type Pane struct {
	Doc *document.Document
	opt markdown.Options
}

// NewPane creates a preview bound to doc with Phase-3 render hooks.
func NewPane(doc *document.Document) *Pane {
	p := &Pane{Doc: doc}
	p.opt = markdown.Options{
		Extensions: parser.ExtTables | parser.ExtTaskLists | parser.ExtStrikethrough |
			parser.ExtAutolinks | parser.ExtMath | parser.ExtDollarMath,
		Code: map[string]func(b *markdown.CodeBlockView){
			"mermaid": renderMermaidBlock,
			"mmd":     renderMermaidBlock,
		},
		Math: func(tex string) {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(12),
				s.Background(s.Palette.Surface),
				s.Gap(6),
			).Children(func() {
				ui.Text(mathx.FormatDisplay(tex)).Style(
					s.FontSize(13),
					s.TextColor(s.Palette.Text),
				)
			})
		},
	}
	return p
}

func renderMermaidBlock(b *markdown.CodeBlockView) {
	src := b.Code()
	res := diagram.RenderMermaid(src)
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(8),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Text(res.Summary()).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		if res.Err != "" {
			ui.Text(src).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			return
		}
		// SVG is available in res.SVG for export / future native image view.
		ui.Text("(SVG rendered · " + itoa(len(res.SVG)) + " bytes)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.Text(truncate(src, 200)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// View mounts the scrollable Markdown preview.
func (p *Pane) View() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		markdown.View(func() string {
			return p.Doc.Text()
		}, &p.opt).Style(
			s.Width(s.Fill),
			s.Padding(20),
			s.PaddingLeft(24),
			s.PaddingRight(24),
		)
	})
}
