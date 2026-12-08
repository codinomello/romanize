package romanize_test

import (
	"fmt"

	"github.com/codinomello/romanize"
)

func Example() {
	t, _ := romanize.Get("ru-iso9")
	fmt.Println(t.Transliterate("Москва"))
	// Output: Moskva
}

func ExampleAuto() {
	fmt.Println(romanize.Auto("Αθήνα"))
	// Output: Athina
}

func ExampleTransliterator_Reverse() {
	t := romanize.MustGet("ar-buckwalter")
	back, _ := t.Reverse()
	fmt.Println(back.Transliterate("ktAb"))
	// Output: كتاب
}

func ExampleTransliterator_Explain() {
	for _, s := range romanize.MustGet("el-elot743").Explain("μπαμπά") {
		fmt.Printf("%s → %s  (%s)\n", s.Source, s.Output, s.Rule)
	}
	// Output:
	// μπ → b  (μπ → b [initial])
	// α → a  (α → a)
	// μπ → mp  (μπ → mp)
	// ά → a  (α → a)
}
