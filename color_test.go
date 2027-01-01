package color

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/gookit/assert"
)

func Example() {
	// quick use like fmt.Print*
	Red.Println("Simple to use color")
	Green.Print("Simple to use color")
	Cyan.Printf("Simple to use %s\n", "color")
	Gray.Printf("Simple to use %s\n", "color")
	Blue.Printf("Simple to use %s\n", "color")
	Yellow.Printf("Simple to use %s\n", "color")
	Magenta.Printf("Simple to use %s\n", "color")

	// use like func
	red := FgRed.Render
	green := FgGreen.Render
	fmt.Printf("%s line %s library\n", red("Command"), green("color"))

	// custom color
	New(FgWhite, BgBlack).Println("custom color style")

	// can also:
	Style{FgCyan, OpBold}.Println("custom color style")

	// internal theme/style:
	Info.Tips("message")
	Info.Prompt("message")
	Info.Println("info message")
	Warn.Println("warning message")
	Error.Println("error message")
	Danger.Println("danger message")

	// use style tag
	Print("<suc>he</><comment>llo</>, <cyan>wel</><red>come</>\n")

	// apply a style tag
	Tag("info").Println("info style text")

	// prompt message
	Info.Prompt("prompt style message")
	Warn.Prompt("prompt style message")

	// tips message
	Info.Tips("tips style message")
	Warn.Tips("tips style message")
}

var topBuf = new(bytes.Buffer)

/*************************************************************
 * test global methods
 *************************************************************/

func TestResetOptionsHonorsNoColor(t *testing.T) {
	oldEnable, oldRenderTag, oldOutput, oldLevel := Enable, RenderTag, output, colorLevel
	defer func() {
		Enable, RenderTag, output, colorLevel = oldEnable, oldRenderTag, oldOutput, oldLevel
	}()
	colorLevel = Level16

	t.Setenv("NO_COLOR", "1")
	Enable = true
	ResetOptions()
	assert.Eq(t, "ok", Red.Sprint("ok"))
	assert.Eq(t, "ok", Sprint("<red>ok</>"))

	t.Setenv("NO_COLOR", "")
	Disable()
	ResetOptions()
	assert.Eq(t, "\x1b[31mok\x1b[0m", Red.Sprint("ok"))
}

func TestSet(t *testing.T) {
	is := assert.New(t)

	fmt.Println("support color:", SupportColor())
	fmt.Println("color level:", TermColorLevel())
	fmt.Println("current OS:", runtime.GOOS)

	// disable
	old := Disable()
	num, err := Set(FgGreen)
	is.Nil(err)
	is.Equal(0, num)

	num, err = Reset()
	is.Nil(err)
	is.Equal(0, num)
	Enable = old // revert

	// set enable
	Enable = true
	// if os.Getenv("GITHUB_ACTION") != "" {
	// 	fmt.Println("--- Skip run the tests on Github Action")
	// 	return
	// }

	num, err = Set(FgGreen)
	is.Equal(0, num)
	is.NoError(err)
	fmt.Print("set fg is green")
	_, err = Reset()
	is.NoError(err)
	fmt.Println()

	if runtime.GOOS == "windows" {
		fd := uintptr(syscall.Stdout)
		// if run test by goland, will return false
		if IsTerminal(fd) {
			fmt.Println("- IsTerminal return TRUE")
		} else {
			fmt.Println("- IsTerminal return FALSE")
		}
	} else {
		is.True(IsTerminal(os.Stdout.Fd()))
		// is.False(IsLikeInCmd())
		is.Empty(InnerErrs())
	}

	// set
	topBuf.Reset()
	SetOutput(topBuf)
	num, err = Set(FgGreen)
	str := topBuf.String()
	topBuf.Reset()

	is.Equal(0, num)
	is.NoError(err)
	is.Equal("\x1b[32m", str)

	// unset
	_, err = Reset()
	str = topBuf.String()
	is.NoError(err)
	is.Equal("\x1b[0m", str)
}

