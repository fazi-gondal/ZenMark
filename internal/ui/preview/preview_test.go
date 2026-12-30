package preview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"zenmark/internal/files"
)

func TestTransformSubSupForPreview(t *testing.T) {
	in := "H<sub>2</sub>O and E = mc<sup>2</sup>\n```html\n<sup>keep</sup><sub>keep</sub>\n```"
	want := "H$_{2}$O and E = mc$^{2}$\n```html\n<sup>keep</sup><sub>keep</sub>\n```"
	if got := transformSubSupForPreview(in); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDecodeImageSourceNoTypedNil(t *testing.T) {
	src, err := decodeImageSource([]byte("not an image"), false)
	if err == nil {
		t.Fatal("expected error for invalid bitmap")
	}
	if src != nil {
		t.Fatalf("expected untyped nil ImageSource on error, got %T", src)
	}

	src, err = decodeImageSource([]byte("<not svg"), true)
	if err == nil {
		t.Fatal("expected error for invalid SVG")
	}
	if src != nil {
		t.Fatalf("expected untyped nil ImageSource on SVG error, got %T", src)
	}
}

func TestLoadVirtualPNGImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	url := files.StoreVirtualImage(buf.Bytes(), ".png")
	p := &Pane{}
	src, err := p.loadLocalImage(url)
	if err != nil {
		t.Fatalf("loadLocalImage(%s) failed: %v", url, err)
	}
	if src == nil {
		t.Fatalf("loadLocalImage(%s) returned nil", url)
	}
}
