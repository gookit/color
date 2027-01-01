package color

import (
	"regexp"
	"strings"
	"testing"
)

func FuzzWrapCode(f *testing.F) {
	for _, s := range []string{"plain", "\x1b[m\x1b[0m", "\x1b[000m", "\x1b[00;1m", "\x1b[0\x1b[m", "\x1b[0"} {
		f.Add(s)
	}
	reset := regexp.MustCompile(`\033\[0*m`)
	f.Fuzz(func(t *testing.T, s string) {
		const code = "1;31"
		open := StartSet + code + "m"
		want := open + reset.ReplaceAllString(s, "$0"+open) + ResetSet
		if got := wrapCode(code, s); got != want {
			t.Fatalf("wrapCode(%q) = %q, want %q", s, got, want)
		}
	})
}

func BenchmarkWrapCode(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"plain", "some text"},
		{"style only", "\x1b[34mblue"},
		{"nested", "\x1b[34mblue\x1b[0m red"},
		{"many", strings.Repeat("\x1b[34mblue\x1b[0m red", 32)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				wrapCode("31", tc.text)
			}
		})
	}
}