func TestSupportColor(t *testing.T) {
	is := assert.New(t)

	if SupportTrueColor() {
		is.True(SupportColor())
		is.True(Support256Color())
	}

	if Support256Color() {
		is.True(SupportColor())
	} else {
		is.False(SupportTrueColor())
	}

	if false == SupportColor() {
		is.False(Support256Color())
		is.False(SupportTrueColor())
	}
}

func TestEmptyStyledMessage(t *testing.T) {
	oldEnable := Enable
	Enable = true
	ForceColor()
	defer func() {
		Enable = oldEnable
		RevertColorLevel()
	}()

	assert.Eq(t, "", Red.Sprint(""))
	assert.Eq(t, "", Red.Sprint("", ""))
	assert.Eq(t, "", Red.Renderln())
	assert.Eq(t, "", Red.Renderln(""))
	assert.Eq(t, "|      |", fmt.Sprintf("|%6s|", Red.Sprint("")))

	// Two empty arguments still produce a space between them.
	assert.Eq(t, Red.Sprint(" "), Red.Renderln("", ""))
}

func TestRenderCode(t *testing.T) {
	// force open color render for testing
	ForceColor()
	defer resetColorRender()

	is := assert.New(t)
	is.True(SupportColor())

	// RenderWithSpaces
	str := RenderWithSpaces("", "Hi,", "babe")
	is.Equal("Hi, babe", str)

	str = RenderWithSpaces("36;1", "Hi,", "babe")
	is.Equal("\x1b[36;1mHi, babe\x1b[0m", str)

	str = RenderWithSpaces("36;1", "Hi")
	is.Equal("\x1b[36;1mHi\x1b[0m", str)

	str = RenderWithSpaces("36;1", 123)
	is.Equal("\x1b[36;1m123\x1b[0m", str)

	// RenderCode
	str = RenderCode("36;1", "Hi,", "babe")
	is.Equal("\x1b[36;1mHi,babe\x1b[0m", str)

	str = RenderCode("36;1", 123)
	is.Equal("\x1b[36;1m123\x1b[0m", str)

	str = RenderCode("36;1", "Ab")
	is.Equal("\x1b[36;1mAb\x1b[0m", str)

	str = RenderCode("36;1", "Ab", "CD")
	is.Equal("\x1b[36;1mAbCD\x1b[0m", str)

	str = RenderCode("36;1", "Ab", "CD", 23)
	is.Equal("\x1b[36;1mAbCD23\x1b[0m", str)

	str = RenderCode("36;1", "Ab", 12)
	is.Equal("\x1b[36;1mAb12\x1b[0m", str)

	str = RenderCode("36;1", 12, "Ab")
	is.Equal("\x1b[36;1m12Ab\x1b[0m", str)

	str = RenderCode("36;1")
	is.Equal("", str)

	// disable color
	Disable()
	str = RenderCode("36;1", "Te", "xt")
	is.Equal("Text", str)

	str = RenderWithSpaces("36;1", "Te", "xt")
	is.Equal("Te xt", str)
	Enable = true

	// RenderString
	str = RenderString("36;1", "Text")
	is.Equal("\x1b[36;1mText\x1b[0m", str)
	str = RenderString("", "Text")
	is.Equal("Text", str)
	str = RenderString("36;1", "")
	is.Equal("", str)

	// disable color
	Disable()
	str = RenderString("36;1", "Text")
	is.Equal("Text", str)
	Enable = true

	// disable color
	Disable()
	str = RenderString("36;1", "Text")
	is.Equal("Text", str)
	Enable = true

	is.Empty(InnerErrs())
}

func TestClearCode(t *testing.T) {
	is := assert.New(t)

	is.Equal("Text", ClearCode("Text"))
	is.Equal("Text", ClearCode("\033[36;1mText\x1b[0m"))
	// 8bit
	is.Equal("Text", ClearCode("\x1b[38;5;242mText\x1b[0m"))
	// 24bit
	is.Equal("Text", ClearCode("\x1b[38;2;30;144;255mText\x1b[0m"))
	is.Equal("Text other", ClearCode("\033[36;1mText\x1b[0m other"))
}

