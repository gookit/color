package color

import (
	"testing"

	"github.com/gookit/assert"
)

// attribute tags accept whitespace around '=' and between the attributes, both when
// rendering and when the tags are stripped (color disabled output, ClearTag).
func TestTagSpacedAttributes(t *testing.T) {
	// the attribute parser already accepted the spaces
	assert.Eq(t, "31", ParseCodeFromAttr("fg = red"))
	assert.Eq(t, "94", ParseCodeFromAttr("fg = light_blue"))

	// stripping
	assert.Eq(t, "hello", ClearTag("<fg = red>hello</>"))
	assert.Eq(t, "hello", ClearTag("<fg = red; bg = blue; op = bold>hello</>"))
	assert.Eq(t, "hello", ClearTag("<fg\t=\tred>hello</>"))
	assert.Eq(t, "hello", ClearTag("<fg = red;bg = blue>hello</>"))

	// rendering
	oldEnable := Enable
	Enable = true
	defer func() { Enable = oldEnable }()
	buf := forceOpenColorRender()
	defer resetColorRender()

	p := NewTagParser()
	buf.Reset()
	assert.Eq(t, StartSet+"31mhello"+ResetSet, p.Parse("<fg = red>hello</>"))
	assert.Eq(t, StartSet+"31mhello"+ResetSet, p.Parse("<fg=red>hello</>"))
	assert.Eq(t, StartSet+"31;44;1mhello"+ResetSet, p.Parse("<fg = red; bg = blue; op = bold>hello</>"))

	// color disabled: the tag markup must not leak, the whole tag is removed
	Enable = false
	assert.Eq(t, "hello", ReplaceTag("<fg = red>hello</>"))

	// controls: named tags and compact attribute tags keep their behavior
	assert.Eq(t, "hello", ClearTag("<mga>hello</>"))
	assert.Eq(t, "hello", ClearTag("<fg=red>hello</>"))
}
