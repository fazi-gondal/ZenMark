package export

import (
	"strings"
	"testing"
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
}
