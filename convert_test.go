package color

import (
	"fmt"
	"testing"

	"github.com/gookit/assert"
)

func TestRgb2basic(t *testing.T) {
	assert.Equal(t, uint8(31), Rgb2basic(134, 56, 56, false))
	assert.Equal(t, uint8(41), Rgb2basic(134, 56, 56, true))
	assert.Equal(t, uint8(46), Rgb2basic(57, 187, 226, true))
}

func TestRgbToAnsiAverageOverflow(t *testing.T) {
	for _, tt := range []struct {
		r, g, b uint8
		want    uint8
	}{
		{200, 100, 100, 31},
		{100, 200, 100, 32},
		{100, 100, 200, 34},
		{200, 200, 100, 33},
		{200, 100, 200, 35},
		{100, 200, 200, 36},
		// a 0xff channel adds the bright flag, and 0x80 alone is not the gray
		// special case; neither may disturb the averaged k.
		{255, 200, 100, 93},
		{128, 200, 100, 32},
	} {
		t.Run(fmt.Sprintf("%d,%d,%d", tt.r, tt.g, tt.b), func(t *testing.T) {
			assert.Equal(t, tt.want, RgbToAnsi(tt.r, tt.g, tt.b, false))
			assert.Equal(t, tt.want+10, RgbToAnsi(tt.r, tt.g, tt.b, true))
			assert.Equal(t, tt.want, Rgb2ansi(tt.r, tt.g, tt.b, false))
			assert.Equal(t, tt.want, Rgb2basic(tt.r, tt.g, tt.b, false))
		})
	}
}

func TestHex2basic(t *testing.T) {
	assert.Equal(t, uint8(95), Hex2basic("fd7cfc"))
	assert.Equal(t, uint8(105), Hex2basic("fd7cfc", true))

	// "#" prefix, upper case and colors outside the 16-color palette
	assert.Equal(t, uint8(95), Hex2basic("#fd7cfc"))
	assert.Equal(t, uint8(95), Hex2basic("FD7CFC"))
	assert.Equal(t, Rgb2basic(255, 0, 0, false), Hex2basic("ff0000"))
	assert.Equal(t, Rgb2basic(255, 0, 0, true), Hex2basic("#ff0000", true))
	assert.Equal(t, uint8(0), Hex2basic("invalid"))
}

func TestHslToRgb(t *testing.T) {
	// red #ff0000	255,0,0  0,100%,50%
	rgbVal := HslToRgb(0, 1, 0.5)
	// fmt.Println(rgbVal)
	assert.Equal(t, []uint8{255, 0, 0}, rgbVal)

	rgbVal = HslIntToRgb(0, 100, 50)
	// fmt.Println(rgbVal)
	assert.Equal(t, []uint8{255, 0, 0}, rgbVal)

	rgbVal = HslIntToRgb(0, 100, 25)
	// fmt.Println(rgbVal)
	assert.Equal(t, []uint8{128, 0, 0}, rgbVal)

	// darkgray	 #a9a9a9 169,169,169 0,0%,66%
	rgbVal = HslIntToRgb(0, 0, 66)
	fmt.Println(rgbVal)
	assert.Equal(t, []uint8{168, 168, 168}, rgbVal)

	rgbVal = HslToRgb(0, 0, 0.6627)
	assert.Equal(t, []uint8{169, 169, 169}, rgbVal)

	// #3b82f6 = rgb(59, 130, 246) = hsl(217, 91%, 60%)
	rgbVal = HslIntToRgb(217, 91, 60)
	assert.Eq(t, []uint8{60, 131, 246}, rgbVal) // 计算后始终会有误差

	// RgbToHslInt
	hslVal := RgbToHslInt(rgbVal[0], rgbVal[1], rgbVal[2])
	assert.Equal(t, []int{217, 91, 60}, hslVal)
}

