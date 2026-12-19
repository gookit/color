package color

import "testing"

func TestRgbTo256BaseColors(t *testing.T) {
	for i := uint8(0); i < 16; i++ {
		if i == 8 { // Also present at 244, checked below.
			continue
		}
		rgb := C256ToRgb(i)
		if got := RgbTo256(rgb[0], rgb[1], rgb[2]); got != i {
			t.Errorf("base color %d (%v) mapped to %d", i, rgb, got)
		}
	}
	if got := RgbTo256(0, 117, 117); got != 6 {
		t.Errorf("near teal mapped to %d, want 6", got)
	}
	// Gray 128 occurs in both the base colors and the grayscale ramp.
	if got := RgbTo256(128, 128, 128); got != 244 {
		t.Errorf("gray tie mapped to %d, want 244", got)
	}
}
