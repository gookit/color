package color

import "testing"

func TestRenderEmptyCodeWithoutColor(t *testing.T) {
	oldEnable, oldLevel := Enable, colorLevel
	t.Cleanup(func() { Enable, colorLevel = oldEnable, oldLevel })

	const colored = "\x1b[31mtext\x1b[0m"
	cases := []struct {
		name   string
		render func() string
	}{
		{"RenderCode", func() string { return RenderCode("", colored) }},
		{"RenderWithSpaces", func() string { return RenderWithSpaces("", colored) }},
		{"RenderString", func() string { return RenderString("", colored) }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			Enable, colorLevel = true, LevelRgb
			if got := c.render(); got != colored {
				t.Errorf("enabled: got %q, want %q", got, colored)
			}

			Enable = false
			if got := c.render(); got != "text" {
				t.Errorf("disabled: got %q, want text", got)
			}

			Enable, colorLevel = true, LevelNo
			if got := c.render(); got != "text" {
				t.Errorf("unsupported: got %q, want text", got)
			}
		})
	}
}
