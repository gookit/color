package color

import "testing"

func TestPaddedNestedReset(t *testing.T) {
	for _, reset := range []string{"\x1b[m", "\x1b[0m", "\x1b[00m"} {
		got := wrapCode("31", "a\x1b[01mb"+reset+"c")
		want := "\x1b[31ma\x1b[01mb" + reset + "\x1b[31mc\x1b[0m"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
