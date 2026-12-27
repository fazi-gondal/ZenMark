package mathx

import "testing"

func TestValidateSimple(t *testing.T) {
	s := Validate(`x^2 + y^2`, false)
	if s == "" {
		t.Fatal("empty status")
	}
	t.Log(s)
}

func TestFormatDisplay(t *testing.T) {
	s := FormatDisplay(`\sum_{i=1}^{n} i`)
	if s == "" {
		t.Fatal("empty")
	}
}
