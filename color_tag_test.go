package color

import (
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/gookit/assert"
)

func TestReplaceTag(t *testing.T) {
	// force open color render for testing
	forceOpenColorRender()
	defer resetColorRender()

	is := assert.New(t)

	// sample 1
	r := String("<err>text</>")
	is.NotContains(r, "<")
	is.NotContains(r, ">")

	// disable color
	Enable = false
	r = Text("<err>text</>")
	is.Equal("text", r)
	Enable = true

	// sample 2
	s := "abc <err>err-text</> def <info>info text</>"
	r = ReplaceTag(s)
	is.NotContains(r, "<")
	is.NotContains(r, ">")

	// sample 3
	s = `abc <err>err-text</>
def <info>info text
</>`
	r = ReplaceTag(s)
	is.NotContains(r, "<")
	is.NotContains(r, ">")

	// sample 4
	s = "abc <err>err-text</> def <err>err-text</> "
	r = ReplaceTag(s)
	is.NotContains(r, "<")
	is.NotContains(r, ">")

	// sample 5
	s = "abc <err>err-text</> def <d>"
	r = ReplaceTag(s)
	is.NotContains(r, "<err>")
	is.Contains(r, "<d>")

	// sample 6
	s = "custom tag: <fg=yellow;bg=black;op=underscore;>hello, welcome</>"
	r = ReplaceTag(s)
	is.NotContains(r, "<")
	is.NotContains(r, ">")

	// empty
	s = Render()
	is.Equal("", s)
}

func TestTagParser_Parse_c16_opt(t *testing.T) {
	s := tagParser.Parse("<fg=mga;op=i>msg</>")

	fmt.Println(s)
	assert.Equal(t, "\x1b[35;3mmsg\x1b[0m", s)
}

func TestTagParser_Parse_named_rgb_code(t *testing.T) {
	s := tagParser.Parse("<deepskyblue>deepskyblue style msg</>")

	fmt.Println(s)
	assert.Equal(t, "\x1b[38;2;0;191;255mdeepskyblue style msg\x1b[0m", s)
}

func TestTagParser_Parse_invalid_start_tags(t *testing.T) {
	s := tagParser.Parse("<a><bad><info>msg</>")
	assert.Equal(t, "<a><bad>\x1b[0;32mmsg\x1b[0m", s)

	// many invalid start tags before a valid tag
	many := strings.Repeat("<a>", 20000)
	s = tagParser.Parse(many + "<info>msg</>")
	assert.Equal(t, many+"\x1b[0;32mmsg\x1b[0m", s)
}

func TestTagParser_Parse_hex_rgb_c256(t *testing.T) {
	is := assert.New(t)
	p := NewTagParser()

	s := "custom tag: <fg=e7b2a1>hello, welcome</>"
	r := p.Parse(s)
	fmt.Println(r)
	is.NotContains(r, "<")
	is.NotContains(r, ">")
	is.Equal("custom tag: \x1B[38;2;231;178;161mhello, welcome\x1B[0m", r)

	s = "custom tag: <fg=e7b2a1;bg=176;op=bold>hello, welcome</>"
	r = p.Parse(s)
	fmt.Println(r)
	is.NotContains(r, "<")
	is.NotContains(r, ">")
	is.Equal("custom tag: \x1b[38;2;231;178;161;48;5;176;1mhello, welcome\x1b[0m", r)
}

func TestParseCodeFromAttr_basic(t *testing.T) {
	is := assert.New(t)

	s := ParseCodeFromAttr("=")
	is.Equal("", s)

	s = ParseCodeFromAttr("no attr")
	is.Equal("", s)

	s = ParseCodeFromAttr("fg=lightRed;bg=lightRed;op=bold,blink")
	is.Equal("91;101;1;5", s)

	s = ParseCodeFromAttr("fg= lightRed;bg=lightRed;op=bold,")
	is.Equal("91;101;1", s)

	s = ParseCodeFromAttr("fg =lightRed;bg=lightRed;op=bold,blink")
	is.Equal("91;101;1;5", s)

	s = ParseCodeFromAttr("fg = lightRed;bg=lightRed;op=bold,blink")
	is.Equal("91;101;1;5", s)
}

func TestTagParserWhiteBackground(t *testing.T) {
	p := NewTagParser()
	for _, tt := range []struct {
		attr string
		code string
	}{
		{"bg=white", "47"},
		{"fg=red;bg=white", "31;47"},
		{"fg=white", "37"},
		{"bg=lightWhite", "107"},
	} {
		t.Run(tt.attr, func(t *testing.T) {
			assert.Equal(t, tt.code, ParseCodeFromAttr(tt.attr))
			assert.Equal(t, "\x1b["+tt.code+"mtext\x1b[0m", p.Parse("<"+tt.attr+">text</>"))
		})
	}
}

