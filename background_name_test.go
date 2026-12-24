package color

import "testing"

func TestBackgroundColorNames(t *testing.T) {
	for _, c := range []Color{BgRed, BgLightBlue, BgBlack, BgLightWhite} {
		if got, want := c.Name(), c.ToFg().Name(); got != want {
			t.Errorf("background %d has name %q, want %q", c, got, want)
		}
	}
	if FgDefault.Name() != "default" || BgDefault.Name() != "default" {
		t.Error("missing default color name")
	}
}
