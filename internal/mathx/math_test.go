package mathx

import (
	"bytes"
	"testing"

	"github.com/caelyreth/untie"
	"github.com/egoist/mygo/ui"
)

func TestEmbeddedFontReady(t *testing.T) {
	if !Ready() {
		t.Fatal("expected embedded STIX Two Math font to initialize untie renderer")
	}
	if FontName() != "stix-two-math" {
		t.Fatalf("unexpected font name: %q", FontName())
	}
}

func TestRenderDisplayAndInlineSVG(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		display bool
		dialect untie.Dialect
	}{
		{"euler-inline", `e^{i\pi} + 1 = 0`, false, untie.TeX},
		{"gaussian-display", `\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}`, true, untie.TeX},
		{"fraction-matrix", `\begin{pmatrix} a & b \\ c & d \end{pmatrix} = \frac{1}{2}`, true, untie.TeX},
		{"dark-mode", `\sum_{n=1}^{\infty} \frac{1}{n^2} = \frac{\pi^2}{6}`, true, untie.TeX},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := RenderSVGWithDialect(tc.src, tc.display, 18, tc.name == "dark-mode", tc.dialect)
			if out.Err != "" {
				t.Fatalf("unexpected error: %s", out.Err)
			}
			if !bytes.Contains(out.SVG, []byte("<svg")) {
				t.Fatalf("expected SVG output, got %q", string(out.SVG[:min(80, len(out.SVG))]))
			}
			if out.Width <= 0 || out.Height <= 0 {
				t.Fatalf("expected positive bounds, got %vx%v", out.Width, out.Height)
			}
			if _, err := ui.ParseSVG(out.SVG); err != nil {
				t.Fatalf("MyGo ui.ParseSVG failed on untie SVG: %v", err)
			}
		})
	}
}

func TestRenderBitmapFallback(t *testing.T) {
	img, _, err := RenderBitmap(`x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`, true, 16, 2, false)
	if err != nil {
		t.Fatalf("RenderBitmap failed: %v", err)
	}
	if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		t.Fatalf("expected positive image bounds, got %v", img.Bounds())
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
