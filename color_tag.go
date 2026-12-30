package color

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// output colored text like use html tag. (not support windows cmd)
const (
	// Match whitespace only in attribute tags, not in named tags or unrelated markup.
	attrTagExpr = `\s*(?:fg|bg|op)\s*=[0-9a-zA-Z_=,;\s]+`

	// MatchExpr regex to match color tags
	//
	// Notice: golang 不支持反向引用. 即不支持使用 \1 引用第一个匹配 ([a-z=;]+)
	// MatchExpr = `<([a-z=;]+)>(.*?)<\/\1>`
	// 所以调整一下 统一使用 `</>` 来结束标签，例如 "<info>some text</>"
	//
	// allow custom attrs, eg: "<fg=white;bg=blue;op=bold>content</>"
	// (?s:...) s - 让 "." 匹配换行
	MatchExpr = `<([0-9a-zA-Z_=,;]+|` + attrTagExpr + `)>(?s:(.*?))<\/>`

	attrPairExpr = `(fg|bg|op)[\s]*=[\s]*([0-9a-zA-Z_]+(?:\s*,\s*[0-9a-zA-Z_]*)*)`

	// AttrExpr regex to match custom color attributes
	// eg: "<fg=white;bg=blue;op=bold>content</>"
	AttrExpr = attrPairExpr + `;?`

	// StripExpr regex used for removing color tags
	// StripExpr = `<[\/]?[a-zA-Z=;]+>`
	// 随着上面的做一些调整
	StripExpr = `<(?:/|/?[0-9a-zA-Z_=,;]+|` + attrTagExpr + `)>`
)

var (
	// Match whole attribute names and leave each separator for the next pair.
	attrRegex  = regexp.MustCompile(`(?:^|[;\s])` + attrPairExpr)
	matchRegex = regexp.MustCompile(MatchExpr)
	// regex to match the start tag of MatchExpr
	startTagRegex = regexp.MustCompile(`<([0-9a-zA-Z_=,;]+|` + attrTagExpr + `)>`)
	stripRegex    = regexp.MustCompile(StripExpr)
)

/*************************************************************
 * internal defined color tags
 *************************************************************/

