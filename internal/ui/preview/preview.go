// Package preview renders live GitHub-styled Markdown with real vector SVG
// Mermaid diagrams (pele-go) and real vector SVG LaTeX math (untie).
package preview

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/caelyreth/untie"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	_ "golang.org/x/image/webp"

	"zenmark/internal/diagram"
	"zenmark/internal/document"
	"zenmark/internal/files"
	"zenmark/internal/mathx"
	"zenmark/internal/settings"
	"zenmark/internal/theme"
)

// Pane shows a live Markpad-styled preview of doc's Markdown source.
type Pane struct {
	Doc      *document.Document
	Settings *settings.Settings
	Theme    theme.Theme
	OnOpenMD func(path string)

	opt    markdown.Options
	mdEl   *markdown.ViewElement
	scroll *ui.ScrollState
	mu     sync.Mutex
	svgs   map[string]*ui.SVG
	bmps   map[string]*ui.Bitmap
}

// NewPane creates a preview bound to doc with pele-go Mermaid and untie LaTeX SVG renderers.
func NewPane(doc *document.Document, cfg *settings.Settings, th theme.Theme) *Pane {
	p := &Pane{
		Doc:      doc,
		Settings: cfg,
		Theme:    th,
		scroll:   ui.NewScrollState(),
		svgs:     map[string]*ui.SVG{},
		bmps:     map[string]*ui.Bitmap{},
	}
	p.buildOptions()
	return p
}

func (p *Pane) buildOptions() {
	mdTheme := p.Theme.ToMarkdownTheme(theme.MarkdownOptions{
		FontSize:             p.Settings.GetPreviewFontSize(),
		LineHeight:           p.Settings.EditorLineHeight(),
		AlternatingTableRows: p.Settings.GetAlternatingTableRows(),
		ZoomPercent:          p.Settings.GetZoomPercent(),
	})

	p.opt = markdown.Options{
		Theme:              mdTheme,
		PreserveLineBreaks: p.Settings.GetSoftBreaks(),
		Extensions: parser.ExtTables | parser.ExtTaskLists | parser.ExtStrikethrough |
			parser.ExtAutolinks | parser.ExtAlerts | parser.ExtFootnotes |
			parser.ExtMath | parser.ExtDollarMath | parser.ExtFrontmatter,
		Code: map[string]func(b *markdown.CodeBlockView){
			"mermaid": p.renderMermaidBlock,
			"mmd":     p.renderMermaidBlock,
		},
		Math:       p.renderDisplayMath,
		InlineMath: p.renderInlineMath,
		LoadImage:  p.loadLocalImage,
		OnTask:     p.toggleTaskInSource,
		OnLink:     p.handleLink,
	}
	p.opt.EnableFrontmatter()
}

// ScrollToAnchor jumps the preview to a heading slug or HTML anchor.
func (p *Pane) ScrollToAnchor(slug string) {
	if p.mdEl != nil {
		p.mdEl.ScrollToAnchor(slug)
	}
}

// ScrollToFraction smoothly scrolls the preview vertically to a 0–1 fraction.
func (p *Pane) ScrollToFraction(f float64) {
	if p.scroll == nil {
		return
	}
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	maxY := p.scroll.MaxY()
	if maxY <= 0 {
		return
	}
	p.scroll.ScrollTo(0, float32(f)*maxY)
}

