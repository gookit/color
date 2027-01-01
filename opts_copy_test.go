package color

import (
	"testing"

	"github.com/gookit/assert"
)

func TestSetOptsCopiesSharedOptions(t *testing.T) {
	var base Opts
	base.Add(OpBold)

	first := S256(1).SetOpts(base).AddOpts(OpItalic)
	second := S256(1).SetOpts(base).AddOpts(OpUnderscore)
	assert.Equal(t, "38;5;1;1;3", first.String())
	assert.Equal(t, "38;5;1;1;4", second.String())

	rgbFirst := NewRGBStyle(RGB(1, 2, 3)).SetOpts(base).AddOpts(OpItalic)
	rgbSecond := NewRGBStyle(RGB(1, 2, 3)).SetOpts(base).AddOpts(OpUnderscore)
	assert.Equal(t, "38;2;1;2;3;1;3", rgbFirst.String())
	assert.Equal(t, "38;2;1;2;3;1;4", rgbSecond.String())
}

func TestRGBStyleSetIgnoresNonOptions(t *testing.T) {
	s := (&RGBStyle{}).Set(RGB(1, 2, 3), RGB(4, 5, 6), OpBold, FgRed)
	assert.Equal(t, "38;2;1;2;3;48;2;4;5;6;1", s.String())
}