// There are internal defined fg color tags
//
// Usage:
//
//	<tag>content text</>
//
// @notice 加 0 在前面是为了防止之前的影响到现在的设置
var colorTags = map[string]string{
	// basic tags
	"red":      "0;31",
	"red1":     "1;31", // with bold
	"redB":     "1;31",
	"red_b":    "1;31",
	"blue":     "0;34",
	"blue1":    "1;34", // with bold
	"blueB":    "1;34",
	"blue_b":   "1;34",
	"cyan":     "0;36",
	"cyan1":    "1;36", // with bold
	"cyanB":    "1;36",
	"cyan_b":   "1;36",
	"green":    "0;32",
	"green1":   "1;32", // with bold
	"greenB":   "1;32",
	"green_b":  "1;32",
	"black":    "0;30",
	"white":    "1;37",
	"default":  "0;39", // no color
	"normal":   "0;39", // no color
	"brown":    "0;33", // #A52A2A
	"yellow":   "0;33",
	"ylw0":     "0;33",
	"yellowB":  "1;33", // with bold
	"ylw1":     "1;33",
	"ylwB":     "1;33",
	"magenta":  "0;35",
	"mga":      "0;35", // short name
	"magentaB": "1;35", // with bold
	"magenta1": "1;35",
	"mgb":      "1;35",
	"mga1":     "1;35",
	"mgaB":     "1;35",

	// light/hi tags

	"gray":          "0;90",
	"darkGray":      "0;90",
	"dark_gray":     "0;90",
	"lightYellow":   "0;93",
	"light_yellow":  "0;93",
	"hiYellow":      "0;93",
	"hi_yellow":     "0;93",
	"hiYellowB":     "1;93", // with bold
	"hi_yellow_b":   "1;93",
	"lightMagenta":  "0;95",
	"light_magenta": "0;95",
	"hiMagenta":     "0;95",
	"hi_magenta":    "0;95",
	"lightMagenta1": "1;95", // with bold
	"hiMagentaB":    "1;95", // with bold
	"hi_magenta_b":  "1;95",
	"lightRed":      "0;91",
	"light_red":     "0;91",
	"hiRed":         "0;91",
	"hi_red":        "0;91",
	"lightRedB":     "1;91", // with bold
	"light_red_b":   "1;91",
	"hi_red_b":      "1;91",
	"lightGreen":    "0;92",
	"light_green":   "0;92",
	"hiGreen":       "0;92",
	"hi_green":      "0;92",
	"lightGreenB":   "1;92",
	"light_green_b": "1;92",
	"hi_green_b":    "1;92",
	"lightBlue":     "0;94",
	"light_blue":    "0;94",
	"hiBlue":        "0;94",
	"hi_blue":       "0;94",
	"lightBlueB":    "1;94",
	"light_blue_b":  "1;94",
	"hi_blue_b":     "1;94",
	"lightCyan":     "0;96",
	"light_cyan":    "0;96",
	"hiCyan":        "0;96",
	"hi_cyan":       "0;96",
	"lightCyanB":    "1;96",
	"light_cyan_b":  "1;96",
	"hi_cyan_b":     "1;96",
	"lightWhite":    "0;97;40",
	"light_white":   "0;97;40",

	// option
	"bold":       "1",
	"b":          "1",
	"italic":     "3",
	"i":          "3", // italic
	"underscore": "4",
	"us":         "4", // short name for 'underscore'
	"blink":      "5",
	"fb":         "6", // fast blink
	"reverse":    "7",
	"st":         "9", // strikethrough

	// alert tags, like bootstrap's alert
	"suc":     "1;32", // same "green" and "bold"
	"success": "1;32",
	"info":    "0;32", // same "green",
	"comment": "0;33", // same "brown"
	"note":    "36;1",
	"notice":  "36;4",
	"warn":    "0;1;33",
	"warning": "0;30;43",
	"primary": "0;34",
	"danger":  "1;31", // same "red" but add bold
	"err":     "97;41",
	"error":   "97;41", // fg light white; bg red
}

/*************************************************************
 * internal defined tag attributes
 *************************************************************/

