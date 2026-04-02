package diag

import "testing"

func TestDiagsError_Empty(t *testing.T) {
	var ds Diags
	if got := ds.Error(); got == "" {
		t.Fatalf("expected non-empty error string")
	}
}

func TestDiagsError_NonEmpty(t *testing.T) {
	ds := Diags{
		{Code: "E0001", Message: "boom", Span: Span{File: "x.lin", StartLine: 1, StartCol: 2}},
		{Message: "oops", Span: Span{StartLine: 3, StartCol: 4}},
	}
	got := ds.Error()
	if got == "" {
		t.Fatalf("expected non-empty error string")
	}
}

