// Package theme defines ZenMark's Markpad-matched design tokens, syntax colors,
// Markdown typography, and VS Code theme JSON importer.
package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// SyntaxPalette holds code highlighting colors matching Markpad's --hljs-* vars.
type SyntaxPalette struct {
	Background string `json:"background"`
	Comment    string `json:"comment"`
	Keyword    string `json:"keyword"`
	String     string `json:"string"`
	Title      string `json:"title"`
	Variable   string `json:"variable"`
	Type       string `json:"type"`
}

// MarkdownPalette holds construct colors imported from VS Code themes.
type MarkdownPalette struct {
	Heading string `json:"heading,omitempty"`
	Strong  string `json:"strong,omitempty"`
	Emph    string `json:"emph,omitempty"`
	Code    string `json:"code,omitempty"`
	Link    string `json:"link,omitempty"`
	Strike  string `json:"strike,omitempty"`
	Quote   string `json:"quote,omitempty"`
}

// Theme is a color and typography pack matching Markpad's CSS custom properties.
type Theme struct {
	Name          string          `json:"name"`
	Dark          bool            `json:"dark"`
	Background    string          `json:"background"`
	Surface       string          `json:"surface"`
	Overlay       string          `json:"overlay"`
	TabActive     string          `json:"tabActive"`
	Text          string          `json:"text"`
	Muted         string          `json:"muted"`
	Subtle        string          `json:"subtle"`
	Accent        string          `json:"accent"`
	AccentEmph    string          `json:"accentEmphasis"`
	Success       string          `json:"success"`
	Attention     string          `json:"attention"`
	AttentionBg   string          `json:"attentionBg"`
	Danger        string          `json:"danger"`
	Done          string          `json:"done"`
	Border        string          `json:"border"`
	BorderMuted   string          `json:"borderMuted"`
	WindowBorder  string          `json:"windowBorder"`
	NeutralMuted  string          `json:"neutralMuted"`
	FontSize      float32         `json:"fontSize"`
	LineHeight    float32         `json:"lineHeight"`
	Syntax        SyntaxPalette   `json:"syntax"`
	MarkdownKinds MarkdownPalette `json:"markdownKinds"`
}

// Light returns Markpad's exact default light theme tokens from src/styles.css.
func Light() Theme {
	return Theme{
		Name:         "Markpad Light",
		Dark:         false,
		Background:   "#FDFDFD",
		Surface:      "#f6f8fa",
		Overlay:      "#FDFDFD",
		TabActive:    "#dee1e6",
		Text:         "#1f2328",
		Muted:        "#656d76",
		Subtle:       "#6e7781",
		Accent:       "#0969da",
		AccentEmph:   "#0969da",
		Success:      "#1a7f37",
		Attention:    "#9a6700",
		AttentionBg:  "#fff8c5",
		Danger:       "#d1242f",
		Done:         "#8250df",
		Border:       "#d0d7de",
		BorderMuted:  "#d8dee4",
		WindowBorder: "#B5B5B5",
		NeutralMuted: "#f0f1f2",
		FontSize:     14,
		LineHeight:   1.5,
		Syntax: SyntaxPalette{
			Background: "#f6f8fa",
			Comment:    "#6e7781",
			Keyword:    "#cf222e",
			String:     "#0a3069",
			Title:      "#953800",
			Variable:   "#953800",
			Type:       "#953800",
		},
	}
}

// Dark returns Markpad's exact default dark theme tokens from src/styles.css.
func Dark() Theme {
	return Theme{
		Name:         "Markpad Dark",
		Dark:         true,
		Background:   "#181818",
		Surface:      "#222222",
		Overlay:      "#2d2e30",
		TabActive:    "#2d2e30",
		Text:         "#e6edf3",
		Muted:        "#848d97",
		Subtle:       "#6e7681",
		Accent:       "#4390fc",
		AccentEmph:   "#3781f0",
		Success:      "#3fb950",
		Attention:    "#d29922",
		AttentionBg:  "#3b2e13",
		Danger:       "#f85149",
		Done:         "#a371f7",
		Border:       "#30363d",
		BorderMuted:  "#21262d",
		WindowBorder: "#3E3E3E",
		NeutralMuted: "#282828",
		FontSize:     14,
		LineHeight:   1.5,
		Syntax: SyntaxPalette{
			Background: "#0d1117",
			Comment:    "#8b949e",
			Keyword:    "#ff7b72",
			String:     "#a5d6ff",
			Title:      "#d2a8ff",
			Variable:   "#ffa657",
			Type:       "#ff7b72",
		},
	}
}

