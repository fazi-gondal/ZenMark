// Package export writes self-contained Markpad-styled HTML and native system WebView PDFs.
package export

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/egoist/mygo/ui/syntax"

	"zenmark/internal/diagram"
	"zenmark/internal/document"
	"zenmark/internal/files"
	"zenmark/internal/markdown"
	"zenmark/internal/mathx"
)

// RenderHTML converts Markdown source into a complete self-contained HTML5 document
// styled after Markpad, with inline Mermaid (pele-go) and LaTeX (untie) SVGs.
func RenderHTML(title, source string, dark bool) string {
	expanded := markdown.ExpandWikilinks(source)
	exts := parser.ExtTables | parser.ExtTaskLists | parser.ExtStrikethrough |
		parser.ExtAutolinks | parser.ExtAlerts | parser.ExtFootnotes |
		parser.ExtMath | parser.ExtDollarMath | parser.ExtFrontmatter
	doc := parser.New(exts)
	doc.Set(expanded)

	var body strings.Builder
	renderBlockChildren(&body, doc, 0, dark, true)

	themeAttr := "light"
	if dark {
		themeAttr = "dark"
	}

	var out strings.Builder
	out.WriteString("<!DOCTYPE html>\n<html lang=\"en\" data-theme=\"")
	out.WriteString(themeAttr)
	out.WriteString("\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">\n<title>")
	out.WriteString(html.EscapeString(title))
	out.WriteString("</title>\n<style>\n")
	out.WriteString(exportCSS)
	out.WriteString("\n</style>\n</head>\n<body>\n<article class=\"markdown-body\">\n")
	out.WriteString(body.String())
	out.WriteString("\n</article>\n</body>\n</html>\n")
	return out.String()
}

func renderBlockChildren(b *strings.Builder, d *parser.Document, parent int, dark bool, root bool) {
	blk := d.Block(parent)
	for i := parent + 1; i < blk.Next; {
		renderBlock(b, d, i, dark)
		i = d.Block(i).Next
	}
	_ = root
}

func renderBlock(b *strings.Builder, d *parser.Document, idx int, dark bool) {
	blk := d.Block(idx)
	switch blk.Kind {
	case parser.Frontmatter:
		raw := blockLinesText(d, idx)
		fields, _, ok := markdown.ParseFrontmatter("---\n" + raw + "\n---\n")
		if ok && len(fields) > 0 {
			b.WriteString("<div class=\"frontmatter-panel\"><table class=\"fm-table\"><tbody>")
			for _, f := range fields {
				val := f.Value
				if f.IsArr {
					val = strings.Join(f.List, ", ")
				}
				fmt.Fprintf(b, "<tr><th>%s</th><td>%s</td></tr>", html.EscapeString(f.Key), html.EscapeString(val))
			}
			b.WriteString("</tbody></table></div>\n")
		}

	case parser.Heading:
		level := blk.Level
		if level < 1 {
			level = 1
		}
		if level > 6 {
			level = 6
		}
		text := blockPlainText(d, idx)
		slug := markdown.Slug(text)
		fmt.Fprintf(b, "<h%d id=\"%s\">", level, html.EscapeString(slug))
		renderInlines(b, d, idx, dark)
		fmt.Fprintf(b, "</h%d>\n", level)

	case parser.Paragraph:
		inls := d.Inlines(idx)
		if len(inls) == 0 {
			return
		}
		b.WriteString("<p>")
		renderInlines(b, d, idx, dark)
		b.WriteString("</p>\n")

	case parser.ThematicBreak:
		b.WriteString("<hr>\n")

	case parser.CodeBlock:
		lang := strings.ToLower(strings.TrimSpace(blk.Info()))
		code := blockLinesText(d, idx)
		if lang == "mermaid" || lang == "mmd" {
			res := diagram.RenderMermaidWithOptions(code, diagram.Options{
				Dark:     dark,
				FontSize: 14,
				MathFunc: mathx.PeleMathHook(dark),
			})
			if res.Err == "" && res.SVG != "" {
				b.WriteString("<div class=\"diagram-block\">")
				b.WriteString(res.SVG)
				b.WriteString("</div>\n")
				return
			}
			if res.Err != "" {
				fmt.Fprintf(b, "<div class=\"mermaid-error\"><strong>Mermaid Syntax Error</strong><span>%s</span></div>\n",
					html.EscapeString(res.Err))
				return
			}
		}
		if lang != "" {
			fmt.Fprintf(b, "<pre><code class=\"language-%s\">", html.EscapeString(lang))
		} else {
			b.WriteString("<pre><code>")
		}
		b.WriteString(highlightCodeHTML(code, lang))
		b.WriteString("</code></pre>\n")

	case parser.MathBlock:
		tex := blockLinesText(d, idx)
		out := mathx.RenderSVG(tex, true, 18, dark)
		if out.Err == "" && len(out.SVG) > 0 {
			b.WriteString("<div class=\"math-display\">")
			b.Write(out.SVG)
			b.WriteString("</div>\n")
			return
		}
		fmt.Fprintf(b, "<pre class=\"math-fallback\"><code>%s</code></pre>\n", html.EscapeString(tex))

	case parser.Quote:
		if blk.Alert != parser.NoAlert {
			kind := strings.ToLower(blk.Alert.String())
			fmt.Fprintf(b, "<div class=\"markdown-alert markdown-alert-%s\"><p class=\"markdown-alert-title\">%s<span>%s</span></p>\n",
				html.EscapeString(kind), alertIconSVG(blk.Alert), html.EscapeString(blk.Alert.String()))
			renderBlockChildren(b, d, idx, dark, false)
			b.WriteString("</div>\n")
			return
		}
		b.WriteString("<blockquote>\n")
		renderBlockChildren(b, d, idx, dark, false)
		b.WriteString("</blockquote>\n")

	case parser.List:
		tag := "ul"
		if blk.Ordered {
			tag = "ol"
		}
		if blk.Ordered && blk.Number > 1 {
			fmt.Fprintf(b, "<%s start=\"%d\">\n", tag, blk.Number)
		} else {
			fmt.Fprintf(b, "<%s>\n", tag)
		}
		renderBlockChildren(b, d, idx, dark, false)
		fmt.Fprintf(b, "</%s>\n", tag)

	case parser.Item:
		switch blk.Task {
		case parser.Checked:
			b.WriteString("<li class=\"task-list-item\"><input class=\"task-checkbox\" type=\"checkbox\" checked disabled><div class=\"task-body\">")
			renderBlockChildren(b, d, idx, dark, false)
			b.WriteString("</div></li>\n")
		case parser.Unchecked:
			b.WriteString("<li class=\"task-list-item\"><input class=\"task-checkbox\" type=\"checkbox\" disabled><div class=\"task-body\">")
			renderBlockChildren(b, d, idx, dark, false)
			b.WriteString("</div></li>\n")
		default:
			b.WriteString("<li>")
			renderBlockChildren(b, d, idx, dark, false)
			b.WriteString("</li>\n")
		}

	case parser.Table:
		b.WriteString("<table>\n")
		inHead := false
		inBody := false
		for r := idx + 1; r < blk.Next; {
			row := d.Block(r)
			if row.Header && !inHead {
				b.WriteString("<thead>\n")
				inHead = true
			} else if !row.Header && !inBody {
				if inHead {
					b.WriteString("</thead>\n")
					inHead = false
				}
				b.WriteString("<tbody>\n")
				inBody = true
			}
			b.WriteString("<tr>")
			col := 0
			for c := r + 1; c < row.Next; {
				cellTag := "td"
				if row.Header {
					cellTag = "th"
				}
				align := ""
				if col < len(blk.Align) {
					switch blk.Align[col] {
					case parser.AlignLeft:
						align = ` style="text-align:left"`
					case parser.AlignCenter:
						align = ` style="text-align:center"`
					case parser.AlignRight:
						align = ` style="text-align:right"`
					}
				}
				fmt.Fprintf(b, "<%s%s>", cellTag, align)
				renderInlines(b, d, c, dark)
				fmt.Fprintf(b, "</%s>", cellTag)
				c = d.Block(c).Next
				col++
			}
			b.WriteString("</tr>\n")
			r = row.Next
		}
		if inHead {
			b.WriteString("</thead>\n")
		}
		if inBody {
			b.WriteString("</tbody>\n")
		}
		b.WriteString("</table>\n")

	case parser.FootnoteDefinition:
		label := blk.Info()
		fmt.Fprintf(b, "<section class=\"footnote\" id=\"fn-%s\"><span class=\"fn-label\">[%s]</span> ",
			html.EscapeString(label), html.EscapeString(label))
		renderBlockChildren(b, d, idx, dark, false)
		b.WriteString("</section>\n")

	case parser.HTMLBlock:
		b.WriteString(blockLinesText(d, idx))
		b.WriteByte('\n')
	}
}

func renderInlines(b *strings.Builder, d *parser.Document, blockIdx int, dark bool) {
	inls := d.Inlines(blockIdx)
	renderInlineRange(b, inls, 0, len(inls), dark)
}

func renderInlineRange(b *strings.Builder, inls []parser.Inline, start, end int, dark bool) {
	for i := start; i < end; {
		inl := inls[i]
		next := inl.Next
		if next <= i || next > end {
			next = i + 1
		}
		switch inl.Kind {
		case parser.Text:
			b.WriteString(html.EscapeString(inl.Text))
		case parser.SoftBreak:
			b.WriteByte('\n')
		case parser.LineBreak:
			b.WriteString("<br>\n")
		case parser.Code:
			b.WriteString("<code>")
			b.WriteString(html.EscapeString(inl.Text))
			b.WriteString("</code>")
		case parser.Emphasis:
			b.WriteString("<em>")
			renderInlineRange(b, inls, i+1, next, dark)
			b.WriteString("</em>")
		case parser.Strong:
			b.WriteString("<strong>")
			renderInlineRange(b, inls, i+1, next, dark)
			b.WriteString("</strong>")
		case parser.Strikethrough:
			b.WriteString("<del>")
			renderInlineRange(b, inls, i+1, next, dark)
			b.WriteString("</del>")
		case parser.Link:
			fmt.Fprintf(b, "<a href=\"%s\"", html.EscapeString(inl.Dest))
			if inl.Title != "" {
				fmt.Fprintf(b, " title=\"%s\"", html.EscapeString(inl.Title))
			}
			b.WriteByte('>')
			renderInlineRange(b, inls, i+1, next, dark)
			b.WriteString("</a>")
		case parser.Image:
			alt := inlinePlainText(inls, i+1, next)
			fmt.Fprintf(b, "<img src=\"%s\" alt=\"%s\"", html.EscapeString(inl.Dest), html.EscapeString(alt))
			if inl.Title != "" {
				fmt.Fprintf(b, " title=\"%s\"", html.EscapeString(inl.Title))
			}
			b.WriteByte('>')
		case parser.Math:
			out := mathx.RenderSVG(inl.Text, inl.Display, 15, dark)
			if out.Err == "" && len(out.SVG) > 0 {
				cls := "math-inline"
				if inl.Display {
					cls = "math-display"
				}
				fmt.Fprintf(b, "<span class=\"%s\">", cls)
				b.Write(out.SVG)
				b.WriteString("</span>")
			} else {
				fmt.Fprintf(b, "<code>$%s$</code>", html.EscapeString(inl.Text))
			}
		case parser.FootnoteRef:
			fmt.Fprintf(b, "<sup><a href=\"#fn-%s\">[%s]</a></sup>", html.EscapeString(inl.Text), html.EscapeString(inl.Text))
		case parser.HTML:
			b.WriteString(inl.Text)
		default:
			b.WriteString(html.EscapeString(inl.Text))
		}
		i = next
	}
}

// highlightCodeHTML tokenizes code using MyGo's built-in ui/syntax package
// and wraps tokens in <span class="tok-*"> matching Markpad's --hljs-* palette.
func highlightCodeHTML(code, lang string) string {
	l := syntax.LanguageNamed(lang)
	if l == nil || l.Tokenizer == nil {
		return html.EscapeString(code)
	}
	var out strings.Builder
	var state uint64
	var toks []syntax.Token
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		toks = toks[:0]
		toks, state = l.Tokenizer.Tokenize(line, state, toks)
		if len(toks) == 0 {
			out.WriteString(html.EscapeString(line))
			continue
		}
		pos := 0
		for _, tok := range toks {
			end := tok.End
			if end > len(line) {
				end = len(line)
			}
			if end <= pos {
				continue
			}
			seg := html.EscapeString(line[pos:end])
			cls := tokenClass(tok.Kind)
			if cls != "" {
				out.WriteString(`<span class="`)
				out.WriteString(cls)
				out.WriteString(`">`)
				out.WriteString(seg)
				out.WriteString(`</span>`)
			} else {
				out.WriteString(seg)
			}
			pos = end
		}
		if pos < len(line) {
			out.WriteString(html.EscapeString(line[pos:]))
		}
	}
	return out.String()
}

