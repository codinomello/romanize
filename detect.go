package romanize

import (
	"unicode"
)

// Script is a writing system recognised by Detect.
type Script string

// Recognised scripts.
const (
	Latin    Script = "Latin"
	Cyrillic Script = "Cyrillic"
	Greek    Script = "Greek"
	Arabic   Script = "Arabic"
	// Japanese is reported when kana is present, even if kanji dominate:
	// kanji-only text is indistinguishable from Chinese, kana gives it away.
	Japanese Script = "Japanese"
	// Han is Han ideographs without any kana (treated as Chinese).
	Han     Script = "Han"
	Unknown Script = "Unknown"
)

// DefaultScheme is the scheme Auto uses for each script.
// It is a variable so applications can override it at start-up.
// The Han entry needs `import _ "github.com/codinomello/romanize/zh"`.
var DefaultScheme = map[Script]string{
	Cyrillic: "ru-iso9",
	Greek:    "el-elot743",
	Arabic:   "ar-buckwalter",
	Japanese: "ja-hepburn",
	Han:      "zh-pinyin",
}

// Detect returns the dominant script of s, or Unknown if it has no letters.
func Detect(s string) Script {
	counts := map[Script]int{}
	kana := 0
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Cyrillic, r):
			counts[Cyrillic]++
		case unicode.Is(unicode.Greek, r):
			counts[Greek]++
		case unicode.Is(unicode.Arabic, r):
			counts[Arabic]++
		case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			kana++
			counts[Han]++ // kana and kanji compete as one group
		case unicode.Is(unicode.Han, r):
			counts[Han]++
		case unicode.Is(unicode.Latin, r):
			counts[Latin]++
		}
	}
	best, bestN := Unknown, 0
	for _, sc := range []Script{Cyrillic, Greek, Arabic, Han, Latin} { // fixed order = deterministic ties
		if counts[sc] > bestN {
			best, bestN = sc, counts[sc]
		}
	}
	if best == Han && kana > 0 {
		return Japanese
	}
	return best
}

// Auto detects the script of s and transliterates it with DefaultScheme.
// Text that is already Latin, unrecognised, or whose scheme is not available
// (e.g. the zh package was not imported) is returned unchanged.
func Auto(s string) string {
	id, ok := DefaultScheme[Detect(s)]
	if !ok {
		return s
	}
	t, err := Get(id)
	if err != nil {
		return s
	}
	return t.Transliterate(s)
}