func TestClearCode_withoutFullReset(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"foreground", "\x1b[31mred", "red"},
		{"indexed", "\x1b[38;5;242mgray", "gray"},
		{"rgb", "\x1b[38;2;30;144;255mblue", "blue"},
		{"selective reset", "\x1b[31mred\x1b[39m", "red"},
		{"bold reset", "bold\x1b[1mtext\x1b[22m", "boldtext"},
		{"plain", "text", "text"},
		{"literal suffix", "[0m is text", "[0m is text"},
		{"other escape", "\x1b[2Ktext", "\x1b[2Ktext"},
		{"incomplete code", "\x1b[31", "\x1b[31"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Eq(t, tc.want, ClearCode(tc.input))
		})
	}
}

func TestRender_withoutColorRemovesUnresetCodes(t *testing.T) {
	oldEnable, oldLevel := Enable, colorLevel
	defer func() { Enable, colorLevel = oldEnable, oldLevel }()

	for _, tc := range []struct {
		name   string
		enable bool
		level  Level
	}{
		{"disabled", false, LevelRgb},
		{"unsupported", true, LevelNo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Enable, colorLevel = tc.enable, tc.level
			assert.Eq(t, "red", RenderCode("34", "\x1b[31mred"))
			assert.Eq(t, "red", RenderString("34", "\x1b[31mred"))
			assert.Eq(t, "red text", RenderWithSpaces("34", "\x1b[31mred", "text"))
		})
	}
}

/*************************************************************
 * test printer
 *************************************************************/

func TestPrinter(t *testing.T) {
	buf := forceOpenColorRender()
	defer resetColorRender()
	at := assert.New(t)

	p := NewPrinter("48;5;132")

	// Color256.Sprint
	str := p.Sprint("msg")
	at.Equal("\x1b[48;5;132mmsg\x1b[0m", str)
	// Color256.Sprintf
	str = p.Sprintf("msg")
	at.Equal("\x1b[48;5;132mmsg\x1b[0m", str)

	at.False(p.IsEmpty())
	at.Equal("48;5;132", p.String())

	// Color256.Print
	p.Print("MSG")
	str = buf.String()
	buf.Reset()
	at.Equal("\x1b[48;5;132mMSG\x1b[0m", str)

	// Color256.Printf
	p.Printf("A %s", "MSG")
	str = buf.String()
	buf.Reset()
	at.Equal("\x1b[48;5;132mA MSG\x1b[0m", str)

	// Color256.Println
	p.Println("MSG")
	str = buf.String()
	buf.Reset()
	at.Equal("\x1b[48;5;132mMSG\x1b[0m\n", str)
}

func TestPrinter_NoColor(t *testing.T) {
	buf := forceOpenColorRender()
	defer resetColorRender()
	at := assert.New(t)

	p := &Printer{Code: "48;5;132", NoColor: true}

	at.Equal("48;5;132", p.String())
	at.False(p.IsEmpty())
	at.Equal("msg", p.Sprint("msg"))
	at.Equal("A msg", p.Sprintf("A %s", "msg"))

	p.Print("MSG")
	at.Equal("MSG", buf.String())
	buf.Reset()

	p.Printf("A %s", "MSG")
	at.Equal("A MSG", buf.String())
	buf.Reset()

	p.Println("MSG")
	at.Equal("MSG\n", buf.String())
	buf.Reset()
}

func TestPrinter_NoColorNested(t *testing.T) {
	oldEnable := Enable
	Enable = true
	defer func() { Enable = oldEnable }()
	buf := forceOpenColorRender()
	defer resetColorRender()

	p := &Printer{Code: "32", NoColor: true}
	field := Red.Sprint("状态")
	value := Blue.Sprint("ready")
	const want = "状态=ready 100%"
	assert.Eq(t, want, p.Sprint(field, "=", value, " 100%"))
	assert.Eq(t, want, p.Sprintf("%s=%s 100%%", field, value))

	p.Print(field, "=", value, " 100%")
	p.Printf(" %s=%s 100%%", field, value)
	p.Println("!", field, value)
	assert.Eq(t, want+" "+want+"! 状态 ready\n", buf.String())

	p.NoColor = false
	assert.Eq(t, Green.Sprint(field), p.Sprint(field))
}

