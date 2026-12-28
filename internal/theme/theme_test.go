package theme

import (
	"testing"
)

func TestBuiltinThemes(t *testing.T) {
	light := Light()
	dark := Dark()
	if light.Dark {
		t.Fatal("expected light theme Dark=false")
	}
	if !dark.Dark {
		t.Fatal("expected dark theme Dark=true")
	}
	if light.Background != "#FDFDFD" {
		t.Fatalf("unexpected light background %q", light.Background)
	}
	if dark.Background != "#181818" {
		t.Fatalf("unexpected dark background %q", dark.Background)
	}

	mg := light.ToMyGoTheme()
	if mg == nil || mg.FontSize <= 0 {
		t.Fatal("expected valid MyGo theme")
	}
	md := dark.ToMarkdownTheme(MarkdownOptions{FontSize: 16, LineHeight: 1.5, AlternatingTableRows: true, ZoomPercent: 125})
	if md == nil || md.FontSize != 20 {
		t.Fatalf("expected zoomed font size 20, got %v", md.FontSize)
	}
	for i, h := range md.Headings {
		if h.Rule {
			t.Errorf("expected H%d to have no automatic horizontal rule", i+1)
		}
	}
}

func TestParseVSCodeThemeAndSanitize(t *testing.T) {
	raw := `{
		// Comment allowed in JSONC
		"name": "Nord Test",
		"type": "dark",
		"colors": {
			"editor.background": "#2e3440",
			"editor.foreground": "#d8dee9",
			"textLink.foreground": "#88c0d0",
			"evil.injection": "#fff; } * { display: none }"
		},
		"tokenColors": [
			{
				"scope": ["markup.heading.markdown", "markup.bold"],
				"settings": { "foreground": "#81a1c1" }
			}
		]
	}`

	got, err := ParseVSCodeTheme(raw, "fallback")
	if err != nil {
		t.Fatalf("ParseVSCodeTheme failed: %v", err)
	}
	if got.Name != "Nord Test" {
		t.Fatalf("expected name Nord Test, got %q", got.Name)
	}
	if !got.Dark {
		t.Fatal("expected dark theme")
	}
	if got.Background != "#2e3440" {
		t.Fatalf("expected background #2e3440, got %q", got.Background)
	}
	if got.Accent != "#88c0d0" {
		t.Fatalf("expected accent #88c0d0, got %q", got.Accent)
	}
	if got.MarkdownKinds.Heading != "#81a1c1" {
		t.Fatalf("expected heading color #81a1c1, got %q", got.MarkdownKinds.Heading)
	}
	if got.MarkdownKinds.Strong != "#81a1c1" {
		t.Fatalf("expected strong color #81a1c1, got %q", got.MarkdownKinds.Strong)
	}

	sanitized := SanitizeThemeColors(map[string]any{
		"ok":   "#abc",
		"bad":  "red; } body { display: none }",
		"num":  123,
		"rgba": "#11223344",
	})
	if len(sanitized) != 2 {
		t.Fatalf("expected 2 safe colors, got %d: %v", len(sanitized), sanitized)
	}
}
