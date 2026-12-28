package color

import "testing"

func TestAttributeValueBoundary(t *testing.T) {
	for _, attr := range []string{
		"fg=12.5;op=bold",
		"bg=blue-ish;op=bold",
		"fg=1,2,3.5;op=bold",
		"op=bold;fg=red=",
		"=bg=12;op=bold",
	} {
		if got := ParseCodeFromAttr(attr); got != "1" {
			t.Errorf("%q yielded %q, want only bold", attr, got)
		}
	}
	if got := ParseCodeFromAttr("fg=red bg=blue"); got != "31;44" {
		t.Errorf("valid attributes yielded %q", got)
	}
}