func TestTagParserUnderscoreColorNames(t *testing.T) {
	previousEnable, previousLevel, previousSavedLevel := Enable, colorLevel, oldLevelVal
	Enable = true
	ForceOpenColor()
	t.Cleanup(func() {
		Enable, colorLevel, oldLevelVal = previousEnable, previousLevel, previousSavedLevel
	})

	p := NewTagParser()
	for _, tt := range []struct {
		attr string
		code string
	}{
		{"fg=light_blue", "94"},
		{"bg=dark_gray", "100"},
		{"fg=hi_mga;bg=light_cyan", "95;106"},
		{"fg=light_blue;bg=dark_gray;op=bold,underscore", "94;100;1;4"},
		{"fg=lightBlue;bg=darkGray", "94;100"},
		{"fg=red;bg=blue;op=bold,underscore", "31;44;1;4"},
		{"fg=167;bg=23", "38;5;167;48;5;23"},
		{"fg=11aa23;bg=23,45,214", "38;2;17;170;35;48;2;23;45;214"},
		{"fg=not_a_color", ""},
	} {
		t.Run(tt.attr, func(t *testing.T) {
			assert.Equal(t, tt.code, ParseCodeFromAttr(tt.attr))
			input := "<" + tt.attr + ">text</>"
			want := input
			if tt.code != "" {
				want = "\x1b[" + tt.code + "mtext\x1b[0m"
			}
			assert.Equal(t, want, p.Parse(input))
		})
	}
}

func TestParseCodeFromAttr_c256(t *testing.T) {
	is := assert.New(t)

	s := ParseCodeFromAttr("fg=34")
	is.Equal("38;5;34", s)

	s = ParseCodeFromAttr("bg=56")
	is.Equal("48;5;56", s)

	s = ParseCodeFromAttr("fg=175; bg=56")
	is.Equal("38;5;175;48;5;56", s)
}

func TestParseCodeFromAttr_hex_rgb(t *testing.T) {
	is := assert.New(t)

	// --- hex code

	s := ParseCodeFromAttr("fg=e7b2a1")
	is.Equal("38;2;231;178;161", s)

	s = ParseCodeFromAttr("fg=e7b2a1;bg=c2c2c2")
	is.Equal("38;2;231;178;161;48;2;194;194;194", s)

	// --- rgb code

	s = ParseCodeFromAttr("fg=231,178,161")
	is.Equal("38;2;231;178;161", s)

	s = ParseCodeFromAttr("bg=231,178,161")
	is.Equal("48;2;231;178;161", s)
}

func TestPrint(t *testing.T) {
	enableColorForTest(t)
	is := assert.New(t)

	s := Sprint()
	is.Equal("", s)

	// force open color render for testing
	buf := forceOpenColorRender()
	defer resetColorRender()

	is.True(len(GetColorTags()) > 0)
	is.True(IsDefinedTag("info"))
	is.Equal("0;32", GetTagCode("info"))
	is.Equal("", GetTagCode("not-exist"))

	s = Sprint("<red>MSG</>")
	is.Equal("\x1b[0;31mMSG\x1b[0m", s)

	s = Sprint("<red>H</><green>I</>")
	is.Equal("\x1b[0;31mH\x1b[0m\x1b[0;32mI\x1b[0m", s)

	s = Sprintf("<red>%s</>", "MSG")
	is.Equal("\x1b[0;31mMSG\x1b[0m", s)

	// Print
	Print("<red>MSG</>")
	is.Equal("\x1b[0;31mMSG\x1b[0m", buf.String())
	buf.Reset()

	// Printf
	Printf("<red>%s</>", "MSG")
	is.Equal("\x1b[0;31mMSG\x1b[0m", buf.String())
	buf.Reset()

	// Println
	Println("<red>MSG</>")
	is.Equal("\x1b[0;31mMSG\x1b[0m\n", buf.String())
	buf.Reset()

	Println("<red>hello</>", "world")
	is.Equal("\x1b[0;31mhello\x1b[0m world\n", buf.String())
	buf.Reset()

	// Fprint
	Fprint(buf, "<red>MSG</>")
	is.Equal("\x1b[0;31mMSG\x1b[0m", buf.String())
	buf.Reset()

	// Fprintln
	Fprintln(buf, "<red>MSG</>")
	is.Equal("\x1b[0;31mMSG\x1b[0m\n", buf.String())
	buf.Reset()
	Fprintln(buf, "<red>hello</>", "world")
	is.Equal("\x1b[0;31mhello\x1b[0m world\n", buf.String())
	buf.Reset()

	// Fprintf
	Fprintf(buf, "<red>%s</>", "MSG")
	is.Equal("\x1b[0;31mMSG\x1b[0m", buf.String())
	buf.Reset()

	// Lprint
	logger := log.New(buf, "", 0)
	Lprint(logger, "<red>MSG</>\n")
	is.Equal("\x1b[0;31mMSG\x1b[0m\n", buf.String())
	buf.Reset()

	NotRenderTag()
	Fprintf(buf, "<red>%s</>", "MSG")
	is.Equal("<red>MSG</>", buf.String())
	buf.Reset()

	ResetOptions()
}

