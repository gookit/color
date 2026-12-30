package color

import (
	"testing"

	"github.com/gookit/assert"
)

func TestParseCodeFromAttr_shortHex(t *testing.T) {
	for _, tt := range []struct{ attr, want string }{
		{"fg=f0c", "38;2;255;0;204"},
		{"bg=F0C", "48;2;255;0;204"},
		{"fg=ccc;bg=333333;op=bold", "38;2;204;204;204;48;2;51;51;51;1"},
		{"fg=1e2", "38;2;17;238;34"},
		// only digits keep their meaning: 3 of them are a 256 color code
		{"fg=123", "38;5;123"},
		{"fg=007", "38;5;007"},
		{"fg=999", ""},
		{"fg=123456", "38;2;18;52;86"},
		// not a hex color
		{"fg=f0", ""},
		{"fg=f0c1", ""},
		{"fg=xyz", ""},
	} {
		assert.Equal(t, tt.want, ParseCodeFromAttr(tt.attr), tt.attr)
	}

	// the tag gives the same color as HEX()
	assert.Equal(t, HEX("f0c").String(), ParseCodeFromAttr("fg=f0c"))
}

func TestTagParser_Parse_shortHex(t *testing.T) {
	old := ForceColor()
	defer ForceSetColorLevel(old)

	p := NewTagParser()
	assert.Equal(t, "\x1b[38;2;255;0;204mhi\x1b[0m", p.Parse("<fg=f0c>hi</>"))
	assert.Equal(t, "<fg=f0>hi</>", p.Parse("<fg=f0>hi</>"))
}
