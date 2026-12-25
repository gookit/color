package color

import "testing"

func TestRejectDoubleHexPrefix(t *testing.T) {
	if got := HexToRgb("#0xff0000"); len(got) != 0 {
		t.Fatalf("stacked prefixes yielded %v", got)
	}
	for _, input := range []string{"#f00", "#ff0000", "0xff0000"} {
		if got := HexToRgb(input); len(got) != 3 || got[0] != 255 {
			t.Errorf("%q gave %v", input, got)
		}
	}
}