func (p *Pane) renderMermaidBlock(b *markdown.CodeBlockView) {
	ui.Dynamic(func() {
		src := b.Code()
		dark := p.Theme.Dark
		res := diagram.RenderMermaidWithOptions(src, diagram.Options{
			Dark:     dark,
			FontSize: 14 * (float64(p.Settings.GetZoomPercent()) / 100.0),
			MathFunc: mathx.PeleMathHook(dark),
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.PaddingTop(8),
			s.PaddingBottom(8),
			s.Align(s.Center),
		).Children(func() {
			if res.Err != "" {
				ui.Column().Style(
					s.Width(s.Fill),
					s.PaddingTop(10),
					s.PaddingBottom(10),
					s.PaddingLeft(14),
					s.PaddingRight(14),
					s.Gap(4),
					s.BorderWidth(0, 0, 0, 4),
					s.BorderColor(s.Palette.Danger),
					s.Background(s.RGBA(209, 36, 47, 0.08)),
					s.Radius(4),
				).Children(func() {
					ui.Text("Mermaid Syntax Error").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger))
					ui.Text(res.Err).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			svgImg, err := ui.ParseSVG([]byte(res.SVG))
			if err != nil {
				ui.Text("SVG parse error: "+err.Error()).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				return
			}
			zoom := p.Settings.GetZoomPercent() / 100.0
			w := float32(res.Width) * zoom
			h := float32(res.Height) * zoom
			if w > 900 {
				scale := 900 / w
				w *= scale
				h *= scale
			}
			if w < 120 {
				w = 120
			}
			if h < 40 {
				h = 40
			}
			ui.Image(svgImg.WithDark(dark)).Style(s.Width(w), s.Height(h))
		})
	})
}

func (p *Pane) renderDisplayMath(tex string) {
	dark := p.Theme.Dark
	size := float32(18) * (p.Settings.GetZoomPercent() / 100.0)
	dialect := untie.TeX
	if p.Settings.GetMathDialect() == "typst" {
		dialect = untie.Typst
	}
	out := mathx.RenderSVGWithDialect(tex, true, size, dark, dialect)

	ui.Box().Style(
		s.Width(s.Fill),
		s.PaddingTop(10),
		s.PaddingBottom(10),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		if out.Err != "" || len(out.SVG) == 0 {
			ui.Text("$$ "+tex+" $$ — "+out.Err).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			return
		}
		svgImg, err := ui.ParseSVG(out.SVG)
		if err == nil {
			ui.Image(svgImg.WithDark(dark)).Style(s.Width(out.Width), s.Height(out.Height))
			return
		}
		// Fallback to untie raster bitmap if SVG has an unsupported construct.
		if bmp, _, rerr := mathx.RenderBitmap(tex, true, size, 2, dark); rerr == nil {
			b := ui.NewBitmap(bmp)
			ui.Image(b).Style(s.Width(out.Width), s.Height(out.Height))
			return
		}
		ui.Text(tex).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

func (p *Pane) renderInlineMath(tex string, size float32) (markdown.InlineObject, bool) {
	dark := p.Theme.Dark
	dialect := untie.TeX
	if p.Settings.GetMathDialect() == "typst" {
		dialect = untie.Typst
	}
	out := mathx.RenderSVGWithDialect(tex, false, size, dark, dialect)
	if out.Err != "" || len(out.SVG) == 0 || out.Width <= 0 || out.Height <= 0 {
		return markdown.InlineObject{}, false
	}
	svgImg, err := ui.ParseSVG(out.SVG)
	if err != nil {
		return markdown.InlineObject{}, false
	}
	ascent := out.Height - out.Depth
	if ascent < 1 {
		ascent = out.Height
	}
	return markdown.InlineObject{
		Width:  out.Width,
		Height: ascent,
		Depth:  out.Depth,
		Draw: func(pt *ui.Painter, r ui.Rect) {
			pt.Image(svgImg.WithDark(dark), r, ui.Contain)
		},
	}, true
}

func decodeImageSource(data []byte, isSVG bool) (ui.ImageSource, error) {
	if isSVG {
		svg, err := ui.ParseSVG(data)
		if err != nil || svg == nil {
			return nil, err
		}
		return svg, nil
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil || bmp == nil {
		return nil, err
	}
	return bmp, nil
}

func (p *Pane) loadLocalImage(url string) (ui.ImageSource, error) {
	if data, mime, ok := files.LookupVirtualImage(url); ok {
		return decodeImageSource(data, mime == "image/svg+xml")
	}
	if strings.HasPrefix(url, "data:") {
		comma := strings.IndexByte(url, ',')
		if comma < 0 {
			return nil, os.ErrInvalid
		}
		meta := url[5:comma]
		payload := url[comma+1:]
		if !strings.Contains(meta, ";base64") {
			return nil, os.ErrInvalid
		}
		raw, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, err
		}
		return decodeImageSource(raw, strings.Contains(meta, "image/svg+xml"))
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return nil, os.ErrNotExist
	}
	target := filepath.FromSlash(url)
	if !filepath.IsAbs(target) && p.Doc.Path() != "" {
		target = filepath.Join(filepath.Dir(p.Doc.Path()), target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	return decodeImageSource(data, strings.EqualFold(filepath.Ext(target), ".svg"))
}

func (p *Pane) toggleTaskInSource(line int, checked bool) {
	buf := p.Doc.Buffer()
	idx := line - 1
	if idx < 0 || idx >= buf.LineCount() {
		return
	}
	text := buf.Line(idx)
	var updated string
	if checked {
		updated = strings.Replace(text, "[ ]", "[x]", 1)
	} else {
		updated = strings.Replace(text, "[x]", "[ ]", 1)
		if updated == text {
			updated = strings.Replace(text, "[X]", "[ ]", 1)
		}
	}
	if updated == text {
		return
	}
	off := buf.Offset(editor.Pos{Line: idx, Col: 0})
	buf.Transact(func() {
		buf.NameStep("Toggle Task")
		buf.Edit(editor.Edit{Start: off, End: off + len(text), Text: updated})
	})
}

func (p *Pane) handleLink(url string) bool {
	if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "mailto:") {
		return false
	}
	if strings.HasSuffix(strings.ToLower(url), ".md") || strings.HasSuffix(strings.ToLower(url), ".markdown") {
		target := url
		if !filepath.IsAbs(target) && p.Doc.Path() != "" {
			target = filepath.Join(filepath.Dir(p.Doc.Path()), target)
		}
		if p.OnOpenMD != nil {
			p.OnOpenMD(target)
			return true
		}
	}
	return false
}

var (
	supTagRe = regexp.MustCompile(`(?i)<sup>([^<>\n]+)</sup>`)
	subTagRe = regexp.MustCompile(`(?i)<sub>([^<>\n]+)</sub>`)
)

// transformSubSupForPreview converts HTML <sup>...</sup> and <sub>...</sub>
// outside fenced code blocks into inline TeX so untie renders them with real
// raised/lowered baselines (working around MyGo v1.0.0-beta.17's ui/markdown
// treating sub and sup identically).
func transformSubSupForPreview(src string) string {
	if !strings.Contains(strings.ToLower(src), "<sup") && !strings.Contains(strings.ToLower(src), "<sub") {
		return src
	}
	lines := strings.Split(src, "\n")
	inFence := false
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		line = supTagRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := supTagRe.FindStringSubmatch(m)
			return `$^{` + escapeTeXText(sub[1]) + `}$`
		})
		line = subTagRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := subTagRe.FindStringSubmatch(m)
			return `$_{` + escapeTeXText(sub[1]) + `}$`
		})
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func escapeTeXText(s string) string {
	r := strings.NewReplacer(
		`\`, `\backslash `,
		`{`, `\{`,
		`}`, `\}`,
		`_`, `\_`,
		`%`, `\%`,
		`&`, `\&`,
		`#`, `\#`,
	)
	return r.Replace(s)
}

// View mounts the scrollable Markpad-styled Markdown preview.
func (p *Pane) View() {
	fullWidth := p.Settings.GetFullWidthPreview()
	ui.ScrollView().TrackScroll(p.scroll).Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinHeight(0),
		s.MinWidth(0),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.PaddingTop(24),
			s.PaddingBottom(48),
			s.PaddingLeft(28),
			s.PaddingRight(28),
		).Children(func() {
			content := ui.Column().Style(s.Width(s.Fill))
			if !fullWidth {
				content.Style(s.MaxWidth(900))
			}
			content.Children(func() {
				p.mdEl = markdown.View(func() string {
					return transformSubSupForPreview(p.Doc.TextReactive())
				}, &p.opt)
				p.mdEl.Style(s.Width(s.Fill))
			})
		})
	})
}