// built-in attributes for fg,bg 16-colors and op codes.
var (
	attrFgs = map[string]string{
		// basic colors

		"black":   FgBlack.Code(),
		"red":     "31",
		"green":   "32",
		"brown":   "33", // #A52A2A
		"yellow":  "33",
		"ylw":     "33",
		"blue":    "34",
		"cyan":    "36",
		"magenta": "35",
		"mga":     "35",
		"white":   FgWhite.Code(),
		"default": "39", // no color
		"normal":  "39", // no color

		// light/hi colors

		"darkGray":      FgDarkGray.Code(),
		"dark_gray":     "90",
		"gray":          "90",
		"lightYellow":   "93",
		"light_yellow":  "93",
		"hiYellow":      "93",
		"hi_yellow":     "93",
		"lightMagenta":  "95",
		"light_magenta": "95",
		"hiMagenta":     "95",
		"hi_magenta":    "95",
		"hi_mga":        "95",
		"lightRed":      "91",
		"light_red":     "91",
		"hiRed":         "91",
		"hi_red":        "91",
		"lightGreen":    "92",
		"light_green":   "92",
		"hiGreen":       "92",
		"hi_green":      "92",
		"lightBlue":     "94",
		"light_blue":    "94",
		"hiBlue":        "94",
		"hi_blue":       "94",
		"lightCyan":     "96",
		"light_cyan":    "96",
		"hiCyan":        "96",
		"hi_cyan":       "96",
		"lightWhite":    "97",
		"light_white":   "97",
	}

	attrBgs = map[string]string{
		// basic colors

		"black":   BgBlack.Code(),
		"red":     "41",
		"green":   "42",
		"brown":   "43", // #A52A2A
		"yellow":  "43",
		"ylw":     "43",
		"blue":    "44",
		"cyan":    "46",
		"magenta": "45",
		"mga":     "45",
		"white":   BgWhite.Code(),
		"default": "49", // no color
		"normal":  "49", // no color

		// light/hi colors

		"darkGray":      BgDarkGray.Code(),
		"dark_gray":     "100",
		"gray":          "100",
		"lightYellow":   "103",
		"light_yellow":  "103",
		"hiYellow":      "103",
		"hi_yellow":     "103",
		"lightMagenta":  "105",
		"light_magenta": "105",
		"hiMagenta":     "105",
		"hi_magenta":    "105",
		"hi_mga":        "105",
		"lightRed":      "101",
		"light_red":     "101",
		"hiRed":         "101",
		"hi_red":        "101",
		"lightGreen":    "102",
		"light_green":   "102",
		"hiGreen":       "102",
		"hi_green":      "102",
		"lightBlue":     "104",
		"light_blue":    "104",
		"hiBlue":        "104",
		"hi_blue":       "104",
		"lightCyan":     "106",
		"light_cyan":    "106",
		"hiCyan":        "106",
		"hi_cyan":       "106",
		"lightWhite":    BgLightWhite.Code(),
		"light_white":   "107",
	}

	attrOpts = map[string]string{
		"reset":         OpReset.Code(),
		"bold":          OpBold.Code(),
		"b":             OpBold.Code(),
		"fuzzy":         OpFuzzy.Code(),
		"italic":        OpItalic.Code(),
		"i":             OpItalic.Code(),
		"underscore":    OpUnderscore.Code(),
		"us":            OpUnderscore.Code(),
		"u":             OpUnderscore.Code(),
		"blink":         OpBlink.Code(),
		"fastblink":     OpFastBlink.Code(),
		"fb":            OpFastBlink.Code(),
		"reverse":       OpReverse.Code(),
		"concealed":     OpConcealed.Code(),
		"strikethrough": OpStrikethrough.Code(),
		"st":            OpStrikethrough.Code(),
	}
)

/*************************************************************
 * parse color tags
 *************************************************************/

var (
	tagParser = TagParser{}
	// regex for match color 256 code
	rxNumStr  = regexp.MustCompile("^[0-9]{1,3}$")
	rxHexCode = regexp.MustCompile("^#?([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$")
)

// TagParser struct
type TagParser struct {
	disable bool
}

// NewTagParser create
func NewTagParser() *TagParser {
	return &TagParser{}
}

// func (tp *TagParser) Disable() *TagParser {
// 	tp.disable = true
// 	return tp
// }

// ParseByEnv parse given string. will check package setting.
func (tp *TagParser) ParseByEnv(str string) string {
	if RenderTag {
		str = tp.Parse(str)
	}

	// Preformatted arguments can contain color codes outside any tag.
	if !Enable || !SupportColor() {
		return ClearCode(str)
	}
	return str
}

// Parse given string, replace color tag and return rendered string
//
// Use built in tags:
//
//	<TAG_NAME>CONTENT</>
//	// e.g: `<info>message</>`
//
// Custom tag attributes:
//
//	`<fg=VALUE;bg=VALUE;op=VALUES>CONTENT</>`
//	// e.g: `<fg=167;bg=232>wel</>`
func (tp *TagParser) Parse(str string) string {
	// not contains color tag
	if !strings.Contains(str, "</>") {
		return str
	}

	// find color tags by regex. str eg: "<fg=white;bg=blue;op=bold>content</>"
	matched := matchRegex.FindAllStringSubmatchIndex(str, -1)

	var sb strings.Builder
	last := 0
	// item: 0,1 full text 2,3 tag name 4,5 tag content
	for _, item := range matched {
		start, code, body := repairMatchedTag(str, item[0], item[1], str[item[2]:item[3]], str[item[4]:item[5]])
		if code == "" {
			continue
		}

		text := RenderString(code, body)
		if last == 0 {
			sb.Grow(start + len(text) + len(str) - item[1])
		}
		sb.WriteString(str[last:start])
		sb.WriteString(text)
		last = item[1]
	}

	if last == 0 {
		return str
	}
	sb.WriteString(str[last:])
	return sb.String()
}