func tokenClass(k syntax.TokenKind) string {
	switch k {
	case syntax.TokenKeyword, syntax.TokenOperator:
		return "tok-kw"
	case syntax.TokenComment:
		return "tok-cm"
	case syntax.TokenString, syntax.TokenEscape, syntax.TokenRegexp:
		return "tok-st"
	case syntax.TokenFunction:
		return "tok-fn"
	case syntax.TokenType, syntax.TokenTag:
		return "tok-ty"
	case syntax.TokenNumber, syntax.TokenConstant:
		return "tok-nu"
	case syntax.TokenAttribute, syntax.TokenProperty, syntax.TokenVariable:
		return "tok-va"
	case syntax.TokenMeta:
		return "tok-me"
	default:
		return ""
	}
}

func alertIconSVG(a parser.Alert) string {
	const open = `<svg class="markdown-alert-icon" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">`
	const close = `</svg>`
	switch a {
	case parser.AlertTip:
		return open + `<path d="M9 18h6"/><path d="M10 22h4"/><path d="M12 2a7 7 0 0 0-4 12.7V17h8v-2.3A7 7 0 0 0 12 2z"/>` + close
	case parser.AlertImportant:
		return open + `<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="15" x2="12.01" y2="15"/>` + close
	case parser.AlertWarning:
		return open + `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>` + close
	case parser.AlertCaution:
		return open + `<polygon points="7.86 2 16.14 2 22 7.86 22 16.14 16.14 22 7.86 22 2 16.14 2 7.86 7.86 2"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>` + close
	default: // AlertNote
		return open + `<circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>` + close
	}
}

