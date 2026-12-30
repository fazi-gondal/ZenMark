package preview

import "testing"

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