// tagCode returns the color code of a tag name or of custom tag attributes.
func tagCode(tag string) string {
	// use defined color tag name: "<info>content</>" -> tag: "info"
	if !strings.ContainsRune(tag, '=') {
		return GetTagCode(tag)
	}

	// custom color in tag
	// - basic: "fg=white;bg=blue;op=bold"
	return ParseCodeFromAttr(tag)
}

// rgbTagCode converts a named rgb value "r,g,b" to the code "38;2;r;g;b".
func rgbTagCode(rgb string) string {
	var sb strings.Builder
	sb.Grow(len(FgRGBPfx) + len(rgb))
	sb.WriteString(FgRGBPfx)
	for i := 0; i < len(rgb); i++ {
		if rgb[i] == ',' {
			sb.WriteByte(';')
		} else {
			sb.WriteByte(rgb[i])
		}
	}
	return sb.String()
}

// repairMatchedTag returns the start, code and content of the color tag in the
// match at start. If the tag is not valid, it uses the next tag in the content.
func repairMatchedTag(str string, start, end int, tag, body string) (int, string, string) {
	for {
		if code := tagCode(tag); code != "" {
			return start, code, body
		}

		// the match ends with the only "</>" in it, so the next start tag begins the new match.
		inner := start + len(tag) + 2 // skip "<tag>"
		m := startTagRegex.FindStringSubmatchIndex(str[inner:end])
		if m == nil {
			return start, "", body
		}
		start, tag, body = inner+m[0], str[inner+m[2]:inner+m[3]], str[inner+m[1]:end-3]
	}
}

// ReplaceTag parse string, replace color tag and return rendered string
func ReplaceTag(str string) string {
	return tagParser.ParseByEnv(str)
}

// ParseCodeFromAttr parse color attributes.
//
// attr format:
//
//	// VALUE please see var: FgColors, BgColors, AllOptions
//	"fg=VALUE;bg=VALUE;op=VALUE"
//
// 16 color:
//
//	"fg=yellow"
//	"bg=red"
//	"op=bold,underscore" // option is allow multi value
//	"fg=white;bg=blue;op=bold"
//	"fg=white;op=bold,underscore"
//
// 256 color:
//
//	"fg=167"
//	"fg=167;bg=23"
//	"fg=167;bg=23;op=bold"
//
// True color:
//
//	// hex
//	"fg=fc1cac"
//	"fg=fc1cac;bg=c2c3c4"
//	"fg=f0c" // same as "fg=ff00cc". digits only, like "fg=123", is a 256 color
//	// r,g,b
//	"fg=23,45,214"
//	"fg=23,45,214;bg=109,99,88"
func ParseCodeFromAttr(attr string) (code string) {
	if !strings.ContainsRune(attr, '=') {
		return
	}

	var codes []string
	matched := attrRegex.FindAllStringSubmatchIndex(attr, -1)

	for _, item := range matched {
		if end := item[1]; end < len(attr) && !strings.ContainsRune("; \t\r\n\f", rune(attr[end])) {
			continue
		}
		pos, val := attr[item[2]:item[3]], attr[item[4]:item[5]]
		switch pos {
		case "fg":
			if code, ok := attrFgs[val]; ok { // attr fg
				codes = append(codes, code)
			} else if code := rgbHex256toCode(val, false); code != "" {
				codes = append(codes, code)
			}
		case "bg":
			if code, ok := attrBgs[val]; ok { // attr bg
				codes = append(codes, code)
			} else if code := rgbHex256toCode(val, true); code != "" {
				codes = append(codes, code)
			}
		case "op": // options allow multi value
			if strings.Contains(val, ",") {
				ns := strings.Split(val, ",")
				for _, n := range ns {
					if code, ok := attrOpts[strings.TrimSpace(n)]; ok { // attr ops
						codes = append(codes, code)
					}
				}
			} else if code, ok := attrOpts[val]; ok {
				codes = append(codes, code)
			}
		}
	}

	return strings.Join(codes, ";")
}

