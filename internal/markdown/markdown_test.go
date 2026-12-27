package markdown

import "testing"

func TestHeadings(t *testing.T) {
	src := `# Title

intro

## Section

` + "```" + `
# not a heading
` + "```" + `

### Nested
`
	hs := Headings(src)
	if len(hs) != 3 {
		t.Fatalf("got %d headings: %+v", len(hs), hs)
	}
	if hs[0].Level != 1 || hs[0].Text != "Title" || hs[0].Line != 0 {
		t.Fatalf("h0: %+v", hs[0])
	}
	if hs[1].Level != 2 || hs[1].Text != "Section" {
		t.Fatalf("h1: %+v", hs[1])
	}
	if hs[2].Level != 3 || hs[2].Text != "Nested" {
		t.Fatalf("h2: %+v", hs[2])
	}
}

func TestSlug(t *testing.T) {
	if Slug("Hello World!") != "hello-world" {
		if Slug("Hello World!") != "hello-world" {
			t.Fatalf("slug: %q", Slug("Hello World!"))
		}
	}
}
