# Romanize

[![CI](https://github.com/codinomello/romanize/actions/workflows/ci.yml/badge.svg)](https://github.com/codinomello/romanize/actions/workflows/ci.yml)

A Go library and CLI for transliterating text between writing systems. It includes schemes for Cyrillic, Greek, Arabic, Japanese, and Chinese.

Romanize transliterates text; it does not translate its meaning. Characters without a matching rule are preserved.

## Requirements

- Go 1.27.4 or later.

## Installation

To use the library:

```sh
go get github.com/codinomello/romanize
```

To install the CLI:

```sh
go install github.com/codinomello/romanize/cmd/romanize@latest
```

## Go library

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

`Get` returns an error if the scheme is unknown. Use `MustGet` if you want an unknown scheme to cause a panic:

```go
t := romanize.MustGet("ar-buckwalter")
back, err := t.Reverse()
if err != nil {
	panic(err)
}

fmt.Println(back.Transliterate("ktAb"))
// كتاب
```

To see how the transliteration was produced, use `Explain`:

```go
t := romanize.MustGet("el-elot743")
for _, step := range t.Explain("Αθήνα") {
	fmt.Printf("%s → %s (%s)\n", step.Source, step.Output, step.Rule)
}
```

`Auto` detects the writing system and selects an available scheme:

```go
fmt.Println(romanize.Auto("Москва"))
// Moskva
```

## Chinese

Chinese schemes are in a separate `zh` package. Programs that do not use the Chinese dictionary do not need to load it.

Import the package to register its schemes:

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

- `zh-pinyin`: Pinyin with tone marks.
- `zh-pinyin-numeric`: Pinyin with tone numbers.
- `zh-pinyin-ascii`: Pinyin without tone marks.

## CLI

The CLI detects the writing system automatically or accepts a specific scheme:

```sh
romanize "Αθήνα"
# Athina

romanize -s ru-iso9 "Москва"
# Moskva

romanize -s ar-buckwalter -r "ktAb"
# كتاب

romanize -explain -s el-elot743 "μπαμπάς"
romanize -list
```

It also accepts text from standard input:

```sh
echo "Москва" | romanize
```

Options:

- `-s`: select a scheme ID.
- `-r`: reverse a transliteration; requires a reversible scheme.
- `-explain`: show the rules that were applied.
- `-list`: list available schemes.

## Schemes

See [`docs/SCHEMES.md`](docs/SCHEMES.md) for the available schemes and their review status. A `draft` scheme still needs review; check the documentation before relying on it for work that requires a fully audited standard mapping.

## Development

```sh
go test ./...
go vet ./...
```

The Makefile also provides:

```sh
make test
make lint
make check
```

To add or review a scheme, see [`docs/ADDING_A_SCHEME.md`](docs/ADDING_A_SCHEME.md). Sources and data licenses are listed in [`docs/DATA_SOURCES.md`](docs/DATA_SOURCES.md).

## Contributing and security

Read [`CONTRIBUTING.md`](CONTRIBUTING.md) before submitting changes. To report a vulnerability, follow the instructions in [`SECURITY.md`](SECURITY.md).

## License

This project is licensed under the MIT License. See [`LICENSE`](LICENSE).