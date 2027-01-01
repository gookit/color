package color

import (
	"testing"

	"github.com/gookit/assert"
)

func TestBasicColor256RoundTrip(t *testing.T) {
	for _, colors := range []map[string]Color{FgColors, ExFgColors, BgColors, ExBgColors} {
		for name, c := range colors {
			if c == FgDefault || c == BgDefault {
				continue
			}
			assert.Equal(t, c, c.C256().Basic(), name)
		}
	}
}