func TestWrapTag(t *testing.T) {
	at := assert.New(t)
	at.Equal("<info>text</>", WrapTag("text", "info"))
	at.Equal("", WrapTag("", "info"))
	at.Equal("text", WrapTag("text", ""))
}

func TestApplyTag(t *testing.T) {
	enableColorForTest(t)
	forceOpenColorRender()
	defer resetColorRender()
	at := assert.New(t)
	at.Equal("\x1b[0;32mMSG\x1b[0m", ApplyTag("info", "MSG"))
}

func TestClearTagPreservesEmptyBrackets(t *testing.T) {
	assert.Eq(t, "WHERE id <> 0", ClearTag("<info>WHERE id <> 0</>"))
}

func TestClearTag(t *testing.T) {
	is := assert.New(t)
	is.Equal("text", ClearTag("text"))
	is.Equal("text", ClearTag("<err>text</>"))
	is.Equal("abc error def info text", ClearTag("abc <err>error</> def <info>info text</>"))

	str := `abc <err>err-text</>
def <info>info text
</>`
	ret := ClearTag(str)
	is.Contains(ret, "def info")
	is.NotContains(ret, "</>")

	str = "abc <err>text</> def<d>"
	ret = ClearTag(str)
	is.Equal("abc text def", ret)
	is.NotContains(ret, "<err>")
}

// With color disabled, only color tags are removed, the same as with color enabled.
func TestSprintColorDisabledKeepsOtherText(t *testing.T) {
	defer func(old bool) { Enable = old }(Enable)
	forceOpenColorRender()
	defer resetColorRender()

	for str, want := range map[string]string{
		"<info>text</> <fg=red;op=bold>more</>": "text more",
		"<info>Usage:</> app <name> [file]":     "Usage: app <name> [file]",
		"<info>set <key=value></>":              "set <key=value>",
		"<unknown>text</>":                      "<unknown>text</>",
	} {
		Enable = true
		assert.Eq(t, want, ClearCode(Sprint(str)))
		Enable = false
		assert.Eq(t, want, Sprint(str))
	}
}

func TestDisabledColorStripsCodesOutsideTags(t *testing.T) {
	oldEnable, oldLevel, oldRenderTag := Enable, colorLevel, RenderTag
	t.Cleanup(func() { Enable, colorLevel, RenderTag = oldEnable, oldLevel, oldRenderTag })

	const colored = "\x1b[31merror\x1b[0m"
	const mixed = colored + " <info>in</> <file>"
	Enable, colorLevel, RenderTag = true, LevelRgb, true
	assert.Eq(t, colored, Sprint(colored))

	for _, tc := range []struct {
		name   string
		enable bool
		level  Level
	}{
		{"disabled", false, LevelRgb},
		{"unsupported", true, LevelNo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Enable, colorLevel, RenderTag = tc.enable, tc.level, true
			assert.Eq(t, "error", Sprint(colored))
			assert.Eq(t, "error in <file>", Sprintf("%s", mixed))
			var out strings.Builder
			Fprintln(&out, colored, "<info>in</>", "<file>")
			assert.Eq(t, "error in <file>\n", out.String())

			NotRenderTag()
			assert.Eq(t, "error <info>in</> <file>", Render(mixed))
		})
	}
}