/*************************************************************
 * test 16 color
 *************************************************************/

func TestColor16(t *testing.T) {
	buf := forceOpenColorRender()
	defer resetColorRender()
	is := assert.New(t)

	is.True(Bold.IsValid())
	r := Bold.Render("text")
	is.Equal("\x1b[1mtext\x1b[0m", r)
	r = LightYellow.Text("text")
	is.Equal("\x1b[93mtext\x1b[0m", r)
	r = LightWhite.Sprint("text")
	is.Equal("\x1b[97mtext\x1b[0m", r)
	r = White.Render("test", "spaces")
	is.Equal("\x1b[37mtestspaces\x1b[0m", r)
	r = Black.Renderln("test", "spaces")
	is.Equal("\x1b[30mtest spaces\x1b[0m", r)

	str := Red.Sprintf("A %s", "MSG")
	is.Equal("red", Red.Name())
	is.Equal("\x1b[31mA MSG\x1b[0m", str)
	is.Equal("unknown", Basic(123).Name())

	// Color.Print
	FgGray.Print("MSG")
	str = buf.String()
	is.Equal("\x1b[90mMSG\x1b[0m", str)
	buf.Reset()

	// Color.Printf
	BgGray.Printf("A %s", "MSG")
	str = buf.String()
	is.Equal("\x1b[100mA MSG\x1b[0m", str)
	buf.Reset()

	// Color.Println
	LightMagenta.Println("MSG")
	str = buf.String()
	is.Equal("\x1b[95mMSG\x1b[0m\n", str)
	is.Equal("lightMagenta", LightMagenta.Name())
	buf.Reset()

	LightMagenta.Println()
	str = buf.String()
	is.Equal("\n", str)
	buf.Reset()

	LightCyan.Print("msg")
	LightRed.Printf("m%s", "sg")
	LightGreen.Println("msg")
	str = buf.String()
	is.Equal("\x1b[96mmsg\x1b[0m\x1b[91mmsg\x1b[0m\x1b[92mmsg\x1b[0m\n", str)
	buf.Reset()

	// Color.Darken
	blue := LightBlue.Darken()
	is.Equal(94, int(LightBlue))
	is.Equal(34, int(blue))
	c := Color(120).Darken()
	is.Equal(120, int(c))

	// Color.Light
	lightCyan := Cyan.Light()
	is.Equal(36, int(Cyan))
	is.Equal(96, int(lightCyan))
	c = Bit4(120).Light()
	is.Equal(120, int(c))

	// Colors vars
	_, ok := FgColors["red"]
	is.True(ok)
	_, ok = ExFgColors["lightRed"]
	is.True(ok)
	_, ok = BgColors["red"]
	is.True(ok)
	_, ok = ExBgColors["lightRed"]
	is.True(ok)
}

func TestColorDarkenRanges(t *testing.T) {
	assert.Equal(t, FgWhite, FgLightWhite.Darken())
	assert.Equal(t, BgBlack, BgDarkGray.Darken())

	// The gap between bright foreground and background codes must stay invalid.
	for _, c := range []Color{98, 99} {
		assert.Equal(t, c, c.Darken())
	}
}

func TestColor_check(t *testing.T) {
	assert.True(t, Cyan.IsValid())
	assert.True(t, BgCyan.IsValid())

	// is fg
	assert.True(t, Cyan.IsFg())
	assert.False(t, BgCyan.IsFg())

	// is bg
	assert.False(t, Cyan.IsBg())
	assert.True(t, BgCyan.IsBg())

	// is option
	assert.False(t, Cyan.IsOption())
	assert.False(t, BgCyan.IsOption())
	assert.True(t, Bold.IsOption())
}

func TestColorIsValidRanges(t *testing.T) {
	for _, c := range []Color{0, 9, FgBlack, FgWhite, FgDefault, BgBlack, BgWhite, BgDefault, FgDarkGray, FgLightWhite, BgLightWhite} {
		assert.True(t, c.IsValid())
	}
	for _, c := range []Color{10, 29, 38, 48, 50, 89, 98, 99, 108} {
		assert.False(t, c.IsValid())
	}
}

