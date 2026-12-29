package export

import (
	"strings"
	"testing"

	"zenmark/internal/document"
)

func TestRenderHTMLWithMermaidMathAndCallout(t *testing.T) {
	src := `---
title: Demo
---

# Heading

> [!TIP]
> Useful tip.

| A | B |
| --- | --- |
| 1 | 2 |

- [x] Done

Inline $x^2 + 1$ and display:

$$
\frac{a}{b}
$$

` + "```mermaid\nflowchart LR\n  A --> B\n```"

	html := RenderHTML("Demo", src, false)
	checks := []string{
		"<!DOCTYPE html>",
		`<h1 id="heading">Heading</h1>`,
		"markdown-alert-tip",
		"markdown-alert-icon",
		"--alert-color: var(--color-success-fg)",
		"background: transparent",
		"<table>",
		`class="task-checkbox" type="checkbox" checked disabled`,
		`class="task-body"`,
		`.task-checkbox:checked`,
		`print-color-adjust: exact`,
		`display: table-header-group`,
		`break-after: avoid`,
		`.markdown-body h4 { font-size: 1em; }`,
		`.markdown-body h5 { font-size: 0.875em; }`,
		`.markdown-body h6 { font-size: 0.85em;`,
		`.markdown-body kbd {`,
		`.markdown-body mark {`,
		`list-style-type: lower-roman`,
		`font-variant-numeric: tabular-nums`,
		"<svg",
		"diagram-block",
		"math-display",
		"math-inline",
		"fm-table",
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("expected HTML output to contain %q", want)
		}
	}
	if strings.Contains(html, "border-collapse: collapse; margin-bottom: 1em; max-width: 100%; break-inside: avoid;") {
		t.Error("table should allow splitting across PDF pages")
	}
}

func TestExportTitleAndNameFallback(t *testing.T) {
	cases := []struct {
		name      string
		src       string
		wantTitle string
		wantFile  string
	}{
		{"h1-wins", "## Sub\n# Main Title: v1\n### Third", "Main Title: v1", "Main Title- v1"},
		{"h2-fallback", "### Third\n## Section Two", "Section Two", "Section Two"},
		{"h3-fallback", "### Only Three\nParagraph", "Only Three", "Only Three"},
		{"doc-title-fallback", "Just plain text without headings.", "Untitled", "Untitled"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := document.New(tc.src)
			gotTitle, gotFile := exportTitleAndName(doc)
			if gotTitle != tc.wantTitle || gotFile != tc.wantFile {
				t.Fatalf("got (%q, %q), want (%q, %q)", gotTitle, gotFile, tc.wantTitle, tc.wantFile)
			}
		})
	}
}

func TestRenderHTMLMermaidErrorBanner(t *testing.T) {
	html := RenderHTML("Err", "```mermaid\nnot a valid diagram @@@\n```", false)
	if !strings.Contains(html, "mermaid-error") || !strings.Contains(html, "Mermaid Syntax Error") {
		t.Fatalf("expected styled mermaid-error banner in HTML output, got:\n%s", html)
	}
}

func TestRenderHTMLCodeSyntaxHighlighting(t *testing.T) {
	src := "```go\npackage main\n\n// hello\nfunc main() {\n\ts := \"zenmark\"\n\t_ = 42\n}\n```"
	html := RenderHTML("Code", src, false)
	for _, want := range []string{`class="tok-kw"`, `class="tok-cm"`, `class="tok-st"`, `class="tok-nu"`, `--hljs-keyword`} {
		if !strings.Contains(html, want) {
			t.Errorf("expected syntax highlighted HTML to contain %q", want)
		}
	}
}