func blockLinesText(d *parser.Document, idx int) string {
	n := d.LineCount(idx)
	if n == 0 {
		return ""
	}
	var b strings.Builder
	for i := range n {
		if i > 0 {
			b.WriteByte('\n')
		}
		line, _ := d.Line(idx, i)
		b.WriteString(line)
	}
	return b.String()
}

func blockPlainText(d *parser.Document, idx int) string {
	inls := d.Inlines(idx)
	return inlinePlainText(inls, 0, len(inls))
}

func inlinePlainText(inls []parser.Inline, start, end int) string {
	var b strings.Builder
	for i := start; i < end; i++ {
		if inls[i].Kind == parser.Text || inls[i].Kind == parser.Code || inls[i].Kind == parser.Math {
			b.WriteString(inls[i].Text)
		}
	}
	return b.String()
}

// exportTitleAndName picks the document title/filename using the first H1,
// falling back to H2, H3, or finally the document's existing title/"document".
func exportTitleAndName(doc *document.Document) (title string, fileBase string) {
	if doc != nil {
		if heads := markdown.Headings(doc.Text()); len(heads) > 0 {
			for level := 1; level <= 3; level++ {
				for _, h := range heads {
					if h.Level == level {
						t := strings.TrimSpace(h.Text)
						if t != "" {
							return t, sanitizeFilename(t)
						}
					}
				}
			}
		}
		base := strings.TrimSuffix(doc.Title(), filepath.Ext(doc.Title()))
		if base != "" {
			return base, sanitizeFilename(base)
		}
	}
	return "document", "document"
}

