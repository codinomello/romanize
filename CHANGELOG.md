# Changelog

All notable changes are documented here. Format based on [Keep a Changelog](https://keepachangelog.com/), versions follow [SemVer](https://semver.org/).

## [Unreleased]

## [0.1.0]

### Added
- Rule engine: longest-match, positional (`initial`/`medial`/`final`) and lookahead (`next`) rules, case preservation.
- Schemes: `ru-iso9`, `ar-buckwalter`, `el-elot743` (draft), `ja-hepburn`, `ja-kunrei` (draft, kana only), `zh-pinyin`, `zh-pinyin-numeric`, `zh-pinyin-ascii` (draft).
- `zh` package: Pinyin dictionary (~21k characters, ~8.3k words), embedded only when imported.
- Engine: `table` (bulk dictionaries), `geminate` and `lengthen` rules, `separator`, derived schemes (`base` + `convert`), lazy loading, `RegisterFS`.
- API: `Get`, `MustGet`, `Schemes`, `Transliterate`, `Explain`, `Reverse`, `Detect`, `Auto`, `RegisterFS`.
- `romanize` CLI.
- Table tests, round-trip tests and fuzzing.