// Builtin returns ZenMark's built-in themes.
func Builtin() []Theme {
	return []Theme{
		Light(),
		Dark(),
		{
			Name:         "Sepia",
			Dark:         false,
			Background:   "#f4ecd8",
			Surface:      "#ebe3cf",
			Overlay:      "#f4ecd8",
			TabActive:    "#dfd4ba",
			Text:         "#5b4636",
			Muted:        "#7a6a5a",
			Subtle:       "#8c7b6a",
			Accent:       "#8b5e3c",
			AccentEmph:   "#734c30",
			Success:      "#4d7c3f",
			Attention:    "#9a6700",
			AttentionBg:  "#efe2b8",
			Danger:       "#b23a2f",
			Done:         "#72538a",
			Border:       "#d4c4a8",
			BorderMuted:  "#dfd2ba",
			WindowBorder: "#c4b498",
			NeutralMuted: "#e5dcc5",
			FontSize:     15,
			LineHeight:   1.65,
			Syntax: SyntaxPalette{
				Background: "#ebe3cf",
				Comment:    "#8c7b6a",
				Keyword:    "#9c3a2b",
				String:     "#4d6e3f",
				Title:      "#7d5428",
				Variable:   "#7d5428",
				Type:       "#7d5428",
			},
		},
	}
}

// ColorOr parses a CSS hex color, falling back to fallback if invalid or empty.
func ColorOr(hexStr, fallback string) s.Color {
	c := strings.TrimSpace(hexStr)
	if isHexColor(c) {
		return s.Hex(normalizeHex(c))
	}
	return s.Hex(fallback)
}

func normalizeHex(h string) string {
	h = strings.TrimSpace(h)
	if len(h) == 4 && strings.HasPrefix(h, "#") {
		return "#" + string([]byte{h[1], h[1], h[2], h[2], h[3], h[3]})
	}
	if len(h) == 9 && strings.HasPrefix(h, "#") {
		return h[:7]
	}
	return h
}

// ToMyGoTheme converts this Theme into a MyGo *ui.Theme matching Markpad chrome.
func (t Theme) ToMyGoTheme() *ui.Theme {
	bg := ColorOr(t.Background, "#FDFDFD")
	surface := ColorOr(t.Surface, "#f6f8fa")
	border := ColorOr(t.Border, "#d0d7de")
	text := ColorOr(t.Text, "#1f2328")
	muted := ColorOr(t.Muted, "#656d76")
	accent := ColorOr(t.Accent, "#0969da")
	accentHover := ColorOr(t.AccentEmph, "#0969da")
	danger := ColorOr(t.Danger, "#d1242f")
	warning := ColorOr(t.Attention, "#9a6700")
	success := ColorOr(t.Success, "#1a7f37")
	hoverBg := ColorOr(t.NeutralMuted, "#f0f1f2")
	tabActive := ColorOr(t.TabActive, "#dee1e6")

	fontSize := t.FontSize
	if fontSize <= 0 {
		fontSize = 14
	}

	return &ui.Theme{
		Dark:              t.Dark,
		Background:        bg,
		Surface:           surface,
		SurfaceHover:      hoverBg,
		SurfacePressed:    tabActive,
		Border:            border,
		Text:              text,
		TextMuted:         muted,
		Accent:            accent,
		AccentHover:       accentHover,
		AccentPressed:     accentHover,
		AccentText:        s.Hex("#FFFFFF"),
		Danger:            danger,
		Warning:           warning,
		Success:           success,
		Selection:         s.RGBA(78, 179, 226, 0.25),
		Focus:             accent,
		FocusRingWidth:    2,
		FocusRingOffset:   1,
		ScrollbarWidth:    8,
		Inverse:           text,
		InverseText:       bg,
		MenuHighlight:     hoverBg,
		MenuHighlightText: text,
		Radius:            6,
		FontSize:          fontSize,
	}
}

