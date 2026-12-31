package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"zenmark/internal/app"
	"zenmark/internal/settings"
)

func TestLayoutSplitScrollAndViewModes(t *testing.T) {
	a := app.New()
	a.Settings.SetViewMode(settings.ViewSplit)
	a.Settings.SetSplitRatio(0.5)
	a.NewDocument()
	longMD := "# Scroll Test Heading\n\n"
	for range 40 {
		longMD += "Paragraph line to verify split preview scrolling.\n\n"
	}
	a.Doc.Buffer().Reset(longMD)

	tt := ui.NewTester(a.View, 1200, 720)
	defer tt.Close()

	// 1. Check split ratio on first open
	eb, ok := tt.Find("Code editor")
	if !ok {
		t.Fatal("editor element not found in initial split view")
	}
	t.Logf("Split mode editor bounds: x=%v y=%v w=%v h=%v", eb.X, eb.Y, eb.W, eb.H)
	if eb.W < 450 || eb.W > 750 {
		t.Errorf("expected split editor width ~600 (50%% of 1200), got %v", eb.W)
	}
	if eb.H > 720 {
		t.Errorf("expected editor height bounded by window <=720, got %v", eb.H)
	}

	// Check preview heading before/after wheel in SPLIT mode
	if bBefore, ok := tt.Find("Scroll Test Heading"); ok {
		t.Logf("Split preview heading before wheel: x=%v y=%v w=%v h=%v", bBefore.X, bBefore.Y, bBefore.W, bBefore.H)
		tt.Wheel(ui.Point{X: 900, Y: 360}, 0, 300, false, 0)
		if bAfter, ok := tt.Find("Scroll Test Heading"); ok {
			t.Logf("Split preview heading after wheel: x=%v y=%v w=%v h=%v", bAfter.X, bAfter.Y, bAfter.W, bAfter.H)
			if bAfter.Y >= bBefore.Y {
				t.Errorf("expected split preview heading to scroll up (y < %v), got y=%v", bBefore.Y, bAfter.Y)
			}
		}
	}

	// 2. Check switching to full editor mode (ViewEdit) via UI click
	btnEdit, ok := tt.Find("Editor only")
	t.Logf("Editor only button found=%v bounds=%+v", ok, btnEdit)
	tt.Click("Editor only")
	t.Logf("After click 'Editor only': settings.GetViewMode()=%s", a.Settings.GetViewMode())
	ebEdit, ok := tt.Find("Code editor")
	if !ok {
		t.Fatal("editor element not found after clicking 'Editor only'")
	}
	t.Logf("ViewEdit mode editor bounds: x=%v y=%v w=%v h=%v", ebEdit.X, ebEdit.Y, ebEdit.W, ebEdit.H)
	if ebEdit.W < 1000 {
		t.Errorf("expected full editor width >=1000, got %v", ebEdit.W)
	}

	// 3. Check switching to full preview mode (ViewPreview)
	tt.Click("Preview only")
	t.Logf("After click 'Preview only': settings.GetViewMode()=%s", a.Settings.GetViewMode())
	if _, ok := tt.Find("Code editor"); ok {
		t.Errorf("expected editor hidden in ViewPreview mode")
	}

	// 4. Check back to split mode
	tt.Click("Split view")
	t.Logf("After click 'Split view': settings.GetViewMode()=%s", a.Settings.GetViewMode())
	ebBack, ok := tt.Find("Code editor")
	if !ok {
		t.Errorf("expected editor visible again in ViewSplit mode")
	} else {
		t.Logf("Back to Split mode editor bounds: x=%v y=%v w=%v h=%v", ebBack.X, ebBack.Y, ebBack.W, ebBack.H)
	}

	// 5. Verify live preview updates on buffer edits in split mode
	a.Doc.Buffer().Reset("# Live Updated Heading\n\nTyped live in split screen.")
	tt.Advance(16)
	if _, ok := tt.Find("Live Updated Heading"); !ok {
		t.Errorf("expected live preview to show 'Live Updated Heading' after buffer edit")
	}
}
