package color

import (
	"fmt"
	"strconv"
	"testing"
)

func BenchmarkRenderCode_SingleString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RenderCode("32", "Hello World")
	}
}

func BenchmarkRenderCode_TwoStrings(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RenderCode("32", "Hello", "World")
	}
}

func BenchmarkRenderCode_UserPattern(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RenderCode("32", strconv.Itoa(i)+". ", "test")
	}
}

func BenchmarkColorRender_SingleString(b *testing.B) {
	yellow := FgGreen.Render
	for i := 0; i < b.N; i++ {
		yellow("Hello World")
	}
}

func BenchmarkColorRender_TwoStrings(b *testing.B) {
	yellow := FgGreen.Render
	for i := 0; i < b.N; i++ {
		yellow("Hello", "World")
	}
}

func BenchmarkColorRender_UserPattern(b *testing.B) {
	yellow := FgGreen.Render
	for i := 0; i < b.N; i++ {
		yellow(strconv.Itoa(i)+". ", "test")
	}
}

func BenchmarkRgbTo256(b *testing.B) {
	b.Run("Mixed", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			RgbTo256(uint8(i), uint8(i*3), uint8(i*7))
		}
	})
	b.Run("Cube", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			RgbTo256(57, 187, 226)
		}
	})
	b.Run("Gray", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			RgbTo256(128, 128, 128)
		}
	})
}

// Baseline comparisons
func BenchmarkFmtSprint_SingleString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = fmt.Sprint("Hello World")
	}
}

func BenchmarkFmtSprint_TwoStrings(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = fmt.Sprint("Hello", "World")
	}
}

func BenchmarkFmtSprint_UserPattern(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = fmt.Sprint(strconv.Itoa(i)+". ", "test")
	}
}
