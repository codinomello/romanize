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
	for _, s := range romanize.MustGet("ja-hepburn").Explain("ありがとう") {
		fmt.Printf("%s → %s  (%s)\n", s.Source, s.Output, s.Rule)
	}
	// Output:
	// あ → a  (あ → a)
	// り → ri  (り → ri)
	// が → ga  (が → ga)
	// とう → tō  (と → to + う → lengthen previous vowel)
}
