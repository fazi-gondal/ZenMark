package icons

import (
	"testing"
)

func TestAllIconsParse(t *testing.T) {
	all := All()
	if len(all) < 50 {
		t.Fatalf("expected rich icon set, got %d icons", len(all))
	}
	for _, name := range all {
		ic, err := Get(name)
		if err != nil {
			t.Errorf("icon %q failed to parse: %v", name, err)
			continue
		}
		if ic == nil {
			t.Errorf("icon %q returned nil SVG", name)
		}
	}
}

func TestUnknownIconError(t *testing.T) {
	if _, err := Get("does-not-exist"); err == nil {
		t.Fatal("expected error for unknown icon")
	}
}