func TestRgbToHsl(t *testing.T) {
	hslFVal := RgbToHsl(57, 187, 226)
	fmt.Println("rgb: 57, 187, 226 => hsl:", hslFVal)
	assert.NotEmpty(t, hslFVal)

	hslFVal = RgbToHsl(255, 100, 50)
	fmt.Println("rgb: 255, 100, 50 => hsl:", hslFVal)
	assert.NotEmpty(t, hslFVal)

	hslFVal = RgbToHsl(50, 255, 100)
	fmt.Println("rgb: 50, 255, 100 => hsl:", hslFVal)
	assert.NotEmpty(t, hslFVal)

	hslFVal = RgbToHsl(100, 50, 255)
	fmt.Println("rgb: 100, 50, 255 => hsl:", hslFVal)
	assert.NotEmpty(t, hslFVal)

	// 红色 RGB(255,0,0) -> HSL(0.00, 1.00, 0.50)
	// 绿色 RGB(0,255,0) -> HSL(120.00, 1.00, 0.50)
	// 蓝色 RGB(0,0,255) -> HSL(240.00, 1.00, 0.50)
	// 灰色 RGB(128,128,128) -> HSL(0.00, 0.00, 0.50)
	// 黄色 RGB(255,255,0) -> HSL(60.00, 1.00, 0.50)
	tests := []struct {
		rgb []uint8
		hsl []int
	}{
		{[]uint8{255, 0, 0}, []int{0, 100, 50}},
		{[]uint8{0, 255, 0}, []int{120, 100, 50}},
		{[]uint8{0, 0, 255}, []int{240, 100, 50}},
		{[]uint8{128, 128, 128}, []int{0, 0, 50}},
		// the hue is 359.76, which rounds to 360 and wraps to 0
		{[]uint8{255, 0, 1}, []int{0, 100, 50}},
	}
	for _, test := range tests {
		hslInts := RgbToHslInt(test.rgb[0], test.rgb[1], test.rgb[2])
		assert.Equal(t, test.hsl, hslInts, "input rgb: %v", test.rgb)
	}

	// #3b82f6 = rgb(59, 130, 246) = hsl(217, 91%, 60%)
	intVals := RgbStrToHslInts("rgb(59, 130, 246)")
	assert.NotNil(t, intVals)
	// fmt.Println("rgb(59, 130, 246) => hsl:", intVals)
	assert.Equal(t, []int{217, 91, 60}, intVals)

	intVals = RgbStrToHslInts("59, 130, 246")
	assert.NotNil(t, intVals)
	assert.Equal(t, []int{217, 91, 60}, intVals)
	// fmt.Println("rgb(59, 130, 246) => hsl:", intVals)

	assert.Equal(t, []int{0, 100, 50}, RgbStrToHslInts("rgb(255, 0, 1)"))

	// error cases
	intVals = RgbStrToHslInts("59, 246")
	assert.Nil(t, intVals)
	intVals = RgbStrToHslInts("abc, 130, 246")
	assert.Nil(t, intVals)
	intVals = RgbStrToHslInts("35, def, 246")
	assert.Nil(t, intVals)
	intVals = RgbStrToHslInts("59, 130, fda")
	assert.Nil(t, intVals)
}

