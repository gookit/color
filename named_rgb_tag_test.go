package color

import (
	"testing"

	"github.com/gookit/assert"
)

func TestNamedRGBTagLookup(t *testing.T) {
	oldEnable, oldLevel := Enable, colorLevel
	t.Cleanup(func() { Enable, colorLevel = oldEnable, oldLevel })
	Enable, colorLevel = true, LevelRgb

	const name = "deepskyblue"
	const want = "\x1b[38;2;0;191;255mVarna: the Black Sea is blue\x1b[0m"
	assert.Eq(t, want, NewTagParser().Parse("<deepskyblue>Varna: the Black Sea is blue</>"))
	assert.Eq(t, true, IsDefinedTag(name))
	assert.Eq(t, "38;2;0;191;255", GetTagCode(name))
	assert.Eq(t, want, ApplyTag(name, "Varna: the Black Sea is blue"))
	assert.Eq(t, want, Tag(name).Sprint("Varna: the Black Sea is blue"))

	// Basic tag names take precedence over RGB names.
	assert.Eq(t, "0;31", GetTagCode("red"))
	assert.Eq(t, false, IsDefinedTag("unknownTag"))
	assert.Eq(t, "", GetTagCode("fg=red"))

	Enable = false
	assert.Eq(t, "Varna: the Black Sea is blue", ApplyTag(name, "Varna: the Black Sea is blue"))
}