func TestColor_IsValid_HiBgMax(t *testing.T) {
	assert.True(t, BgLightWhite.IsBg())
	assert.True(t, BgLightWhite.IsValid())
	assert.True(t, BgHiWhite.IsValid())
	assert.False(t, Color(HiBgMax+1).IsValid())
}

func TestColor_convert(t *testing.T) {
	assert.Equal(t, "36", Cyan.ToFg().Code())
	assert.Equal(t, "46", Cyan.ToBg().Code())
	assert.Equal(t, "46", BgCyan.ToBg().Code())
	assert.Equal(t, "36", BgCyan.ToFg().Code())

	assert.Equal(t, "106", HiCyan.ToBg().Code())
	assert.Equal(t, "93", BgHiYellow.ToFg().Code())
	assert.Equal(t, "105", BgHiMagenta.ToBg().Code())

	assert.Equal(t, "104;253;254", HiCyan.RGB().Code())
	assert.Equal(t, "38;2;104;253;254", HiCyan.RGB().FullCode())

	assert.Equal(t, "104;253;254", HiCyan.ToBg().RGB().Code())
	assert.Equal(t, "48;2;104;253;254", HiCyan.ToBg().RGB().FullCode())

	assert.Equal(t, "5", OpBlink.ToFg().Code())
	assert.Equal(t, "5", OpBlink.ToBg().Code())
}

func TestColor_C256(t *testing.T) {
	assert.True(t, Bold.C256().IsEmpty())

	Red.C256().Println("fg: basic to 256 color")
	BgRed.C256().Println("bg: basic to 256 color")
	assert.Equal(t, "160", Red.C256().Code())
	assert.Equal(t, "38;5;160", Red.C256().FullCode())
	assert.Equal(t, "48;5;160", BgRed.C256().FullCode())

	LightCyan.C256().Println("fg: basic to 256 color")
	BgHiCyan.C256().Println("bg: basic to 256 color")

	assert.Equal(t, "203", LightRed.C256().Code())
	assert.Equal(t, "38;5;203", LightRed.C256().FullCode())
	assert.Equal(t, "203", BgLightRed.C256().Code())
	assert.Equal(t, "48;5;203", BgLightRed.C256().FullCode())

	Basic(167).C256().Println("invalid basic color code to 256")
}

func TestColor_RGB(t *testing.T) {
	assert.True(t, Bold.RGB().IsEmpty())

	fmt.Println("------- 16-color code:")
	for u, s := range Basic2nameMap() {
		if u < 10 { // is option
			continue
		}

		fmt.Println(s, Color(u).RGB().Hex(), Color(u).RGB().Color())
	}

	fmt.Println("------- 256-color code:")
	for u, s := range basic2nameMap {
		if u < 10 { // is option
			continue
		}

		fmt.Println(s, Color(u).RGB().Hex(), Color(u).RGB().C256().Value())
	}
}

func TestPrintBasicColor(t *testing.T) {
	fmt.Println("Foreground colors:")
	for name, c := range FgColors {
		c.Print(" ", name, " ")
	}

	fmt.Println("\nBackground colors:")
	for name, c := range BgColors {
		c.Print(" ", name, " ")
	}

	fmt.Println("\nBasic Options:")
	for name, c := range AllOptions {
		c.Print(" ", name, " ")
	}

	fmt.Println("\nExtra foreground colors:")
	for name, c := range ExFgColors {
		c.Print(" ", name, " ")
	}

	fmt.Println("\nExtra background colors:")
	for name, c := range ExBgColors {
		c.Print(" ", name, " ")
	}

	fmt.Println()
	fmt.Println()
}

