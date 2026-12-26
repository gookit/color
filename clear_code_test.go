package color

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/gookit/assert"
)

func TestClearCode_matchesCodeRegex(t *testing.T) {
	cases := []string{
		"",
		"plain text",
		"[0m literal suffix",
		"\x1b",
		"\x1b[",
		"\x1b[m",
		"\x1b[0m",
		"\x1b[00m",
		"\x1b[31m",
		"\x1b[1m\x1b[31m\x1b[0m",
		"\x1b[36;1mText\x1b[0m",
		"\x1b[38;5;242mgray\x1b[0m",
		"\x1b[38;2;30;144;255mblue\x1b[0m",
		"\x1b[38:2::23:45:214mcolon\x1b[m",
		"\x1b[31",
		"\x1b[31\x1b[32mgreen\x1b[0m",
		"\x1b[\x1b[0m",
		"\x1b[?25lhidden\x1b[0m",
		"\x1b[2K\x1b[?25l\x1b[31unterminated",
		"\x1b[31;1Hline\x1b[0;32mok\x1b[0m",
		"┌ Box CLI 🚀 ─ \x1b[38;2;255;0;128m你好\x1b[0m ┐",
		strings.Repeat("\x1b[1;33mwarn\x1b[0m ", 50),
	}

	for _, tc := range cases {
		assert.Eq(t, codeRegex.ReplaceAllString(tc, ""), ClearCode(tc))
	}

	// Verify byte-for-byte equivalence with codeRegex on pseudo-random inputs.
	rng := rand.New(rand.NewSource(42))
	tokens := []string{"\x1b", "[", "\x1b[", "0", "3", "8", ":", ";", "?", "m", "K", "l", "a", " ", "好", "\x1b[31m", "\x1b[0m"}
	var sb strings.Builder
	for i := 0; i < 1000; i++ {
		sb.Reset()
		n := rng.Intn(24)
		for j := 0; j < n; j++ {
			sb.WriteString(tokens[rng.Intn(len(tokens))])
		}
		s := sb.String()
		assert.Eq(t, codeRegex.ReplaceAllString(s, ""), ClearCode(s))
	}
}

var clearCodeBenchSink string

const (
	clearCodeShortStyled   = "\x1b[36;1mHello World\x1b[0m"
	clearCodeLogLine       = "\x1b[90m2026-12-26T06:00:00Z\x1b[0m \x1b[1;32mINFO\x1b[0m \x1b[38;2;30;144;255mserver\x1b[0m: listening on :8080\n"
	clearCodeNoMatchEscape = "prefix \x1b[2Kcursor\x1b[?25l middle \x1b[31unterminated"
	clearCodePlain         = "plain text without any escape codes at all"
)

func BenchmarkClearCode_ShortStyled(b *testing.B) {
	for i := 0; i < b.N; i++ {
		clearCodeBenchSink = ClearCode(clearCodeShortStyled)
	}
}

func BenchmarkClearCode_LogLine(b *testing.B) {
	for i := 0; i < b.N; i++ {
		clearCodeBenchSink = ClearCode(clearCodeLogLine)
	}
}

func BenchmarkClearCode_Large(b *testing.B) {
	large := strings.Repeat(clearCodeLogLine, 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		clearCodeBenchSink = ClearCode(large)
	}
}

func BenchmarkClearCode_NoMatchEscape(b *testing.B) {
	for i := 0; i < b.N; i++ {
		clearCodeBenchSink = ClearCode(clearCodeNoMatchEscape)
	}
}

func BenchmarkClearCode_Plain(b *testing.B) {
	for i := 0; i < b.N; i++ {
		clearCodeBenchSink = ClearCode(clearCodePlain)
	}
}