func rgbHex256toCode(val string, isBg bool) (code string) {
	// hex: "fc1cac", "f0c". three digits, like "123", are a 256 color code.
	if rxHexCode.MatchString(val) && !rxNumStr.MatchString(val) {
		code = HEX(val, isBg).String()
	} else if strings.ContainsRune(val, ',') { // rgb: "231,178,161"
		// must be exactly three channels in 0-255, else the SGR sequence is invalid
		ss := strings.Split(val, ",")
		if len(ss) != 3 {
			return ""
		}
		for i, s := range ss {
			ss[i] = strings.TrimSpace(s)
			if n, err := strconv.Atoi(ss[i]); err != nil || !isValidUint8(n) {
				return ""
			}
		}

		code = strings.Join(ss, ";")
		if isBg {
			code = BgRGBPfx + code
		} else {
			code = FgRGBPfx + code
		}
	} else if n, err := strconv.Atoi(val); err == nil && len(val) < 4 && rxNumStr.MatchString(val) && isValidUint8(n) { // 256 code
		if isBg {
			code = Bg256Pfx + val
		} else {
			code = Fg256Pfx + val
		}
	}
	return
}

// ClearTag clear all tag for a string
func ClearTag(s string) string {
	if !strings.Contains(s, "</>") {
		return s
	}
	return stripRegex.ReplaceAllString(s, "")
}

/*************************************************************
 * helper methods
 *************************************************************/

// GetTagCode get color code by tag name
func GetTagCode(name string) string {
	if code := colorTags[name]; code != "" {
		return code
	}
	if rgb, ok := namedRgbMap[name]; ok {
		return rgbTagCode(rgb)
	}
	return ""
}

// ApplyTag for messages
func ApplyTag(tag string, a ...any) string {
	return RenderCode(GetTagCode(tag), a...)
}

// WrapTag wrap a tag for a string "<tag>content</>"
func WrapTag(s string, tag string) string {
	if s == "" || tag == "" {
		return s
	}
	return fmt.Sprintf("<%s>%s</>", tag, s)
}

// GetColorTags get all internal color tags
func GetColorTags() map[string]string {
	return colorTags
}

// IsDefinedTag is defined tag name
func IsDefinedTag(name string) bool {
	if _, ok := colorTags[name]; ok {
		return true
	}
	_, ok := namedRgbMap[name]
	return ok
}

/*************************************************************
 * Tag extra
 *************************************************************/

// Tag value is a defined style name
// Usage:
//
//	Tag("info").Println("message")
type Tag string

func (tg Tag) code() string {
	name := string(tg)
	if style := GetStyle(name); !style.IsEmpty() {
		return style.Code()
	}
	return GetTagCode(name)
}

// Print messages
func (tg Tag) Print(a ...any) {
	str := fmt.Sprint(a...)
	doPrintV2(tg.code(), str)
}

// Printf format and print messages
func (tg Tag) Printf(format string, a ...any) {
	str := fmt.Sprintf(format, a...)
	doPrintV2(tg.code(), str)
}

// Println messages line
func (tg Tag) Println(a ...any) {
	doPrintlnV2(tg.code(), a)
}

// Sprint render messages
func (tg Tag) Sprint(a ...any) string {
	return RenderCode(tg.code(), a...)
}

// Sprintf format and render messages
func (tg Tag) Sprintf(format string, a ...any) string {
	str := fmt.Sprintf(format, a...)
	return RenderString(tg.code(), str)
}