func TestQuickFunc(t *testing.T) {
	// inline func
	testFuncs := []func(...any){
		Redp,
		Bluep,
		Cyanp,
		Grayp,
		Greenp,
		Yellowp,
		Magentap,
	}
	fmt.Println("--- quick inline message print:")
	for i, fn := range testFuncs {
		if i == 3 {
			fmt.Println()
		}
		fn("inline message,")
	}
	fmt.Println()

	// format func
	testFuncs2 := []func(tpl string, vs ...any){
		Redf,
		Bluef,
		Cyanf,
		Grayf,
		Greenf,
		Yellowf,
		Magentaf,
	}
	fmt.Println("--- quick format message print:")
	for i, fn := range testFuncs2 {
		if i == 3 {
			fmt.Println()
		}
		fn("format %s,", "message")
	}
	fmt.Println()

	// line func
	testFuncs = []func(...any){
		Redln,
		Blueln,
		Cyanln,
		Grayln,
		Greenln,
		Yellowln,
		Magentaln,
	}
	fmt.Println("--- quick line message print:")
	for _, fn := range testFuncs {
		fn("quick line message.")
	}
}

/*************************************************************
 * test 256 color
 *************************************************************/

func TestColor256_Print(t *testing.T) {
	is := assert.New(t)
	c := Bit8(132)
	c.Print("c256 message")
	is.Equal(uint8(132), c.Value())
	is.Equal("38;5;132", c.String())
	rgb := c.RGBColor()
	rgb.Print(" => to rgb message")
	fmt.Println()
	is.Equal([]int{175, 95, 135}, rgb.Values())
	is.Equal("38;2;175;95;135", rgb.String())

	buf := forceOpenColorRender()
	defer resetColorRender()

	// empty
	c = Color256{1: 99}
	is.False(c.IsBg())
	is.True(c.IsEmpty())
	is.Equal("", c.String())

	// fg
	c = Bit8(132)
	is.True(c.IsFg())
	is.False(c.IsBg())
	is.False(c.IsEmpty())
	is.Equal(uint8(132), c.Value())
	is.Equal("38;5;132", c.String())

	// Color256.Sprint
	str := c.Sprint("msg")
	is.Equal("\x1b[38;5;132mmsg\x1b[0m", str)
	// Color256.Sprintf
	str = c.Sprintf("msg")
	is.Equal("\x1b[38;5;132mmsg\x1b[0m", str)

	// bg
	c = Bit8(132, true)
	is.False(c.IsEmpty())
	is.Equal("48;5;132", c.String())

	c = C256(132)
	// Color256.Print
	c.Print("MSG")
	str = buf.String()
	is.Equal("\x1b[38;5;132mMSG\x1b[0m", str)
	buf.Reset()

	// Color256.Printf
	c.Printf("A %s", "MSG")
	str = buf.String()
	is.Equal("\x1b[38;5;132mA MSG\x1b[0m", str)
	buf.Reset()

	// Color256.Println
	c.Println("MSG", "TEXT")
	str = buf.String()
	is.Equal("\x1b[38;5;132mMSG TEXT\x1b[0m\n", str)
	buf.Reset()
}

func TestColor256_conv(t *testing.T) {
	oldEnable, oldLevel := Enable, colorLevel
	defer func() { Enable, colorLevel = oldEnable, oldLevel }()
	Enable, colorLevel = true, LevelRgb

	for _, tt := range []struct {
		name   string
		index  uint8
		fg, bg Color
	}{
		{"black", 0, FgBlack, BgBlack},
		{"white", 15, FgLightWhite, BgLightWhite},
		{"cube black", 16, FgBlack, BgBlack},
		{"cube blue", 21, FgLightBlue, BgLightBlue},
		{"muted magenta", 132, FgMagenta, BgMagenta},
		{"cube red", 196, FgLightRed, BgLightRed},
		{"cube white", 231, FgLightWhite, BgLightWhite},
		{"gray", 244, FgDarkGray, BgDarkGray},
	} {
		for _, isBg := range []bool{false, true} {
			c := C256(tt.index, isBg)
			original := c
			want := tt.fg
			if isBg {
				want = tt.bg
			}
			for name, got := range map[string]Color{"Basic": c.Basic(), "C16": c.C16()} {
				t.Run(fmt.Sprintf("%s/bg=%t/%s", tt.name, isBg, name), func(t *testing.T) {
					assert.Equal(t, want, got)
					assert.Equal(t, isBg, got.IsBg())
					assert.Equal(t, !isBg, got.IsFg())
					assert.Equal(t, fmt.Sprintf("\x1b[%dmconverted\x1b[0m", want), got.Sprint("converted"))
					assert.Equal(t, original, c)
				})
			}
		}
	}
}