// MarkdownOptions configures preview typography from settings + active theme.
type MarkdownOptions struct {
	FontSize             float32
	LineHeight           float32
	FontFamily           string
	CodeFontFamily       string
	AlternatingTableRows bool
	ZoomPercent          float32
}

// ToMarkdownTheme builds a MyGo *markdown.Theme matching Markpad's GitHub styling.
func (t Theme) ToMarkdownTheme(opts MarkdownOptions) *markdown.Theme {
	baseSize := opts.FontSize
	if baseSize <= 0 {
		baseSize = 16
	}
	if opts.ZoomPercent > 0 {
		baseSize = baseSize * (opts.ZoomPercent / 100.0)
	}
	lineHeight := opts.LineHeight
	if lineHeight <= 0 {
		lineHeight = 1.5
	}

	textCol := ColorOr(t.Text, "#1f2328")
	mutedCol := ColorOr(t.Muted, "#656d76")
	linkCol := ColorOr(t.Accent, "#0969da")
	borderCol := ColorOr(t.Border, "#d0d7de")
	borderMuted := ColorOr(t.BorderMuted, "#d8dee4")
	codeBg := ColorOr(t.Syntax.Background, "#f6f8fa")
	markBg := ColorOr(t.AttentionBg, "#fff8c5")
	quoteText := mutedCol
	quoteBar := borderCol
	strongCol := textCol

	if t.MarkdownKinds.Link != "" {
		linkCol = ColorOr(t.MarkdownKinds.Link, t.Accent)
	}
	if t.MarkdownKinds.Strong != "" {
		strongCol = ColorOr(t.MarkdownKinds.Strong, t.Text)
	}
	if t.MarkdownKinds.Quote != "" {
		quoteText = ColorOr(t.MarkdownKinds.Quote, t.Muted)
	}
	headingCol := textCol
	if t.MarkdownKinds.Heading != "" {
		headingCol = ColorOr(t.MarkdownKinds.Heading, t.Text)
	}

	var stripeCol s.Color
	if opts.AlternatingTableRows {
		if t.Dark {
			stripeCol = s.RGBA(255, 255, 255, 0.04)
		} else {
			stripeCol = s.RGBA(0, 0, 0, 0.03)
		}
	}

	tableHeaderBg := ColorOr(t.Surface, "#f6f8fa")
	alerts := [5]s.Color{
		ColorOr(t.Accent, "#0969da"),    // Note
		ColorOr(t.Success, "#1a7f37"),   // Tip
		ColorOr(t.Done, "#8250df"),      // Important
		ColorOr(t.Attention, "#9a6700"), // Warning
		ColorOr(t.Danger, "#d1242f"),    // Caution
	}

	return &markdown.Theme{
		FontSize:            baseSize,
		Font:                opts.FontFamily,
		CodeFont:            opts.CodeFontFamily,
		LineHeight:          lineHeight,
		CodeLineHeight:      1.45,
		Text:                textCol,
		Muted:               mutedCol,
		Link:                linkCol,
		Strong:              strongCol,
		StrongWeight:        s.Semibold,
		Code:                ColorOr(t.MarkdownKinds.Code, t.Text),
		CodeBackground:      ColorOr(t.NeutralMuted, "#f0f1f2"),
		CodeSize:            0.875,
		InlineCodeSize:      0.85,
		InlineCodeMargin:    0.1,
		InlineCodePadding:   0.25,
		BlockSpacing:        0.9,
		ItemSpacing:         0.25,
		ListIndent:          1.8,
		QuoteBar:            quoteBar,
		QuoteText:           quoteText,
		QuoteBarWidth:       3,
		Alerts:              alerts,
		Rule:                borderMuted,
		CodeBlockBackground: codeBg,
		CodeBlockBorder:     borderMuted,
		CodeBlockRadius:     6,
		CodeBlockPadding:    0.9,
		TableBorder:         borderCol,
		TableHeader:         tableHeaderBg,
		TableStripe:         stripeCol,
		TableCellPadding:    [2]float32{0.75, 0.45},
		TableMaxColumn:      26,
		Mark:                markBg,
		Checkbox:            linkCol,
		Headings: [6]markdown.HeadingStyle{
			{Size: 2.0, Weight: s.Semibold, Color: headingCol, Top: 0.9, Bottom: 0.45, Rule: false},
			{Size: 1.5, Weight: s.Semibold, Color: headingCol, Top: 1.1, Bottom: 0.4, Rule: false},
			{Size: 1.25, Weight: s.Semibold, Color: headingCol, Top: 1.0, Bottom: 0.35},
			{Size: 1.0, Weight: s.Semibold, Color: headingCol, Top: 0.9, Bottom: 0.3},
			{Size: 0.875, Weight: s.Semibold, Color: headingCol, Top: 0.85, Bottom: 0.25},
			{Size: 0.85, Weight: s.Semibold, Color: mutedCol, Top: 0.85, Bottom: 0.25},
		},
	}
}

