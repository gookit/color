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

func TestOptionNames(t *testing.T) {
	for _, tc := range []struct {
		option Color
		name   string
	}{
		{OpFastBlink, "fastblink"},
		{OpStrikethrough, "strikethrough"},
	} {
		assert.Equal(t, tc.name, tc.option.Name())
		assert.Equal(t, tc.option, AllOptions[tc.name])
	}
}

func TestEmptyColorConversions(t *testing.T) {
	indexed := FgDefault.C256()
	assert.Equal(t, "", indexed.ToFg().String())
	assert.Equal(t, "", indexed.ToBg().String())
	assert.True(t, indexed.RGB().IsEmpty())

	rgb := HEX("invalid")
	assert.Equal(t, "", rgb.ToFg().String())
	assert.Equal(t, "", rgb.ToBg().String())
	assert.True(t, rgb.C256().IsEmpty())

	// A zero palette index or zero RGB components still represent black.
	assert.Equal(t, "38;5;0", C256(0, true).ToFg().String())
	assert.Equal(t, "48;2;0;0;0", RGB(0, 0, 0).ToBg().String())
}