func TestColor256_conv_controls(t *testing.T) {
	assert.Equal(t, "38;5;196", C256(196).String())
	assert.Equal(t, "48;5;196", C256(196, true).String())
	assert.Equal(t, RGB(255, 0, 0), C256(196).RGB())
	assert.Equal(t, RGB(255, 0, 0, true), C256(196, true).RGB())
	assert.Equal(t, FgLightRed, RGB(255, 0, 0).Basic())
	assert.Equal(t, BgLightRed, RGB(255, 0, 0, true).Basic())
}

func TestColor256_set_reset(t *testing.T) {
	_, err := Reset()
	assert.NoError(t, err)

	c := C256(132)

	assert.NoError(t, c.Set())
	fmt.Println("a message on color 256 set.")
	assert.NoError(t, c.Reset())
	fmt.Println()
}

func TestColor256_AsBg(t *testing.T) {
	is := assert.New(t)
	c := C256(132)
	c.Println("c256: fg-132")
	is.False(c.IsBg())
	is.True(c.IsFg())

	c = c.ToBg()
	is.True(c.IsBg())
	is.False(c.IsFg())
	c.Println("c256: fg-132 to bg")

	c = C256(132, true)
	c.Println("c256: 132 bg")
	is.True(c.IsBg())
	is.False(c.IsFg())

	c = c.ToFg()
	is.False(c.IsBg())
	is.True(c.IsFg())
	c.Println("c256: bg-132 to fg")
}

func TestStyle256SetReplacesOptions(t *testing.T) {
	s := S256().Set(1, 2, OpBold)
	s.Set(3, 4, OpItalic)
	assert.Equal(t, "38;5;3;48;5;4;3", s.String())
	s.AddOpts(OpBold)
	assert.Equal(t, "38;5;3;48;5;4;3;1", s.String())
	s.Set(5, 6)
	assert.Equal(t, "38;5;5;48;5;6", s.String())
}

func TestStyle256(t *testing.T) {
	is := assert.New(t)

	ForceColor()
	s := S256(192, 38)
	s.Println("style 256 colored text")
	is.Equal("\x1b[38;5;192;48;5;38m MSG \x1b[0m", s.Sprint(" MSG "))

	s.SetOpts(Opts{OpUnderscore})
	s.Println("style 256 colored text - with option OpUnderscore")
	is.Equal("\x1b[38;5;192;48;5;38;4m MSG \x1b[0m", s.Sprint(" MSG "))

	s.AddOpts(OpBold)
	s.Println("style 256 colored text - add option OpBold")
	is.Equal("\x1b[38;5;192;48;5;38;4;1m MSG \x1b[0m", s.Sprint(" MSG "))

	buf := forceOpenColorRender()
	defer resetColorRender()

	// empty
	s = S256()
	is.Equal("", s.String())
	is.Equal("MSG", s.Sprint("MSG"))

	// only fg
	s = S256(132)
	is.Equal("38;5;132", s.String())
	is.Equal("\x1b[38;5;132mMSG\x1b[0m", s.Sprint("MSG"))
	is.Equal("\x1b[38;5;132mMSG\x1b[0m", s.Sprintf("%s", "MSG"))

	// only bg
	s = S256(132)
	is.Equal("38;5;132", s.String())
	is.Equal("\x1b[38;5;132mMSG\x1b[0m", s.Sprint("MSG"))

	// fg and bg
	s = S256(132, 23)
	is.Equal("38;5;132;48;5;23", s.String())
	is.Equal("\x1b[38;5;132;48;5;23mMSG\x1b[0m", s.Sprint("MSG"))

	s = S256().Set(132, 23)
	is.Equal("38;5;132;48;5;23", s.String())
	is.Equal("\x1b[38;5;132;48;5;23mMSG\x1b[0m", s.Sprint("MSG"))
	s = S256().Set(132, 23, OpStrikethrough)
	is.Equal("38;5;132;48;5;23;9", s.String())

	s = S256().SetFg(132).SetBg(23)
	is.Equal("38;5;132;48;5;23", s.String())
	is.Equal("\x1b[38;5;132;48;5;23mMSG\x1b[0m", s.Sprint("MSG"))

	s = S256(132)

	// Color256.Print
	s.Print("MSG")
	str := buf.String()
	buf.Reset()
	is.Equal("\x1b[38;5;132mMSG\x1b[0m", str)

	// Color256.Printf
	s.Printf("A %s", "MSG")
	str = buf.String()
	buf.Reset()
	is.Equal("\x1b[38;5;132mA MSG\x1b[0m", str)

	// Color256.Println
	s.Println("MSG")
	str = buf.String()
	buf.Reset()
	is.Equal("\x1b[38;5;132mMSG\x1b[0m\n", str)
}

