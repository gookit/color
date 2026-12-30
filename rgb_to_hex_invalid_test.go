package color

import "testing"

func TestRgbToHexInvalidChannels(t *testing.T) {
	for _, rgb := range [][]int{
		{256, 0, 0},
		{0, -1, 0},
		{0, 0, 300},
		{1, 2},
		{1, 2, 3, 4},
		nil,
	} {
		if got := RgbToHex(rgb); got != "" {
			t.Errorf("RgbToHex(%v) = %q, want empty string", rgb, got)
		}
	}
	if got := RgbToHex([]int{0, 127, 255}); got != "007fff" {
		t.Errorf("valid channels: got %q, want 007fff", got)
	}
}
