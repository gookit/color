package color

import (
	"testing"

	"github.com/gookit/assert"
)

// CSI m without a parameter is a valid SGR reset (default attribute), so a color
// disabled render must strip it too. see the xterm ctlseqs reference.
func TestClearCode_parameterlessReset(t *testing.T) {
	parameterless := StartSet + "m"

	assert.Eq(t, "red", ClearCode(StartSet+"31mred"+parameterless))
	assert.Eq(t, "red", ClearCode(StartSet+"31mred"+ResetSet))
	assert.Eq(t, "red", ClearCode(parameterless+StartSet+"31mred"+parameterless))
	// indexed, RGB and selective resets
	assert.Eq(t, "red", ClearCode(StartSet+"38;5;167mred"+StartSet+"39m"))
	assert.Eq(t, "red", ClearCode(StartSet+"38;2;23;45;214mred"+parameterless))
	// a non-SGR control sequence is not a reset, keep it
	assert.Eq(t, StartSet+"?25lred", ClearCode(StartSet+"?25lred"+parameterless))
	// the exported expression covers both reset forms
	assert.True(t, codeRegex.MatchString(parameterless))
	assert.True(t, codeRegex.MatchString(ResetSet))

	// rendering with color disabled goes through ClearCode as well
	oldEnable := Enable
	Enable = false
	defer func() { Enable = oldEnable }()

	assert.Eq(t, "text", RenderString("31", parameterless+"text"+parameterless))
	assert.Eq(t, "text", RenderCode("31", parameterless+"text"+parameterless))
}

func TestClearCode_colonSeparatedColors(t *testing.T) {
	oldEnable := Enable
	Enable = false
	defer func() { Enable = oldEnable }()

	for _, code := range []string{"38:5:167", "48:5:167", "38:2::23:45:214", "48:2:0:23:45:214", "1;38:5:167"} {
		t.Run(code, func(t *testing.T) {
			message := StartSet + code + "mtext" + ResetSet
			assert.Eq(t, "text", ClearCode(message))
			assert.Eq(t, "text", RenderString("31", message))
		})
	}
	assert.Eq(t, StartSet+"?25ltext", ClearCode(StartSet+"?25ltext"+ResetSet))
}
