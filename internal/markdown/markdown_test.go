package markdown

import (
	"testing"
)

func TestHeadingsAndDuplicateSlugs(t *testing.T) {
	src := "# Title\n\n## Setup\n\n```md\n# Not a heading\n```\n\n## Setup\n### Deep"
	h := Headings(src)
	if len(h) != 4 {
		t.Fatalf("expected 4 headings, got %d: %+v", len(h), h)
	}
	if h[1].Slug != "setup" {
		t.Fatalf("expected first slug 'setup', got %q", h[1].Slug)
	}
	if h[2].Slug != "setup-1" {
		t.Fatalf("expected second slug 'setup-1', got %q", h[2].Slug)
	}
	if h[3].Level != 3 || h[3].Text != "Deep" {
		t.Fatalf("unexpected h3: %+v", h[3])
	}
}

func TestSectionFoldRanges(t *testing.T) {
	src := "# A\nline1\n## A1\nline2\n# B\nline3"
	ranges := SectionFoldRanges(src)
	if len(ranges) != 3 {
		t.Fatalf("expected 3 ranges, got %d: %+v", len(ranges), ranges)
	}
	if ranges[0].StartLine != 0 || ranges[0].EndLine != 3 {
		t.Fatalf("unexpected range[0]: %+v", ranges[0])
	}
	if ranges[1].StartLine != 2 || ranges[1].EndLine != 3 {
		t.Fatalf("unexpected range[1]: %+v", ranges[1])
	}
	if ranges[2].StartLine != 4 || ranges[2].EndLine != 5 {
		t.Fatalf("unexpected range[2]: %+v", ranges[2])
	}
}

func TestCount(t *testing.T) {
	c := Count("Hello world\nSecond line")
	if c.Words != 4 || c.Lines != 2 || c.ReadMins != 1 {
		t.Fatalf("unexpected counts: %+v", c)
	}
}

func TestParseFrontmatter(t *testing.T) {
	src := "---\ntitle: ZenMark Guide\ntags: [go, markdown]\nauthor: Dev\n---\n# Hello\nBody"
	fields, body, ok := ParseFrontmatter(src)
	if !ok {
		t.Fatal("expected frontmatter detected")
	}
	if len(fields) != 3 {
		t.Fatalf("expected 3 fields, got %d: %+v", len(fields), fields)
	}
	if fields[0].Key != "title" || fields[0].Value != "ZenMark Guide" {
		t.Fatalf("unexpected field[0]: %+v", fields[0])
	}
	if !fields[1].IsArr || len(fields[1].List) != 2 {
		t.Fatalf("unexpected tags field: %+v", fields[1])
	}
	if body != "# Hello\nBody" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestWikilinksCalloutsEmbeds(t *testing.T) {
	src := "See [[Guide#Install|Install Guide]] and ![[diagram.png]].\n> [!TIP] Great\n"
	w := Wikilinks(src)
	if len(w) < 1 || w[0].Target != "Guide" || w[0].Anchor != "Install" || w[0].Label != "Install Guide" {
		t.Fatalf("unexpected wikilinks: %+v", w)
	}
	e := Embeds(src)
	if len(e) != 1 || e[0].Target != "diagram.png" {
		t.Fatalf("unexpected embeds: %+v", e)
	}
	c := Callouts(src)
	if len(c) != 1 || c[0].Kind != "TIP" || c[0].Title != "Great" {
		t.Fatalf("unexpected callouts: %+v", c)
	}
	exp := ExpandWikilinks("Open [[Notes]]")
	if exp != "Open [Notes](Notes.md)" {
		t.Fatalf("unexpected expand: %q", exp)
	}
}
