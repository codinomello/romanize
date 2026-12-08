package romanize

import (
	"strings"
	"unicode"
)

// converters post-process the output of a base scheme. They are referenced by
// name from a scheme's "convert" field.
var converters = map[string]func(string) string{
	"pinyin-numeric": func(s string) string { return pinyinConvert(s, true) },
	"pinyin-ascii":   func(s string) string { return pinyinConvert(s, false) },
}

type toneRune struct {
	base rune
	tone int
}

var pinyinTones = func() map[rune]toneRune {
	m := map[rune]toneRune{}
	rows := []struct {
		base  rune
		marks string
	}{
		{'a', "āáǎà"}, {'e', "ēéěè"}, {'i', "īíǐì"}, {'o', "ōóǒò"},
		{'u', "ūúǔù"}, {'v', "ǖǘǚǜ"}, // ü is written v in ASCII Pinyin
	}
	for _, row := range rows {
		for i, r := range []rune(row.marks) {
			m[r] = toneRune{row.base, i + 1}
		}
	}
	m['ế'] = toneRune{'e', 2}
	m['ề'] = toneRune{'e', 4}
	m['ḿ'] = toneRune{'m', 2}
	m['ń'] = toneRune{'n', 2}
	m['ň'] = toneRune{'n', 3}
	m['ǹ'] = toneRune{'n', 4}
	return m
}()

// Combining tone marks that appear after a base letter (e.g. "ê̄", "m̀").
var combiningTones = map[rune]int{'\u0304': 1, '\u0301': 2, '\u030c': 3, '\u0300': 4}

// pinyinConvert turns tone-marked Pinyin ("zhōng guó") into tone numbers
// ("zhong1 guo2", neutral tone 5) or plain ASCII ("zhong guo"). ü becomes v.
func pinyinConvert(s string, numeric bool) string {
	var b strings.Builder
	for i, syl := range strings.Split(s, " ") {
		if i > 0 {
			b.WriteByte(' ')
		}
		tone := 0
		var sb strings.Builder
		for _, r := range syl {
			switch {
			case combiningTones[r] != 0:
				tone = combiningTones[r]
			case r == 'ü':
				sb.WriteRune('v')
			case r == 'ê':
				sb.WriteRune('e')
			default:
				if tr, ok := pinyinTones[r]; ok {
					sb.WriteRune(tr.base)
					tone = tr.tone
				} else {
					sb.WriteRune(r)
				}
			}
		}
		b.WriteString(sb.String())
		if numeric && strings.IndexFunc(sb.String(), unicode.IsLetter) >= 0 {
			if tone == 0 {
				tone = 5
			}
			b.WriteByte(byte('0' + tone))
		}
	}
	return b.String()
}
