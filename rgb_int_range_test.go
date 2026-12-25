package color

import "testing"

func TestIntegerRGBChannelRange(t *testing.T) {
	for _, c := range []RGBColor{RgbFromInt(-1, 0, 0), RgbFromInt(0, 256, 0), RgbFromInts([]int{0, 0, 257})} {
		if !c.IsEmpty() {
			t.Errorf("invalid channels wrapped to %v", c.Values())
		}
	}
	if RgbFromInts([]int{0, 127, 255}, true) != RGB(0, 127, 255, true) {
		t.Fatal("valid background color changed")
	}
}
