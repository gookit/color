package color

import (
	"testing"

	"github.com/gookit/assert"
)

// a nested colored argument ends with a reset, which disabled the outer style for the
// text after it. Sprint/Renderln must re-apply the outer code after each reset.
func TestRenderRestoresNestedStyle(t *testing.T) {
	oldEnable := Enable
	Enable = true
	defer func() { Enable = oldEnable }()
	forceOpenColorRender()
	defer resetColorRender()

	outer := New(FgRed)
	inner := New(FgBlue).Sprint("blue")

	// \x1b[31m \x1b[34mblue\x1b[0m \x1b[31m red \x1b[0m
	want := StartSet + "31m" + StartSet + "34m" + "blue" + ResetSet + StartSet + "31m" + " red" + ResetSet

	assert.Eq(t, want, outer.Sprint(inner, " red"))
	// Sprint and Sprintf must agree, Sprintf restored the style before the fix
	assert.Eq(t, outer.Sprintf("%s%s", inner, " red"), outer.Sprint(inner, " red"))
	assert.Eq(t, want, outer.Render(inner, " red"))
	assert.Eq(t, want, outer.Renderln(inner, "red"))

	// External tools can end a style with CSI m instead of CSI 0 m.
	shortReset := StartSet + "m"
	blue := StartSet + "34mblue" + shortReset
	red := StartSet + "31m"
	assert.Eq(t, red+blue+red+" red"+ResetSet, outer.Sprint(blue, " red"))
	assert.Eq(t, red+blue+red+inner+red+" red"+ResetSet, outer.Sprintf("%s%s red", blue, inner))

	// A selective reset must not reapply the whole outer style.
	underlineOff := StartSet + "24m"
	assert.Eq(t, red+"a"+underlineOff+"b"+ResetSet, outer.Sprint("a", underlineOff, "b"))

	// plain text is unchanged: one open code and one reset
	assert.Eq(t, StartSet+"31mplain"+ResetSet, outer.Sprint("plain"))
	// a message without a nested reset is not touched by the restore logic
	assert.Eq(t, StartSet+"31mno reset"+ResetSet, outer.Sprintf("%s", "no reset"))
}