func TestTag_Print(t *testing.T) {
	enableColorForTest(t)
	buf := forceOpenColorRender()
	defer resetColorRender()
	is := assert.New(t)

	s := Tag("info").Sprint("msg")
	is.Equal("\x1b[0;32mmsg\x1b[0m", s)

	s = Tag("info").Sprintf("m%s", "sg")
	is.Equal("\x1b[0;32mmsg\x1b[0m", s)

	info := Tag("info")

	// Tag.Print
	info.Print("msg")
	is.Equal("\x1b[0;32mmsg\x1b[0m", buf.String())
	buf.Reset()

	// Tag.Println
	info.Println("msg")
	is.Equal("\x1b[0;32mmsg\x1b[0m\n", buf.String())
	buf.Reset()

	// Tag.Printf
	info.Printf("m%s", "sg")
	is.Equal("\x1b[0;32mmsg\x1b[0m", buf.String())
	buf.Reset()

	mga := Tag("mga")

	// Tag.Print
	mga.Print("msg")
	is.Equal("\x1b[0;35mmsg\x1b[0m", buf.String())
	buf.Reset()

	// Tag.Println
	mga.Println("msg", "more")
	is.Equal("\x1b[0;35mmsg more\x1b[0m\n", buf.String())
	buf.Reset()

	// Tag.Printf
	mga.Printf("m%s", "sg")
	is.Equal("\x1b[0;35mmsg\x1b[0m", buf.String())
	buf.Reset()
}

func TestTagSprintRegisteredStyle(t *testing.T) {
	oldEnable := Enable
	Enable = true
	defer func() { Enable = oldEnable }()
	buf := forceOpenColorRender()
	defer resetColorRender()

	const name = "customTagSprint"
	AddStyle(name, New(FgRed, OpBold))
	defer delete(Styles, name)

	tag := Tag(name)
	tag.Print("status")
	assert.Eq(t, "\x1b[31;1mstatus\x1b[0m", buf.String())
	assert.Eq(t, buf.String(), tag.Sprint("status"))

	buf.Reset()
	tag.Printf("status %d", 3)
	assert.Eq(t, "\x1b[31;1mstatus 3\x1b[0m", buf.String())
	assert.Eq(t, buf.String(), tag.Sprintf("status %d", 3))

	// A tag without a registered style falls back to its built-in code.
	assert.Eq(t, "\x1b[0;35mstatus\x1b[0m", Tag("mga").Sprint("status"))
	assert.Eq(t, "status", Tag("unknownTag").Sprint("status"))
}

func TestTagSpacedLists(t *testing.T) {
	enableColorForTest(t)
	const attr = "fg=23, 45, 214; bg=1 , 2 , 3; op=bold, underscore"
	const want = "38;2;23;45;214;48;2;1;2;3;1;4"
	assert.Eq(t, want, ParseCodeFromAttr(attr))
	assert.Eq(t, "31", ParseCodeFromAttr("fg=red;bg=12 , 300, 1"))
	assert.Empty(t, ParseCodeFromAttr("fg=12 , , 34"))

	forceOpenColorRender()
	defer resetColorRender()
	tag := "<" + attr + ">text</>"
	assert.Eq(t, "\x1b["+want+"mtext\x1b[0m", Sprint(tag))
	assert.Eq(t, "text", ClearTag(tag))
}

func TestParseCodeFromAttr_outOfRange(t *testing.T) {
	// values that are not a valid 256 code or rgb triple must not produce a broken SGR code
	for _, attr := range []string{
		"fg=300", "bg=256", "fg=999;bg=256",
		"fg=300,1,2", "bg=1,2", "fg=1,2,3,4", "fg=1,,3", "fg=a,b,c",
		"fg=12,", "bg=12,,", "fg=1,2,3,",
	} {
		assert.Empty(t, ParseCodeFromAttr(attr), attr)
	}

	assert.Eq(t, "38;5;255", ParseCodeFromAttr("fg=255"))
	assert.Eq(t, "1", ParseCodeFromAttr("op=bold;fg=12,"))
	assert.Eq(t, "48;2;231;178;161", ParseCodeFromAttr("bg=231,178,161"))
}

func TestTagAttributeBoundaries(t *testing.T) {
	for _, tt := range []struct{ attr, want string }{
		{"cfg=red;dbg=blue;shop=bold", ""},
		{"label=fg=red", ""},
		{"cfg=red;bg=blue;shop=bold", "44"},
		{"fg=red;bg=blue;op=bold", "31;44;1"},
		{"fg=red bg=blue op=bold", "31;44;1"},
	} {
		t.Run(tt.attr, func(t *testing.T) {
			assert.Eq(t, tt.want, ParseCodeFromAttr(tt.attr))
		})
	}

	// A literal configuration label must not consume the next color tag.
	oldEnable, oldLevel := Enable, colorLevel
	Enable, colorLevel = true, LevelRgb
	t.Cleanup(func() { Enable, colorLevel = oldEnable, oldLevel })
	got := NewTagParser().Parse("<cfg=red> status: <green>ok</>")
	assert.Eq(t, "<cfg=red> status: \x1b[0;32mok\x1b[0m", got)
}