func sanitizeFilename(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			b.WriteByte('-')
		default:
			if r >= 32 {
				b.WriteRune(r)
			}
		}
	}
	out := strings.Trim(strings.TrimSpace(b.String()), ". ")
	if out == "" {
		return "document"
	}
	return out
}

// HTML prompts for a destination and writes a self-contained styled HTML file.
func HTML(w *mygo.Window, doc *document.Document) (string, error) {
	if doc == nil {
		return "", nil
	}
	title, base := exportTitleAndName(doc)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Export HTML",
		DefaultPath: base + ".html",
		Filters:     []mygo.FileFilter{{Name: "HTML", Extensions: []string{"html", "htm"}}},
	})
	if err != nil || path == "" {
		return "", err
	}
	content := RenderHTML(title, doc.Text(), false)
	if err := files.AtomicWrite(path, []byte(content)); err != nil {
		return "", err
	}
	return path, nil
}

// PDFAsync exports doc to a PDF file using MyGo's native system WebView PrintToPDF
// without ever blocking the main UI thread. onDone is called on completion.
func PDFAsync(w *mygo.Window, doc *document.Document, onDone func(path string, err error)) {
	if doc == nil {
		if onDone != nil {
			onDone("", nil)
		}
		return
	}
	title, base := exportTitleAndName(doc)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      w,
		Title:       "Export PDF",
		DefaultPath: base + ".pdf",
		Filters:     []mygo.FileFilter{{Name: "PDF Document", Extensions: []string{"pdf"}}},
	})
	if err != nil || path == "" {
		if onDone != nil {
			onDone("", err)
		}
		return
	}

	htmlStr := RenderHTML(title, doc.Text(), false)
	tmpFile, err := os.CreateTemp("", "zenmark-pdf-*.html")
	if err != nil {
		if onDone != nil {
			onDone("", err)
		}
		return
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.WriteString(htmlStr); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		if onDone != nil {
			onDone("", err)
		}
		return
	}
	_ = tmpFile.Close()

	fileURL := "file:///" + strings.TrimPrefix(filepath.ToSlash(tmpPath), "/")

	var once sync.Once
	pdfWin := mygo.NewWindow(mygo.WindowOptions{
		Title:  "PDF Export",
		Width:  900,
		Height: 1100,
		Hidden: true,
		URL:    fileURL,
	})

	finish := func(outPath string, outErr error) {
		once.Do(func() {
			_ = os.Remove(tmpPath)
			if pdfWin != nil && !pdfWin.IsDestroyed() {
				pdfWin.Close()
			}
			if onDone != nil {
				if w != nil && !w.IsDestroyed() {
					w.Update(func() { onDone(outPath, outErr) })
				} else {
					onDone(outPath, outErr)
				}
			}
		})
	}

	// Safety timeout so a hung WebView load never leaks the hidden window.
	timer := time.AfterFunc(30*time.Second, func() {
		finish("", fmt.Errorf("PDF export timed out after 30s"))
	})

	pdfWin.Page().OnDidFinishLoad(func() {
		go func() {
			defer timer.Stop()
			margin := 0.39 // ~1cm matching Markpad's --page-margin: 1cm
			pdfBytes, pdfErr := pdfWin.Page().PrintToPDF(mygo.PDFOptions{
				PageSize:   mygo.PageA4,
				Margins:    &mygo.Margins{Top: margin, Right: margin, Bottom: margin, Left: margin},
				Background: true,
			})
			if pdfErr != nil {
				finish("", pdfErr)
				return
			}
			if werr := files.AtomicWrite(path, pdfBytes); werr != nil {
				finish("", werr)
				return
			}
			finish(path, nil)
		}()
	})
	pdfWin.Page().OnDidFailLoad(func(ev *mygo.LoadError) {
		timer.Stop()
		desc := "unknown load error"
		if ev != nil {
			desc = ev.Description
		}
		finish("", fmt.Errorf("load print HTML failed: %s", desc))
	})
}