// --- VS Code Theme JSON Importer (ported from Markpad src/lib/utils/theme.ts) ---

var (
	hexColorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	jsonCommRe = regexp.MustCompile(`\\"|"(?:\\"|[^"])*"|(//[^\n]*|/\*[\s\S]*?\*/)`)
)

func isHexColor(v string) bool {
	return hexColorRe.MatchString(strings.TrimSpace(v))
}

// SanitizeThemeColors keeps only valid hex color literals from a theme colors map.
func SanitizeThemeColors(colors map[string]any) map[string]string {
	out := make(map[string]string, len(colors))
	for k, v := range colors {
		str, ok := v.(string)
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(str)
		if isHexColor(trimmed) {
			out[k] = trimmed
		}
	}
	return out
}

type vscodeThemeDoc struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Colors      map[string]any `json:"colors"`
	TokenColors []struct {
		Scope    any `json:"scope"`
		Settings struct {
			Foreground string `json:"foreground"`
			FontStyle  string `json:"fontStyle"`
		} `json:"settings"`
	} `json:"tokenColors"`
}

var markdownScopeAliases = []struct {
	prefix string
	kind   string
}{
	{"markup.bold", "strong"},
	{"markup.italic", "emph"},
	{"markup.inline.raw", "code"},
	{"markup.raw.inline", "code"},
	{"markup.underline.link", "link"},
	{"markup.heading", "heading"},
	{"entity.name.section", "heading"},
	{"markup.strikethrough", "strike"},
	{"markup.quote", "quote"},
}

// ParseVSCodeTheme parses a VS Code JSON/JSONC theme string into a ZenMark Theme.
func ParseVSCodeTheme(raw string, fallbackName string) (Theme, error) {
	cleaned := jsonCommRe.ReplaceAllStringFunc(raw, func(match string) string {
		if strings.HasPrefix(match, "//") || strings.HasPrefix(match, "/*") {
			return ""
		}
		return match
	})
	var doc vscodeThemeDoc
	if err := json.Unmarshal([]byte(cleaned), &doc); err != nil {
		return Theme{}, err
	}

	isDark := strings.ToLower(doc.Type) != "light"
	base := Light()
	if isDark {
		base = Dark()
	}
	name := strings.TrimSpace(doc.Name)
	if name == "" {
		name = fallbackName
	}
	if name == "" {
		name = "Imported Theme"
	}
	base.Name = name
	base.Dark = isDark

	colors := SanitizeThemeColors(doc.Colors)
	pick := func(fallback string, keys ...string) string {
		for _, k := range keys {
			if v, ok := colors[k]; ok {
				return v
			}
		}
		return fallback
	}

	base.Background = pick(base.Background, "editor.background", "window.background", "sideBar.background")
	base.Surface = pick(base.Surface, "sideBar.background", "editorWidget.background")
	base.Overlay = pick(base.Overlay, "editorWidget.background", "dropdown.background", "sideBar.background")
	base.TabActive = pick(base.TabActive, "tab.activeBackground", "editorGroupHeader.tabsBackground")
	base.Text = pick(base.Text, "editor.foreground", "sideBar.foreground", "foreground")
	base.Muted = pick(base.Muted, "descriptionForeground", "tab.inactiveForeground")
	base.Subtle = pick(base.Subtle, "disabledForeground", "descriptionForeground")
	base.Border = pick(base.Border, "activityBar.border", "editorGroup.border", "focusBorder")
	base.BorderMuted = pick(base.BorderMuted, "sideBarSectionHeader.border", "widget.border")
	base.WindowBorder = pick(base.WindowBorder, "titleBar.activeBackground", "editorGroup.border")
	base.NeutralMuted = pick(base.NeutralMuted, "button.secondaryBackground", "list.hoverBackground")
	base.Accent = pick(base.Accent, "textLink.foreground", "button.background", "focusBorder")
	base.AccentEmph = pick(base.AccentEmph, "textLink.activeForeground", "button.hoverBackground")
	base.Success = pick(base.Success, "terminal.ansiGreen", "gitDecoration.addedResourceForeground")
	base.Attention = pick(base.Attention, "terminal.ansiYellow", "gitDecoration.modifiedResourceForeground")
	base.Danger = pick(base.Danger, "terminal.ansiRed", "gitDecoration.deletedResourceForeground")
	base.Done = pick(base.Done, "terminal.ansiMagenta")

	base.Syntax = SyntaxPalette{
		Background: base.Surface,
		Comment:    base.Muted,
		Keyword:    base.Accent,
		String:     base.Success,
		Title:      base.Attention,
		Variable:   base.Text,
		Type:       base.Text,
	}

	for _, tc := range doc.TokenColors {
		fg := strings.TrimSpace(tc.Settings.Foreground)
		if !isHexColor(fg) {
			continue
		}
		scopes := extractScopes(tc.Scope)
		for _, sc := range scopes {
			for _, alias := range markdownScopeAliases {
				if sc == alias.prefix || strings.HasPrefix(sc, alias.prefix+".") {
					switch alias.kind {
					case "heading":
						base.MarkdownKinds.Heading = fg
					case "strong":
						base.MarkdownKinds.Strong = fg
					case "emph":
						base.MarkdownKinds.Emph = fg
					case "code":
						base.MarkdownKinds.Code = fg
					case "link":
						base.MarkdownKinds.Link = fg
					case "strike":
						base.MarkdownKinds.Strike = fg
					case "quote":
						base.MarkdownKinds.Quote = fg
					}
				}
			}
		}
	}

	return base, nil
}

