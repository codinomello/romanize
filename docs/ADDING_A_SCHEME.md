# Adding a scheme

A scheme is one JSON file in [`schemes/`](../schemes). You do **not** need to write Go.

## 1. Create the file

`schemes/<language>-<standard>.json`, e.g. `schemes/ru-bgnpcgn.json`.

```json
{
  "id": "el-elot743",
  "name": "Greek – ELOT 743",
  "script": "Greek",
  "standard": "ELOT 743",
  "status": "draft",
  "reversible": false,
  "fold": { "ά": "α", "ς": "σ" },
  "rules": [
    { "from": "μπ", "to": "b", "pos": "initial" },
    { "from": "μπ", "to": "mp" },
    { "from": "αυ", "to": "af", "next": "θκξπστφχψ" },
    { "from": "αυ", "to": "av" },
    { "from": "α",  "to": "a" }
  ]
}
```

| Field | Meaning |
|---|---|
| `id` | Unique, `<lang>-<standard>` in lowercase. This is the public API name. |
| `script` | `Cyrillic`, `Greek`, `Arabic`… |
| `standard` | The **official** name of the standard, with year when relevant. |
| `status` | `draft` until audited against the standard, then `stable`. |
| `reversible` | `true` only if Latin → original is lossless. Requires a round-trip probe (step 3). |
| `caseSensitive` | `true` when upper/lower case carries meaning (e.g. Buckwalter). Disables case handling. |
| `fold` | Single-rune mappings applied **only for matching** (accents, final sigma). Output case still follows the source. |
| `rules` | See below. |

## 2. Understand the rules

- **Longest match wins.** `μπ` is tried before `μ`.
- **Ties keep file order.** Put the more specific rule first (`pos`/`next` rules before the generic one).
- **`pos`**: `initial`, `medial` or `final` — position inside a word (a word is a run of letters and combining marks).
- **`next`**: the rule fires only if the following character is in this set (for `αυ → af` before voiceless consonants).
- **Case** is automatic for non-case-sensitive schemes: `Ж` → `Zh`, `СССР` → `SSSR`. Write rules in lowercase.
- Characters with no rule pass through unchanged.

### Advanced fields

| Field | Use |
|---|---|
| `table` | Bulk `"source": "output"` dictionary (words and characters; longest match wins). Used by Chinese. |
| `separator` | Inserted between adjacent word characters (a space between Pinyin syllables). |
| rule `geminate` | Doubles the first consonant of the next output (Japanese small tsu). Pair with scheme `geminateAs` for exceptions (`ch` → `t`). |
| rule `lengthen` + `after` | Replaces the previous vowel by its long form from scheme `long` (`o` → `ō`). |
| `base` + `convert` | Derive a scheme from another one by post-processing outputs (`pinyin-numeric`, `pinyin-ascii`). |

Schemes with big tables should live in their own sub-package (see `zh/`) and register themselves with `romanize.RegisterFS`, so programs that do not import them do not embed the data.

## 3. Test it

Add rows to `TestTransliterate` in [`romanize_test.go`](../romanize_test.go) — **at least 8 words**, including:

- a word from the standard's own examples (cite the page/section in the PR),
- an all-caps word,
- a word that exercises every contextual rule you wrote.

If the scheme is reversible, add probe strings to `probes` so the round-trip test covers it.

```sh
go test ./...
```

## 4. Document it

Add one row to [`docs/SCHEMES.md`](SCHEMES.md) and link the **primary source** (the standard itself, or the official transliteration table). Secondary sources such as Wikipedia are fine as a pointer but not as the authority.

## Checklist for the pull request

- [ ] `id`, `standard` and `status` are filled in
- [ ] At least 8 test words, with the source of each
- [ ] Round-trip probes added (if reversible)
- [ ] `docs/SCHEMES.md` updated
- [ ] `go test ./...` passes
