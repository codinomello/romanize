package zh_test

import (
	"testing"

	"github.com/codinomello/romanize"
	_ "github.com/codinomello/romanize/zh"
)

func TestPinyin(t *testing.T) {
	tests := []struct{ scheme, in, want string }{
		{"zh-pinyin", "中国", "zhōng guó"},
		{"zh-pinyin", "你好", "nǐ hǎo"},
		{"zh-pinyin", "北京欢迎你", "běi jīng huān yíng nǐ"},
		{"zh-pinyin", "漢語", "hàn yǔ"}, // traditional characters
		// polyphones resolved by the word dictionary
		{"zh-pinyin", "银行", "yín háng"},
		{"zh-pinyin", "重庆", "chóng qìng"},
		{"zh-pinyin", "长大", "zhǎng dà"},
		{"zh-pinyin", "我们", "wǒ men"}, // neutral tone comes from the character table
		// punctuation and mixed text
		{"zh-pinyin", "你好，世界！", "nǐ hǎo, shì jiè!"},
		{"zh-pinyin", "我爱Go语言", "wǒ ài Go yǔ yán"},
		{"zh-pinyin", "Go", "Go"},
		// derived schemes
		{"zh-pinyin-numeric", "中国", "zhong1 guo2"},
		{"zh-pinyin-numeric", "我们", "wo3 men5"},
		{"zh-pinyin-numeric", "绿", "lv4"},
		{"zh-pinyin-numeric", "你好，世界！", "ni3 hao3, shi4 jie4!"},
		{"zh-pinyin-ascii", "女", "nv"},
		{"zh-pinyin-ascii", "中国", "zhong guo"},
	}
	for _, tc := range tests {
		t.Run(tc.scheme+"/"+tc.in, func(t *testing.T) {
			tr, err := romanize.Get(tc.scheme)
			if err != nil {
				t.Fatal(err)
			}
			if got := tr.Transliterate(tc.in); got != tc.want {
				t.Errorf("Transliterate(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestAutoChinese(t *testing.T) {
	if got := romanize.Auto("你好"); got != "nǐ hǎo" {
		t.Errorf("Auto = %q", got)
	}
}

func TestExplainMatchesTransliterate(t *testing.T) {
	tr := romanize.MustGet("zh-pinyin")
	in := "我爱Go语言，银行！"
	var joined string
	for _, s := range tr.Explain(in) {
		joined += s.Output
	}
	if joined != tr.Transliterate(in) {
		t.Errorf("Explain/Transliterate disagree: %q vs %q", joined, tr.Transliterate(in))
	}
}

func TestSchemesLoad(t *testing.T) {
	found := 0
	for _, info := range romanize.Schemes() { // panics if any embedded scheme is invalid
		if info.Script == "Han" {
			found++
		}
	}
	if found != 3 {
		t.Errorf("expected 3 Han schemes, found %d", found)
	}
}

func BenchmarkPinyin(b *testing.B) {
	tr := romanize.MustGet("zh-pinyin")
	text := "北京欢迎你，我爱中国。银行在重庆。"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tr.Transliterate(text)
	}
}