// PDF starts a non-blocking PDF export via PDFAsync.
func PDF(w *mygo.Window, doc *document.Document) (string, error) {
	PDFAsync(w, doc, nil)
	return "", nil
}

const exportCSS = `
:root {
  --page-margin: 1cm;
  --color-fg-default: #1f2328;
  --color-fg-muted: #656d76;
  --color-canvas-default: #FDFDFD;
  --color-canvas-subtle: #f6f8fa;
  --color-border-default: #d0d7de;
  --color-border-muted: #d8dee4;
  --color-accent-fg: #0969da;
  --color-success-fg: #1a7f37;
  --color-attention-fg: #9a6700;
  --color-attention-subtle: #fff8c5;
  --color-danger-fg: #d1242f;
  --color-done-fg: #8250df;
  --hljs-comment: #6e7781;
  --hljs-keyword: #cf222e;
  --hljs-string: #0a3069;
  --hljs-title: #8250df;
  --hljs-type: #953800;
  --hljs-number: #0550ae;
  --hljs-variable: #953800;
}
[data-theme="dark"] {
  --color-fg-default: #e6edf3;
  --color-fg-muted: #848d97;
  --color-canvas-default: #181818;
  --color-canvas-subtle: #161b22;
  --color-border-default: #30363d;
  --color-border-muted: #21262d;
  --color-accent-fg: #4390fc;
  --color-success-fg: #3fb950;
  --color-attention-fg: #d29922;
  --color-attention-subtle: rgba(187, 128, 9, 0.15);
  --color-danger-fg: #f85149;
  --color-done-fg: #a371f7;
  --hljs-comment: #8b949e;
  --hljs-keyword: #ff7b72;
  --hljs-string: #a5d6ff;
  --hljs-title: #d2a8ff;
  --hljs-type: #ffa657;
  --hljs-number: #79c0ff;
  --hljs-variable: #ffa657;
}
@page { margin: var(--page-margin); }
html, body {
  margin: 0; padding: 0;
  background: var(--color-canvas-default);
  color: var(--color-fg-default);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif;
  font-size: 16px; line-height: 1.5;
}
.markdown-body { max-width: 900px; margin: 0 auto; padding: 2rem; }
.markdown-body h1,
.markdown-body h2,
.markdown-body h3,
.markdown-body h4,
.markdown-body h5,
.markdown-body h6 {
  font-weight: 600;
  line-height: 1.25;
  margin-top: 24px;
  margin-bottom: 16px;
  break-after: avoid;
  page-break-after: avoid;
}
.markdown-body h1 { font-size: 2em; }
.markdown-body h2 { font-size: 1.5em; }
.markdown-body h3 { font-size: 1.25em; }
.markdown-body h4 { font-size: 1em; }
.markdown-body h5 { font-size: 0.875em; }
.markdown-body h6 { font-size: 0.85em; color: var(--color-fg-muted); }
.markdown-body p { margin-top: 0; margin-bottom: 10px; overflow-wrap: anywhere; }
.markdown-body b, .markdown-body strong { font-weight: 600; }
.markdown-body mark {
  background-color: var(--color-attention-subtle);
  color: var(--color-fg-default);
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.markdown-body small { font-size: 90%; }
.markdown-body sub, .markdown-body sup {
  font-size: 75%; line-height: 0; position: relative; vertical-align: baseline;
}
.markdown-body sub { bottom: -0.25em; }
.markdown-body sup { top: -0.5em; }
.markdown-body kbd {
  display: inline-block;
  padding: 3px 5px;
  font: 0.6875em ui-monospace, SFMono-Regular, SF Mono, Menlo, Consolas, Liberation Mono, monospace;
  line-height: 0.91;
  color: var(--color-fg-default);
  vertical-align: middle;
  background-color: var(--color-canvas-subtle);
  border: 1px solid var(--color-border-default);
  border-radius: 6px;
  box-shadow: inset 0 -1px 0 var(--color-border-default);
}
.markdown-body hr {
  box-sizing: content-box;
  border: 0;
  height: 0.25em;
  padding: 0;
  margin: 24px 0;
  background-color: var(--color-border-default);
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.markdown-body ul, .markdown-body ol {
  margin-top: 0; margin-bottom: 16px; padding-left: 2em;
}
.markdown-body ul ul, .markdown-body ul ol,
.markdown-body ol ol, .markdown-body ol ul { margin-bottom: 0; }
.markdown-body ol ol, .markdown-body ul ol { list-style-type: lower-roman; }
.markdown-body ul ul ol, .markdown-body ul ol ol,
.markdown-body ol ul ol, .markdown-body ol ol ol { list-style-type: lower-alpha; }
.markdown-body li + li { margin-top: 0.25em; }
.markdown-body a { color: var(--color-accent-fg); text-decoration: none; }
.markdown-body a:hover { text-decoration: underline; }
.markdown-body code {
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  font-size: 85%;
  background: var(--color-canvas-subtle);
  padding: 0.2em 0.4em; border-radius: 6px;
}
.markdown-body pre {
  background: var(--color-canvas-subtle);
  border: 1px solid var(--color-border-muted);
  border-radius: 6px; padding: 18px 16px; font-size: 85%; line-height: 1.45;
  overflow-x: auto; white-space: pre-wrap; word-wrap: break-word;
  break-inside: avoid;
}
.markdown-body pre code { background: none; padding: 0; font-size: inherit; }
.markdown-body .tok-kw { color: var(--hljs-keyword); }
.markdown-body .tok-cm { color: var(--hljs-comment); font-style: italic; }
.markdown-body .tok-st { color: var(--hljs-string); }
.markdown-body .tok-fn { color: var(--hljs-title); }
.markdown-body .tok-ty { color: var(--hljs-type); }
.markdown-body .tok-nu { color: var(--hljs-number); }
.markdown-body .tok-va { color: var(--hljs-variable); }
.markdown-body .tok-me { color: var(--hljs-keyword); }
.markdown-body blockquote {
  margin: 0 0 1em; padding: 0 1em;
  border-left: 3px solid var(--color-border-default);
  color: var(--color-fg-muted);
}
.markdown-body table {
  border-collapse: collapse; margin-bottom: 1em; max-width: 100%;
}
.markdown-body thead {
  display: table-header-group;
}
.markdown-body tr {
  break-inside: avoid;
  page-break-inside: avoid;
}
.markdown-body .mermaid-error {
  border-left: 4px solid var(--color-danger-fg);
  background: rgba(209, 36, 47, 0.08);
  color: var(--color-danger-fg);
  padding: 0.65rem 0.9rem;
  margin: 1rem 0;
  border-radius: 0 6px 6px 0;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.9em;
  break-inside: avoid;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.markdown-body th, .markdown-body td {
  border: 1px solid var(--color-border-default); padding: 6px 13px;
  font-variant-numeric: tabular-nums;
}
.markdown-body th { font-weight: 600; }
.markdown-body thead tr { background: var(--color-canvas-subtle); }
.markdown-body tbody tr:nth-child(2n) { background: rgba(128,128,128,0.05); }
.markdown-body .diagram-block, .markdown-body .math-display {
  text-align: center; margin: 1.1em 0; break-inside: avoid; overflow-x: auto;
}
.markdown-body .diagram-block svg, .markdown-body .math-display svg {
  max-width: 100%; height: auto;
}
.markdown-body .math-inline svg { vertical-align: middle; }
.markdown-body .markdown-alert {
  --alert-color: var(--color-accent-fg);
  border-left: 3px solid var(--alert-color);
  padding: 0.25rem 0 0.25rem 1rem;
  margin: 1rem 0;
  background: transparent;
  color: inherit;
  break-inside: avoid;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.markdown-body .markdown-alert > :last-child { margin-bottom: 0; }
.markdown-body .markdown-alert > p { margin: 0.45em 0 0; }
.markdown-body .markdown-alert-title {
  display: flex;
  align-items: center;
  gap: 0.45em;
  font-weight: 600;
  line-height: 1.25;
  margin: 0 !important;
  color: var(--alert-color);
}
.markdown-body .markdown-alert-icon {
  flex-shrink: 0;
  width: 1em;
  height: 1em;
  stroke: currentColor;
}
.markdown-body .markdown-alert-note { --alert-color: var(--color-accent-fg); }
.markdown-body .markdown-alert-tip { --alert-color: var(--color-success-fg); }
.markdown-body .markdown-alert-important { --alert-color: var(--color-done-fg); }
.markdown-body .markdown-alert-warning { --alert-color: var(--color-attention-fg); }
.markdown-body .markdown-alert-caution { --alert-color: var(--color-danger-fg); }
.markdown-body ul:has(> .task-list-item) {
  padding-left: 0.25em;
}
.markdown-body .task-list-item {
  list-style: none;
  display: flex;
  align-items: flex-start;
  gap: 0.55em;
  margin: 0.35em 0;
}
.markdown-body .task-list-item .task-body {
  flex: 1;
  min-width: 0;
}
.markdown-body .task-list-item .task-body > p {
  margin: 0;
}
.markdown-body .task-list-item .task-body > p + p {
  margin-top: 0.35em;
}
.markdown-body .task-checkbox {
  appearance: none;
  -webkit-appearance: none;
  flex-shrink: 0;
  width: 1em;
  height: 1em;
  margin: 0.25em 0 0 0;
  border: 1.5px solid var(--color-border-default);
  border-radius: 3px;
  background-color: var(--color-canvas-default);
  opacity: 1 !important;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
  position: relative;
}
.markdown-body .task-checkbox:checked {
  background-color: var(--color-accent-fg);
  border-color: var(--color-accent-fg);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 12 12' fill='none' stroke='%23ffffff' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpolyline points='2.5 6.2 5 8.7 9.5 3.5'/%3E%3C/svg%3E");
  background-size: 0.78em 0.78em;
  background-position: center;
  background-repeat: no-repeat;
}
.markdown-body img { max-width: 100%; border-radius: 6px; }
.markdown-body .frontmatter-panel { margin-bottom: 1.5rem; }
.markdown-body .fm-table th { text-align: left; color: var(--color-fg-muted); width: 10rem; }
@media print {
  .markdown-body { max-width: none; padding: 0; }
}
`
