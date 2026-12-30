package color

import (
	"testing"

	"github.com/gookit/assert"
)

func TestHSVToRGBNearZero(t *testing.T) {
	for _, hue := range []float64{-1e-14, 0, 1e-14} {
		r, g, b := HSVToRGB(hue, 1, 1)
		assert.Equal(t, [3]uint8{255, 0, 0}, [3]uint8{r, g, b})
	}
}

// RgbToAnsi compares every channel against the average of the three and sets
// the ANSI bit when the channel is greater than or equal to it, as the comment
// in the function and the radare2 reference it cites both do. 100 is exactly
// the average of 100, 100 and 101, so the red and green bits are set and the
// result is 37, not 36.
func TestRgbToAnsi_channelEqualToTheAverage(t *testing.T) {
	assert.Equal(t, uint8(37), RgbToAnsi(100, 100, 101, false))
	assert.Equal(t, uint8(47), RgbToAnsi(100, 100, 101, true))
	// a channel below the average clears its bit, so 99,100,101 is 36
	assert.Equal(t, uint8(36), RgbToAnsi(99, 100, 101, false))
}

// 155 is halfway between cube steps 135 and 175. Both are closer than
// the base color at 128, so the brighter cube step wins the tie.
func TestRgbTo256_channelMidwayBetweenTwoCubeSteps(t *testing.T) {
	assert.Equal(t, uint8(124), RgbTo256(155, 0, 0))
	assert.Equal(t, uint8(124), RgbTo256(175, 0, 0))
	assert.Equal(t, uint8(88), RgbTo256(135, 0, 0))
	assert.Equal(t, uint8(52), RgbTo256(95, 0, 0))
	assert.Equal(t, uint8(34), RgbTo256(0, 155, 0))
}

// At 115 the base color at 128 is closer than either cube step (95 and 135).
func TestRgbTo256_baseColorCloserThanBothCubeSteps(t *testing.T) {
	assert.Equal(t, uint8(1), RgbTo256(115, 0, 0))
	assert.Equal(t, uint8(2), RgbTo256(0, 115, 0))
}

// Zero is a real component, not a missing value: rgb(0, 128, 0) is CSS lime
// and has to parse. Only negative and above-range channels are invalid.
func TestRgbStrToHsl_zeroChannelIsValid(t *testing.T) {
	assert.Equal(t, []int{120, 100, 25}, RgbStrToHslInts("rgb(0, 128, 0)"))
	assert.Equal(t, []int{0, 0, 0}, RgbStrToHslInts("rgb(0, 0, 0)"))
	assert.Len(t, RgbStrToHsl("0, 0, 0"), 3)

	assert.Nil(t, RgbStrToHsl("rgb(-1, 128, 0)"))
	assert.Nil(t, RgbStrToHsl("rgb(0, 256, 0)"))
}

// Saturation, lightness and value outside [0, 1] are clamped, as in CSS.
// Before that, HslToRgb(0, 2, 0.5) returned a gray [127 128 128] instead
// of red: the channels went past 255 and wrapped in the uint8 conversion.
func TestHslHsv_outOfRangeClamps(t *testing.T) {
	assert.Equal(t, []uint8{255, 0, 0}, HslToRgb(0, 2, 0.5))
	assert.Equal(t, []uint8{255, 255, 255}, HslToRgb(0, 1, 2))
	assert.Equal(t, []uint8{0, 0, 0}, HslToRgb(0, 1, -1))
	assert.Equal(t, []uint8{255, 0, 0}, HslIntToRgb(0, 200, 50))

	r, g, b := HSVToRGB(0, 2, 1)
	assert.Equal(t, [3]uint8{255, 0, 0}, [3]uint8{r, g, b})
	r, g, b = HSVToRGB(0, 1, 2)
	assert.Equal(t, [3]uint8{255, 0, 0}, [3]uint8{r, g, b})
	r, g, b = HSVToRGB(0, 1, -1)
	assert.Equal(t, [3]uint8{0, 0, 0}, [3]uint8{r, g, b})
}
