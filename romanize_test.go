package romanize_test

import (
	"testing"

	"github.com/codinomello/romanize"
)

func TestTransliterate(t *testing.T) {
	tests := []struct{ scheme, in, want string }{
		// Russian – ISO 9:1995
		{"ru-iso9", "Москва", "Moskva"},
		{"ru-iso9", "Привет, мир!", "Privet, mir!"},
		{"ru-iso9", "Щи", "Ŝi"},
		{"ru-iso9", "СССР", "SSSR"},
		{"ru-iso9", "Ёлка", "Ëlka"},
		// Greek – ELOT 743 (draft)
		{"el-elot743", "Αθήνα", "Athina"},
		{"el-elot743", "Ελλάδα", "Ellada"},
		{"el-elot743", "ΕΛΛΑΔΑ", "ELLADA"},
		{"el-elot743", "μπαμπάς", "bampas"},
		{"el-elot743", "αυτό", "afto"},
		{"el-elot743", "αύριο", "avrio"},
		{"el-elot743", "ευχαριστώ", "efcharisto"},
		{"el-elot743", "Ουρανός", "Ouranos"},
		// Arabic – Buckwalter
		{"ar-buckwalter", "كتاب", "ktAb"},
		{"ar-buckwalter", "مرحبا", "mrHbA"},
		{"ar-buckwalter", "العربية", "AlErbyp"},
		// Japanese – Modified Hepburn (kana)
		{"ja-hepburn", "さくら", "sakura"},
		{"ja-hepburn", "こんにちは", "konnichiha"},
		{"ja-hepburn", "とうきょう", "tōkyō"},
		{"ja-hepburn", "おおさか", "ōsaka"},
		{"ja-hepburn", "じゅうにじ", "jūniji"},
		{"ja-hepburn", "おねえさん", "onēsan"},
		{"ja-hepburn", "いいえ", "iie"},
		{"ja-hepburn", "がっこう", "gakkō"},
		{"ja-hepburn", "ほっかいどう", "hokkaidō"},
		{"ja-hepburn", "まっちゃ", "matcha"},
		{"ja-hepburn", "きって", "kitte"},
		{"ja-hepburn", "しんぶん", "shinbun"},
		{"ja-hepburn", "しんいち", "shin'ichi"},
		{"ja-hepburn", "ほんや", "hon'ya"},
		{"ja-hepburn", "あっ", "a'"},
		{"ja-hepburn", "ラーメン", "rāmen"},
		{"ja-hepburn", "コーヒー", "kōhī"},
		{"ja-hepburn", "ファイル", "fairu"},
		{"ja-hepburn", "ティー", "tī"},
		{"ja-hepburn", "ヴァイオリン", "vaiorin"},
		{"ja-hepburn", "きょうと、おおさか。", "kyōto, ōsaka."},
		{"ja-hepburn", "日本語です", "日本語desu"}, // kanji pass through untouched
		// Japanese – Kunrei-shiki (kana)
		{"ja-kunrei", "しんぶん", "sinbun"},
		{"ja-kunrei", "ちかてつ", "tikatetu"},
		{"ja-kunrei", "ふじさん", "huzisan"},
		{"ja-kunrei", "とうきょう", "tôkyô"},
		{"ja-kunrei", "じどうしゃ", "zidôsya"},
		{"ja-kunrei", "まっちゃ", "mattya"},
		// Mixed script: unknown runes pass through untouched
		{"ru-iso9", "Go — язык", "Go — âzyk"},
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

func TestReverse(t *testing.T) {
	tests := []struct{ scheme, in, want string }{
		{"ru-iso9", "Moskva", "Москва"},
		{"ar-buckwalter", "ktAb", "كتاب"},
	}
	for _, tc := range tests {
		tr := romanize.MustGet(tc.scheme)
		rev, err := tr.Reverse()
		if err != nil {
			t.Fatal(err)
		}
		if got := rev.Transliterate(tc.in); got != tc.want {
			t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if _, err := romanize.MustGet("el-elot743").Reverse(); err == nil {
		t.Error("expected an error reversing a non-reversible scheme")
	}
}

// Every scheme that claims to be reversible must round-trip its probe strings
// (add one to `probes` when you add a reversible scheme). This protects
// contributors from silent table mistakes.
func TestReversibleSchemesRoundTrip(t *testing.T) {
	for _, info := range romanize.Schemes() {
		if !info.Reversible {
			continue
		}
		fwd := romanize.MustGet(info.ID)
		rev, err := fwd.Reverse()
		if err != nil {
			t.Fatal(err)
		}
		// Each probe must survive forward + reverse unchanged.
		for _, probe := range probes[info.ID] {
			if got := rev.Transliterate(fwd.Transliterate(probe)); got != probe {
				t.Errorf("%s: round-trip of %q gave %q", info.ID, probe, got)
			}
		}
	}
}

var probes = map[string][]string{
	"ru-iso9":       {"абвгдеёжзийклмнопрстуфхцчшщъыьэюя", "Москва", "Щука"},
	"ar-buckwalter": {"ءآأؤإئابةتثجحخدذرزسشصضطظعغـفقكلمنهوىي", "كِتَابٌ", "مُحَمَّد"},
}

func TestExplain(t *testing.T) {
	steps := romanize.MustGet("el-elot743").Explain("μπα")
	if len(steps) != 2 || steps[0].Source != "μπ" || steps[0].Output != "b" {
		t.Fatalf("unexpected steps: %+v", steps)
	}
	if steps[0].Rule == "" {
		t.Error("expected a rule description")
	}
}

func TestDetectAndAuto(t *testing.T) {
	tests := []struct {
		in   string
		want romanize.Script
	}{
		{"Привет", romanize.Cyrillic},
		{"Αθήνα", romanize.Greek},
		{"كتاب", romanize.Arabic},
		{"hello", romanize.Latin},
		{"こんにちは", romanize.Japanese},
		{"日本語です", romanize.Japanese},
		{"中国", romanize.Han},
		{"123 !?", romanize.Unknown},
	}
	for _, tc := range tests {
		if got := romanize.Detect(tc.in); got != tc.want {
			t.Errorf("Detect(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
	if got := romanize.Auto("Москва"); got != "Moskva" {
		t.Errorf("Auto = %q", got)
	}
	if got := romanize.Auto("hello"); got != "hello" {
		t.Errorf("Auto(latin) = %q", got)
	}
}

func TestUnknownScheme(t *testing.T) {
	if _, err := romanize.Get("nope"); err == nil {
		t.Error("expected an error")
	}
}

func FuzzTransliterate(f *testing.F) {
	for _, s := range []string{"", "Москва", "Αθήνα", "كتاب", "a\xffb", "ΜΠΜΠ"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, info := range romanize.Schemes() {
			tr := romanize.MustGet(info.ID)
			_ = tr.Transliterate(s) // must never panic
		}
	})
}
