package color

import "testing"

func TestEmptyBasicConversion(t *testing.T) {
	if got := HEX("invalid").Basic(); got != 0 {
		t.Fatalf("empty RGB converted to %v", got)
	}
	if got := RGB(0, 0, 0).Basic(); got == 0 {
		t.Fatal("valid black lost its color")
	}
}
