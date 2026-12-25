package color

import "testing"

func TestDebugStyleLookup(t *testing.T) {
	if got, want := GetStyle("debug").Code(), Debug.Code(); got != want {
		t.Fatalf("GetStyle(debug) = %q, want %q", got, want)
	}
}
