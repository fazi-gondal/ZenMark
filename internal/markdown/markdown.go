// Package markdown provides UI-agnostic Markdown helpers matching Markpad's
// outline, fold ranges, frontmatter, wikilinks, embeds, callouts, and counts.
package markdown

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Heading is one ATX heading in the source.
type Heading struct {
	Level int
	Text  string
	Line  int // 0-based source line index
	Slug  string
}

// FoldRange represents a collapsible heading section (0-based inclusive lines).
type FoldRange struct {
	StartLine int
	EndLine   int
	Level     int
	Title     string
}

// Counts summarizes document text metrics matching Markpad's status bar.
type Counts struct {
	Words      int
	Characters int
	Lines      int
	ReadMins   int
}

// FrontmatterField represents a single YAML frontmatter key-value entry.
type FrontmatterField struct {
	Key   string
	Value string
	List  []string
	IsArr bool
}

var (
	atxHeading = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	wikiLink   = regexp.MustCompile(`\[\[([^\]|#]+)(?:#([^\]|]+))?(?:\|([^\]]+))?\]\]`)
	calloutRe  = regexp.MustCompile(`(?m)^>\s*\[!(NOTE|TIP|WARNING|IMPORTANT|CAUTION|INFO)\]\s*(.*)$`)
	embedRe    = regexp.MustCompile(`!\[\[([^\]|#]+)(?:\|([^\]]+))?\]\]`)
)

// Headings extracts ATX headings for a table of contents with deduplicated slugs.
func Headings(source string) []Heading {
	lines := strings.Split(source, "\n")
	out := []Heading{}
	seen := map[string]int{}
	inFence := false
	fenceChar := byte(0)

	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if len(trim) >= 3 && (strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~")) {
			ch := trim[0]
			if !inFence {
				inFence = true
				fenceChar = ch
			} else if ch == fenceChar {
				inFence = false
				fenceChar = 0
			}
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
		base := Slug(text)
		slug := base
		if n, dup := seen[base]; dup {
			slug = fmt.Sprintf("%s-%d", base, n)
			seen[base] = n + 1
		} else {
			seen[base] = 1
		}
		out = append(out, Heading{
			Level: len(m[1]),
			Text:  text,
			Line:  i,
			Slug:  slug,
		})
	}
	return out
}

// SectionFoldRanges computes collapsible line ranges for headings.
func SectionFoldRanges(source string) []FoldRange {
	heads := Headings(source)
	if len(heads) == 0 {
		return []FoldRange{}
	}
	lines := strings.Split(source, "\n")
	lastLine := len(lines) - 1
	ranges := make([]FoldRange, 0, len(heads))
	for i, h := range heads {
		end := lastLine
		for j := i + 1; j < len(heads); j++ {
			if heads[j].Level <= h.Level {
				end = heads[j].Line - 1
				break
			}
		}
		if end > h.Line {
			ranges = append(ranges, FoldRange{
				StartLine: h.Line,
				EndLine:   end,
				Level:     h.Level,
				Title:     h.Text,
			})
		}
	}
	return ranges
}

// Count calculates words, characters, lines, and estimated reading time.
func Count(source string) Counts {
	if source == "" {
		return Counts{Lines: 1}
	}
	lines := strings.Count(source, "\n") + 1
	chars := utf8.RuneCountInString(source)
	words := 0
	inWord := false
	for _, r := range source {
		if unicode.IsSpace(r) {
			inWord = false
			continue
		}
		if !inWord {
			words++
			inWord = true
		}
	}
	readMins := 0
	if words > 0 {
		readMins = (words + 199) / 200
	}
	return Counts{
		Words:      words,
		Characters: chars,
		Lines:      lines,
		ReadMins:   readMins,
	}
}

// Slug makes a GitHub-style anchor from heading text.
func Slug(text string) string {
	s := strings.ToLower(text)
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	return out
}