func TestPrint256color(t *testing.T) {
	fmt.Printf("\n%-50s24th Order Grayscale Color\n", " ")

	var fg uint8 = 255
	for i := range []int{23: 0} { // // 232-255：从黑到白的24阶灰度色
		if i < 12 {
			fg = 255
		} else {
			fg = 0
		}

		i += 232
		S256(fg, uint8(i)).Printf(" %-4d", i)
	}
	fmt.Println()
	fmt.Println()
}

func TestOpts_Add(t *testing.T) {
	is := assert.New(t)

	op := Opts{OpBold, OpBlink}
	is.False(op.IsEmpty())
	is.Equal("1;5", op.String())

	op.Add(Color(45))
	is.Equal("1;5", op.String())

	op.Add(OpUnderscore)
	is.Equal("1;5;4", op.String())
}

/*************************************************************
 * test helpers
 *************************************************************/

// A forced terminal level alone does not enable rendering under NO_COLOR.
func enableColorForTest(t *testing.T) {
	old := Enable
	Enable = true
	t.Cleanup(func() { Enable = old })
}

// force open color render for testing
func forceOpenColorRender() *bytes.Buffer {
	ForceOpenColor()

	// set output for test
	buf := new(bytes.Buffer)
	SetOutput(buf)
	return buf
}

func resetColorRender() {
	RevertColorLevel()
	// reset
	ResetOutput()
}

/*
var oldStdout, newReader *os.File

// Usage:
// rewriteStdout()
// fmt.Println("Hello, playground")
// msg := restoreStdout()
func rewriteStdout() {
	oldStdout = os.Stdout
	r, w, _ := os.Pipe()
	newReader = r
	os.Stdout = w
}

func restoreStdout() string {
	if newReader == nil {
		return ""
	}

	// Notice: must close writer before read data
	// close now writer
	_ = os.Stdout.Close()
	// restore
	os.Stdout = oldStdout
	oldStdout = nil

	// read data
	out, _ := ioutil.ReadAll(newReader)

	// close reader
	_ = newReader.Close()
	newReader = nil

	return string(out)
}
*/

// mockEnvValue will store old env value, set new val. will restore old value on end.
func mockEnvValue(key, val string, fn func(nv string)) {
	old := os.Getenv(key)
	err := os.Setenv(key, val)
	if err != nil {
		panic(err)
	}

	fn(os.Getenv(key))

	// if old is empty, unset key.
	if old == "" {
		err = os.Unsetenv(key)
	} else {
		err = os.Setenv(key, old)
	}
	if err != nil {
		panic(err)
	}
}

func mockOsEnvByText(envText string, fn func()) {
	ss := strings.Split(envText, "\n")
	mp := make(map[string]string, len(ss))
	for _, line := range ss {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		nodes := strings.SplitN(line, "=", 2)

		if len(nodes) < 2 {
			mp[nodes[0]] = ""
		} else {
			mp[nodes[0]] = nodes[1]
		}
	}

	mockOsEnv(mp, fn)
}

func mockOsEnv(mp map[string]string, fn func()) {
	envBak := os.Environ()

	os.Clearenv()
	for key, val := range mp {
		_ = os.Setenv(key, val)
	}

	fn()

	os.Clearenv()
	for _, str := range envBak {
		nodes := strings.SplitN(str, "=", 2)
		_ = os.Setenv(nodes[0], nodes[1])
	}
}