func extractScopes(raw any) []string {
	var parts []string
	switch v := raw.(type) {
	case string:
		parts = append(parts, strings.Split(v, ",")...)
	case []any:
		for _, item := range v {
			if str, ok := item.(string); ok {
				parts = append(parts, strings.Split(str, ",")...)
			}
		}
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// RelativeLuminance returns WCAG relative luminance (0–1) of a hex color.
func RelativeLuminance(hexStr string) float64 {
	h := strings.TrimPrefix(normalizeHex(hexStr), "#")
	if len(h) != 6 {
		return 0.5
	}
	parse := func(part string) float64 {
		v, err := strconv.ParseUint(part, 16, 8)
		if err != nil {
			return 0.5
		}
		return float64(v) / 255.0
	}
	r := parse(h[0:2])
	g := parse(h[2:4])
	b := parse(h[4:6])
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// LoadFile reads a theme JSON file (supports both ZenMark native and VS Code format).
func LoadFile(path string) (Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Theme{}, err
	}
	fallback := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	// Check for VS Code format first.
	var probe struct {
		Colors      map[string]any `json:"colors"`
		TokenColors []any          `json:"tokenColors"`
	}
	if json.Unmarshal(data, &probe) == nil && (len(probe.Colors) > 0 || len(probe.TokenColors) > 0) {
		return ParseVSCodeTheme(string(data), fallback)
	}
	var t Theme
	if err := json.Unmarshal(data, &t); err != nil {
		return Theme{}, err
	}
	if t.Name == "" {
		t.Name = fallback
	}
	return t, nil
}

// SaveFile writes a theme JSON file atomically.
func SaveFile(path string, t Theme) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Dir is the user themes directory.
func Dir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "zenmark", "themes")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// ListUser loads all *.json themes from Dir.
func ListUser() []Theme {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return nil
	}
	out := []Theme{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		t, err := LoadFile(filepath.Join(Dir(), e.Name()))
		if err != nil {
			continue
		}
		out = append(out, t)
	}
	return out
}

// Find returns the named theme from builtins or user themes, falling back to Light or Dark.
func Find(name string, preferDark bool) Theme {
	if name != "" {
		for _, t := range Builtin() {
			if strings.EqualFold(t.Name, name) {
				return t
			}
		}
		for _, t := range ListUser() {
			if strings.EqualFold(t.Name, name) {
				return t
			}
		}
	}
	if preferDark {
		return Dark()
	}
	return Light()
}
