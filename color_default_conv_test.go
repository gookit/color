package color

import (
	"testing"

	"github.com/gookit/assert"
)

// FgDefault(39) and BgDefault(49) are the terminal reset codes, not palette
// entries: the conversion helpers keep them and do not invent a 256-color value.
func TestColor_defaultConversions(t *testing.T) {
	assert.Eq(t, BgDefault, FgDefault.ToBg())
	assert.Eq(t, FgDefault, BgDefault.ToFg())
	assert.Equal(t, uint8(49), uint8(FgDefault.ToBg()))
	assert.Equal(t, uint8(39), uint8(BgDefault.ToFg()))

	// not part of the bright range, so brightening keeps them as they are
	assert.Eq(t, FgDefault, FgDefault.Light())
	assert.Eq(t, BgDefault, BgDefault.Light())

	// no palette entry for a terminal default
	assert.True(t, FgDefault.C256().IsEmpty())
	assert.True(t, BgDefault.C256().IsEmpty())

	// family check
	assert.True(t, FgDefault.IsFg())
	assert.False(t, FgDefault.IsBg())
	assert.True(t, BgDefault.IsBg())
	assert.False(t, BgDefault.IsFg())
}
