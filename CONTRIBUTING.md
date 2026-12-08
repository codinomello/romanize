# Contributing to Romanize

Thank you for helping! Romanize only works if people who actually read these scripts check our tables.

By participating you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to contribute (no Go required for most)

- 🗣️ **Native-speaker review**: tell us a transliteration is wrong, with the standard's reference.
- 📜 **New scheme**: add a JSON file — see [docs/ADDING_A_SCHEME.md](docs/ADDING_A_SCHEME.md).
- 🧪 **Test words**: real words, names and places make the best tests.
- 🐛 **Bugs and edge cases**: open an issue with the input, the output you got, and the output you expected.
- 📖 **Docs and translations**: README translations are very welcome.
- 💻 **Engine work**: contextual rules, performance, WASM, CLI.

## Development setup

```sh
git clone https://github.com/codinomello/romanize
cd romanize
go test ./...            # everything must pass
make check               # fmt + vet + lint + race tests
```

Requires Go 1.22+. The library has **zero runtime dependencies**; please do not add any without discussing it first.

## Generated scheme files

`ja-*` and `zh-*` JSON files are generated. Edit the generator (`tools/gen_ja.py`, `tools/gen_zh.py`), run it, and commit both. Never hand-edit the generated JSON.

## Pull request guidelines

1. One scheme or one fix per PR.
2. Add or update tests. A scheme without tests will not be merged.
3. Cite the **primary source** (the standard or official table) for any table change.
4. Keep the public API small. New exported symbols need a short justification in the PR.
5. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `test:`).

## Scheme status policy

- `draft`: works for common text, not fully audited. New schemes start here.
- `stable`: audited against the standard by at least one reviewer who can read the script, with sources linked in `docs/SCHEMES.md`.

A `stable` scheme never changes output in a minor release. Fixing a wrong table is a bug fix and is documented in the changelog.

## Getting help

Open a [discussion](https://github.com/codinomello/romanize/discussions) or an issue. Beginners are welcome; issues labelled `good first issue` are a good start.