// ParseFrontmatter extracts a top-level YAML frontmatter block if present.
// Returns the parsed fields, the body after the closing ---, and whether frontmatter existed.
func ParseFrontmatter(source string) ([]FrontmatterField, string, bool) {
	norm := strings.ReplaceAll(source, "\r\n", "\n")
	if !strings.HasPrefix(norm, "---\n") {
		return nil, source, false
	}
	endIdx := strings.Index(norm[4:], "\n---")
	if endIdx < 0 {
		return nil, source, false
	}
	raw := norm[4 : 4+endIdx]
	restStart := 4 + endIdx + 4
	if restStart < len(norm) && norm[restStart] == '\n' {
		restStart++
	}
	body := norm[restStart:]
	fields := []FrontmatterField{}
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") && len(fields) > 0 {
			last := &fields[len(fields)-1]
			last.IsArr = true
			last.List = append(last.List, strings.TrimSpace(trimmed[2:]))
			continue
		}
		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colon])
		val := strings.TrimSpace(trimmed[colon+1:])
		if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
			inner := strings.TrimSpace(val[1 : len(val)-1])
			items := []string{}
			if inner != "" {
				for _, p := range strings.Split(inner, ",") {
					items = append(items, strings.Trim(strings.TrimSpace(p), `"'`))
				}
			}
			fields = append(fields, FrontmatterField{Key: key, List: items, IsArr: true})
			continue
		}
		fields = append(fields, FrontmatterField{Key: key, Value: strings.Trim(val, `"'`)})
	}
	return fields, body, true
}

// HeadingCompletionCandidate returns completion items for heading links matching query.
func HeadingCompletionCandidate(source, query string) []Heading {
	q := strings.ToLower(strings.TrimSpace(query))
	heads := Headings(source)
	out := make([]Heading, 0, len(heads))
	for _, h := range heads {
		if q == "" || strings.Contains(strings.ToLower(h.Text), q) || strings.Contains(h.Slug, q) {
			out = append(out, h)
		}
	}
	return out
}

// Wikilink is a [[target]] or [[target#anchor|label]] reference.
type Wikilink struct {
	Target string
	Anchor string
	Label  string
	Start  int
	End    int
}

// Wikilinks finds all wikilink occurrences in source.
func Wikilinks(source string) []Wikilink {
	out := []Wikilink{}
	for _, m := range wikiLink.FindAllStringSubmatchIndex(source, -1) {
		target := source[m[2]:m[3]]
		anchor := ""
		if m[4] >= 0 {
			anchor = source[m[4]:m[5]]
		}
		label := target
		if m[6] >= 0 {
			label = source[m[6]:m[7]]
		} else if anchor != "" {
			label = target + "#" + anchor
		}
		out = append(out, Wikilink{
			Target: target,
			Anchor: anchor,
			Label:  label,
			Start:  m[0],
			End:    m[1],
		})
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
	out := []Embed{}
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
	Kind  string
	Title string
	Line  int
}

// Callouts finds callout markers in the source.
func Callouts(source string) []Callout {
	out := []Callout{}
	for i, line := range strings.Split(source, "\n") {
		m := calloutRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		out = append(out, Callout{
			Kind:  strings.ToUpper(m[1]),
			Title: strings.TrimSpace(m[2]),
			Line:  i,
		})
	}
	return out
}

// ExpandWikilinks replaces [[target|label]] with [label](target.md) outside code fences.
func ExpandWikilinks(source string) string {
	lines := strings.Split(source, "\n")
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
		lines[i] = wikiLink.ReplaceAllStringFunc(line, func(m string) string {
			// Skip image embeds ![[...]]
			if strings.HasPrefix(m, "![[") {
				return m
			}
			sub := wikiLink.FindStringSubmatch(m)
			if sub == nil {
				return m
			}
			target := sub[1]
			anchor := sub[2]
			label := target
			if sub[3] != "" {
				label = sub[3]
			} else if anchor != "" {
				label = target + "#" + anchor
			}
			if !strings.Contains(target, ".") && !strings.HasPrefix(target, "http") {
				target = target + ".md"
			}
			if anchor != "" {
				target = target + "#" + Slug(anchor)
			}
			return "[" + label + "](" + target + ")"
		})
	}
	return strings.Join(lines, "\n")
}
