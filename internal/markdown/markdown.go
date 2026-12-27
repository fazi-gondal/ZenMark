// Package markdown provides UI-agnostic Markdown helpers and Phase-3 extensions.
package markdown

import (
	"regexp"
	"strings"
)

// Heading is one ATX heading in the source.
type Heading struct {
	Level int
	Text  string
	Line  int
	Slug  string
}

var (
	atxHeading = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	wikiLink   = regexp.MustCompile(`\[\[([^\]|#]+)(?:\|([^\]]+))?\]\]`)
	calloutRe  = regexp.MustCompile(`(?m)^>\s*\[!(NOTE|TIP|WARNING|IMPORTANT|CAUTION|INFO)\]\s*(.*)$`)
	embedRe    = regexp.MustCompile(`!\[\[([^\]|#]+)(?:\|([^\]]+))?\]\]`)
)

// Headings extracts ATX headings for a table of contents.
func Headings(source string) []Heading {
	lines := strings.Split(source, "\n")
	var out []Heading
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
		m := atxHeading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text := strings.TrimSpace(m[2])
		out = append(out, Heading{Level: len(m[1]), Text: text, Line: i, Slug: Slug(text)})
	}
	return out
}

// Slug makes a GitHub-style anchor from heading text.
func Slug(text string) string {
	s := strings.ToLower(text)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// Wikilink is a [[target]] or [[target|label]] reference.
type Wikilink struct {
	Target string
	Label  string
	Start  int
	End    int
}

// Wikilinks finds all wikilink occurrences in source.
func Wikilinks(source string) []Wikilink {
	var out []Wikilink
	for _, m := range wikiLink.FindAllStringSubmatchIndex(source, -1) {
		target := source[m[2]:m[3]]
		label := target
		if m[4] >= 0 {
			label = source[m[4]:m[5]]
		}
		out = append(out, Wikilink{Target: target, Label: label, Start: m[0], End: m[1]})
	}
	return out
}

// Embed is an ![[file]] style embed.
type Embed struct {
	Target string
	Alias  string
	Start  int
	End    int
}

// Embeds finds ![[...]] embeds.
func Embeds(source string) []Embed {
	var out []Embed
	for _, m := range embedRe.FindAllStringSubmatchIndex(source, -1) {
		target := source[m[2]:m[3]]
		alias := ""
		if m[4] >= 0 {
			alias = source[m[4]:m[5]]
		}
		out = append(out, Embed{Target: target, Alias: alias, Start: m[0], End: m[1]})
	}
	return out
}

// Callout is a GFM/Obsidian-style alert quote.
type Callout struct {
	Kind    string
	Title   string
	Line    int
}

// Callouts finds callout markers in the source.
func Callouts(source string) []Callout {
	var out []Callout
	for i, line := range strings.Split(source, "\n") {
		m := calloutRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		out = append(out, Callout{Kind: strings.ToUpper(m[1]), Title: strings.TrimSpace(m[2]), Line: i})
	}
	return out
}

// ExpandWikilinks replaces [[target|label]] with [label](target.md) for export.
func ExpandWikilinks(source string) string {
	return wikiLink.ReplaceAllStringFunc(source, func(m string) string {
		sub := wikiLink.FindStringSubmatch(m)
		if sub == nil {
			return m
		}
		target, label := sub[1], sub[1]
		if sub[2] != "" {
			label = sub[2]
		}
		if !strings.Contains(target, ".") && !strings.HasPrefix(target, "http") {
			target = target + ".md"
		}
		return "[" + label + "](" + target + ")"
	})
}

// SimpleHTML is a minimal HTML export for offline sharing.
func SimpleHTML(title, source string) string {
	body := ExpandWikilinks(source)
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\">\n<title>")
	b.WriteString(escape(title))
	b.WriteString("</title>\n<style>\n")
	b.WriteString(`body{font-family:system-ui,sans-serif;line-height:1.6;max-width:48rem;margin:2rem auto;padding:0 1.25rem}
pre{background:#f6f8fa;padding:1rem;overflow:auto;border-radius:6px}
code{font-family:ui-monospace,monospace;font-size:.9em}
blockquote{border-left:4px solid #d0d7de;margin:0;padding:.25rem 1rem;color:#656d76}
.callout{border-left:4px solid #0969da;background:#ddf4ff;padding:.75rem 1rem;margin:1rem 0;border-radius:6px}
@media(prefers-color-scheme:dark){body{background:#0d1117;color:#e6edf3}pre{background:#161b22}
blockquote{border-color:#30363d;color:#8b949e}.callout{background:#0d419d33;border-color:#2f81f7}}
`)
	b.WriteString("</style></head><body>\n<pre class=\"source\">")
	b.WriteString(escape(body))
	b.WriteString("</pre>\n</body></html>\n")
	return b.String()
}

func escape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