func TestRgbHsvConv(t *testing.T) {
	// 示例1：纯红色 (255, 0, 0) -> HSV(0.00, 1.00, 1.00)
	h, s, v := RGBToHSV(255, 0, 0)
	assert.StrEq(t, "(0.00, 1.00, 1.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b := HSVToRGB(h, s, v)
	assert.StrEq(t, "(255, 0, 0)", "(%d, %d, %d)", r, g, b)
	hsvInts := RGBToHSVInts(255, 0, 0)
	assert.StrEq(t, "[0 100 100]", hsvInts)
	hsvF64s := RgbToHsvSlice(255, 0, 0)
	assert.StrEq(t, "[0 1 1]", hsvF64s)

	// hue is rounded, not truncated: 329.88 -> 330, 359.76 -> 0
	assert.StrEq(t, "[330 100 100]", RGBToHSVInts(255, 0, 128))
	assert.StrEq(t, "[0 100 100]", RGBToHSVInts(255, 0, 1))
	assert.StrEq(t, "[217 76 96]", RGBToHSVInts(59, 130, 246))

	// 示例2：纯绿色 (0, 255, 0) -> HSV(120.00, 1.00, 1.00)
	h, s, v = RGBToHSV(0, 255, 0)
	assert.StrEq(t, "(120.00, 1.00, 1.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(0, 255, 0)", "(%d, %d, %d)", r, g, b)
	rgbInts := HSVIntToRGBInts(120, 100, 100)
	assert.StrEq(t, "[0 255 0]", rgbInts)

	// 示例3：纯蓝色 (0, 0, 255) -> HSV(240.00, 1.00, 1.00)
	h, s, v = RGBToHSV(0, 0, 255)
	assert.StrEq(t, "(240.00, 1.00, 1.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(0, 0, 255)", "(%d, %d, %d)", r, g, b)

	// 示例4：黄色 (255, 255, 0) -> HSV(60.00, 1.00, 1.00)
	h, s, v = RGBToHSV(255, 255, 0)
	assert.StrEq(t, "(60.00, 1.00, 1.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(255, 255, 0)", "(%d, %d, %d)", r, g, b)

	// 示例5：紫色 (128, 0, 128) -> HSV(300.00, 1.00, 0.50)
	h, s, v = RGBToHSV(128, 0, 128)
	assert.StrEq(t, "(300.00, 1.00, 0.50)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(128, 0, 128)", "(%d, %d, %d)", r, g, b)

	// 示例6：黑色 (0, 0, 0) -> HSV(0.00, 0.00, 0.00)
	h, s, v = RGBToHSV(0, 0, 0)
	assert.StrEq(t, "(0.00, 0.00, 0.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(0, 0, 0)", "(%d, %d, %d)", r, g, b)

	// 示例7：白色 (255, 255, 255) -> HSV(0.00, 0.00, 1.00)
	h, s, v = RGBToHSV(255, 255, 255)
	assert.StrEq(t, "(0.00, 0.00, 1.00)", "(%.2f, %.2f, %.2f)", h, s, v)
	r, g, b = HSVToRGB(h, s, v)
	assert.StrEq(t, "(255, 255, 255)", "(%d, %d, %d)", r, g, b)
}

func TestHalfChannelRounding(t *testing.T) {
	// Equal red and green channels of 127.5 must stay equal after rounding.
	assert.Equal(t, []uint8{128, 128, 0}, HslIntToRgb(60, 100, 25))
	assert.Equal(t, []uint8{0, 128, 255}, HslIntToRgb(210, 100, 50))
	assert.Equal(t, []uint8{255, 128, 0}, HslIntToRgb(390, 100, 50))
	// At 90% saturation the two smaller channels are 25.5.
	assert.Equal(t, []uint8{255, 26, 26}, HSVIntToRGBInts(0, 90, 100))
	assert.Equal(t, []uint8{255, 127, 0}, HslToRgb(29.999999/360, 1, .5))
	r, g, b := HSVToRGB(0, .90000001, 1)
	assert.Equal(t, []uint8{255, 25, 25}, []uint8{r, g, b})
}

func TestHsvToRgbRoundTrip(t *testing.T) {
	// channels are rounded, not truncated
	r, g, b := HSVToRGB(240, 1, 18.0/255)
	assert.StrEq(t, "(0, 0, 18)", "(%d, %d, %d)", r, g, b)
	r, g, b = HSVToRGB(0, 0, 0.5)
	assert.StrEq(t, "(128, 128, 128)", "(%d, %d, %d)", r, g, b)

	for r := 0; r < 256; r += 5 {
		for g := 0; g < 256; g += 3 {
			for b := 0; b < 256; b++ {
				h, s, v := RGBToHSV(uint8(r), uint8(g), uint8(b))
				r2, g2, b2 := HSVToRGB(h, s, v)
				if int(r2) != r || int(g2) != g || int(b2) != b {
					t.Fatalf("RGB(%d, %d, %d) -> HSV(%v, %v, %v) -> RGB(%d, %d, %d)", r, g, b, h, s, v, r2, g2, b2)
				}
			}
		}
	}
}

func TestC256ToRgbPalette(t *testing.T) {
	levels := []uint8{0, 95, 135, 175, 215, 255}
	for r, red := range levels {
		for g, green := range levels {
			for b, blue := range levels {
				index := uint8(16 + 36*r + 6*g + b)
				assert.Equal(t, []uint8{red, green, blue}, C256ToRgb(index), index)
			}
		}
	}
	for i := 0; i < 24; i++ {
		level := uint8(8 + 10*i)
		assert.Equal(t, []uint8{level, level, level}, C256ToRgb(uint8(232+i)))
	}
}

// TestHexToRgbRejectsSignedValues: a leading +/- makes the value a signed number rather
// than a colour. strconv.ParseInt used to accept those -- "-00001" became rgb
// [-1 255 255], which HEX() rendered as white -- so the parse is now an unsigned
// 24-bit one.
//
// The colours this normalisation must still accept are asserted by TestHexToRgb
// (utils_test.go); HEX()'s view of both directions is asserted by TestHexToRGB
// (color_rgb_test.go).
func TestHexToRgbRejectsSignedValues(t *testing.T) {
	// 6 chars after normalisation: the sign reaches the parser.
	for _, input := range []string{"+12345", "-12345", "#+12345", "#-12345", "+00000", "-00001", "+abcdef", "-ABCDEF"} {
		t.Run(input, func(t *testing.T) {
			assert.Nil(t, HexToRgb(input))
			assert.Nil(t, HexToRGB(input))
			assert.Nil(t, Hex2rgb(input))
		})
	}
	// 8 chars: the "0x" branch normalises first, then the sign is still rejected.
	for _, input := range []string{"0x+12345", "0x-12345"} {
		t.Run(input, func(t *testing.T) {
			assert.Nil(t, HexToRgb(input))
		})
	}
	// too short to be a colour once the sign is stripped
	for _, input := range []string{"+abc", "-#abc"} {
		t.Run(input, func(t *testing.T) {
			assert.Nil(t, HexToRgb(input))
		})
	}
}

func TestHslToRgb_hueWraps(t *testing.T) {
	for _, h := range []int{0, 60, 120, 200, 300} {
		want := HslIntToRgb(h, 100, 50)
		for _, k := range []int{-3, -2, -1, 1, 2, 3} {
			assert.Equal(t, want, HslIntToRgb(h+k*360, 100, 50), "hue %d%+d*360", h, k)
		}
	}
	assert.Equal(t, []uint8{255, 0, 0}, HslIntToRgb(720, 100, 50))
	assert.Equal(t, []uint8{255, 0, 0}, HslIntToRgb(-360, 100, 50))
}

func TestRgbStrToHslWrapper(t *testing.T) {
	for _, input := range []string{" rgb(255, 0, 0) \n", "RGB(255,0,0)", "255, 0, 0"} {
		assert.Equal(t, []int{0, 100, 50}, RgbStrToHslInts(input))
	}
	for _, input := range []string{"hsl(120, 50, 50)", "rgb(255,0,0", "rgb(255,0,0))"} {
		assert.Nil(t, RgbStrToHsl(input))
	}
}
