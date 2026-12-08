// Package zh adds Mandarin Chinese (Hanyu Pinyin) schemes to romanize.
//
// Import it for its side effect:
//
//	import _ "github.com/codinomello/romanize/zh"
//
//	t, _ := romanize.Get("zh-pinyin")
//	t.Transliterate("中国") // zhōng guó
//
// It lives in its own package because the dictionary is ~500 KB; programs that
// do not import zh do not embed it.
package zh

import (
	"embed"

	"github.com/codinomello/romanize"
)

//go:embed schemes/*.json
var schemes embed.FS

func init() {
	if err := romanize.RegisterFS(schemes, "schemes"); err != nil {
		panic("romanize/zh: " + err.Error())
	}
}
