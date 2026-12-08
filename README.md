# Romanize

[![CI](https://github.com/codinomello/romanize/actions/workflows/ci.yml/badge.svg)](https://github.com/codinomello/romanize/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/codinomello/romanize.svg)](https://pkg.go.dev/github.com/codinomello/romanize)
[![Go Version](https://img.shields.io/github/go-mod/go-version/codinomello/romanize)](https://go.dev/dl/)
[![License](https://img.shields.io/github/license/codinomello/romanize)](LICENSE)

A Go library and command-line tool for transliterating text between writing systems. Romanize includes schemes for Cyrillic, Greek, Arabic, Japanese, and Chinese.

It transliterates text; it does not translate meaning. Characters without a matching rule pass through unchanged.

## Requirements

Go 1.27 or later.

## Install

Install the library:

```sh
go get github.com/codinomello/romanize
```

Install the CLI:

```sh
go install github.com/codinomello/romanize/cmd/romanize@latest
```

## Use the library

```go
package main

import (
	"fmt"

	"github.com/codinomello/romanize"
)

func main() {
	t, err := romanize.Get("ru-iso9")
	if err != nil {
		panic(err)
	}

	fmt.Println(t.Transliterate("Москва"))
	// Moskva
}
```

`Get` returns an error for an unknown scheme. `MustGet` is convenient when the scheme is known:

```go
t := romanize.MustGet("ar-buckwalter")
back, err := t.Reverse()
if err != nil {
	panic(err)
}

fmt.Println(back.Transliterate("ktAb"))
// كتاب
```

`Auto` detects the writing system and uses an available scheme:

```go
fmt.Println(romanize.Auto("Αθήνα"))
// Athina
```

## Inspect a transliteration

`Explain` shows which rule produced each output. For example, Japanese Hepburn transliteration combines `と` and `う` into the long vowel `ō`:

```go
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
```

## Chinese

Chinese schemes are provided by the optional `zh` package. Import it to register the Pinyin schemes:

```go
import (
	"fmt"

	"github.com/codinomello/romanize"
	_ "github.com/codinomello/romanize/zh"
)

func main() {
	t := romanize.MustGet("zh-pinyin")
	fmt.Println(t.Transliterate("中国"))
	// zhōng guó
}
```

Available Chinese schemes:

- `zh-pinyin`: tone marks.
- `zh-pinyin-numeric`: tone numbers.
- `zh-pinyin-ascii`: plain ASCII.

## CLI

The CLI detects the writing system automatically or accepts a scheme ID:

```sh
romanize "Αθήνα"
# Athina

romanize -s ru-iso9 "Москва"
# Moskva

romanize -s ar-buckwalter -r "ktAb"
# كتاب

romanize -explain -s ja-hepburn "ありがとう"
romanize -list
```

It also accepts text from standard input:

```sh
echo "Москва" | romanize
```

Options:

- `-s`: select a scheme.
- `-r`: reverse a transliteration when the scheme is reversible.
- `-explain`: show the rules applied.
- `-list`: list available schemes.

## Schemes

| Scheme | Writing system | Standard | Status |
|---|---|---|---|
| `ru-iso9` | Cyrillic | ISO 9:1995 | Stable |
| `ar-buckwalter` | Arabic | Buckwalter | Stable |
| `el-elot743` | Greek | ELOT 743 | Draft |
| `ja-hepburn` | Japanese kana | Modified Hepburn | Draft |
| `ja-kunrei` | Japanese kana | Kunrei-shiki | Draft |
| `zh-pinyin` | Chinese | Hanyu Pinyin | Draft |
| `zh-pinyin-numeric` | Chinese | Pinyin with tone numbers | Draft |
| `zh-pinyin-ascii` | Chinese | Pinyin without tone marks | Draft |

See [`docs/SCHEMES.md`](docs/SCHEMES.md) for notes and review status.

## Development

```sh
go test ./...
go vet ./...
golangci-lint run
```

To add a scheme, see [`docs/ADDING_A_SCHEME.md`](docs/ADDING_A_SCHEME.md). Data sources and licenses are listed in [`docs/DATA_SOURCES.md`](docs/DATA_SOURCES.md).

## Contributing and security

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for contribution guidelines. For vulnerability reports, follow [`SECURITY.md`](SECURITY.md).

## License

MIT. See [`LICENSE`](LICENSE).