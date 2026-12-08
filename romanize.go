// Package romanize transliterates text between writing systems using
// explicit, named standards (ISO 9, Buckwalter, ELOT 743, Hepburn, Pinyin...).
//
// Every scheme is plain data (JSON) executed by one small rule engine.
// Zero dependencies, deterministic, safe for concurrent use.
//
//	t, _ := romanize.Get("ru-iso9")
//	fmt.Println(t.Transliterate("Москва")) // Moskva
//
// Chinese (Pinyin) ships in a separate package so that programs that do not
// need its ~500 KB dictionary do not pay for it:
//
//	import _ "github.com/codinomello/romanize/zh"
package romanize

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"unicode"
)

//go:embed schemes/*.json
var schemeFS embed.FS

// Rule maps a source sequence to its Latin output, optionally constrained by
// its position in a word or by the characters around it.
type Rule struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Pos restricts the rule: "initial", "medial" or "final". Empty means anywhere.
	Pos string `json:"pos,omitempty"`
	// Next lists the characters allowed immediately after the match.
	Next string `json:"next,omitempty"`
	// Geminate marks a rule (e.g. Japanese small tsu) that doubles the first
	// consonant of whatever comes next. To is used when there is nothing to double.
	Geminate bool `json:"geminate,omitempty"`
	// Lengthen marks a rule (e.g. Japanese chōonpu) that replaces the last
	// vowel of the previous output by its long form from Scheme.Long.
	// After lists the vowels that may precede it. To is the fallback.
	Lengthen bool   `json:"lengthen,omitempty"`
	After    string `json:"after,omitempty"`
}

// Scheme is the data description of one transliteration standard.
type Scheme struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Script        string `json:"script"`
	Standard      string `json:"standard"`
	Status        string `json:"status"` // "stable" or "draft"
	Reversible    bool   `json:"reversible"`
	CaseSensitive bool   `json:"caseSensitive,omitempty"`
	// Fold maps single runes for matching only (accents, final sigma...).
	Fold map[string]string `json:"fold,omitempty"`
	// GeminateAs overrides the doubled letter for outputs starting with a
	// given prefix (Hepburn: "ch" doubles as "t", giving "tchi").
	GeminateAs map[string]string `json:"geminateAs,omitempty"`
	// Long maps a vowel to its long form (o → ō).
	Long map[string]string `json:"long,omitempty"`
	// Separator is inserted between adjacent outputs of word characters
	// (e.g. a space between Pinyin syllables).
	Separator string `json:"separator,omitempty"`
	// Table is a bulk dictionary: exact source string → output. Longest match
	// wins, so it can hold both characters and multi-character words.
	Table map[string]string `json:"table,omitempty"`
	// Base and Convert derive a scheme from another one by post-processing
	// every output (e.g. Pinyin tone marks → tone numbers).
	Base    string `json:"base,omitempty"`
	Convert string `json:"convert,omitempty"`
	Rules   []Rule `json:"rules,omitempty"`
}

// Info is the public, read-only summary of a scheme.
type Info struct {
	ID, Name, Script, Standard, Status string
	Reversible                         bool
}

// Step records which rule produced which output. See Transliterator.Explain.
type Step struct {
	Source string // text consumed from the input
	Output string // text produced
	Rule   string // human-readable rule, empty if the text passed through unchanged
	Offset int    // byte offset of Source in the input
}

type source struct {
	fsys fs.FS
	path string
}

var (
	mu         sync.Mutex
	sources    = map[string]source{}
	parsed     = map[string]*Scheme{}
	compiled   = map[string]*Transliterator{}
	converters = map[string]func(string) string{}
)

// RegisterConverter makes a named post-processing function available to schemes
// that derive from a base scheme.
func RegisterConverter(name string, conv func(string) string) {
	mu.Lock()
	defer mu.Unlock()
	converters[name] = conv
}

func init() {
	if err := RegisterFS(schemeFS, "schemes"); err != nil {
		panic("romanize: " + err.Error())
	}
}

// RegisterFS makes every "<id>.json" file in dir available through Get.
// Files are parsed lazily, on first use. The file name must equal the scheme ID.
// This is how the zh package (and your own packages) add schemes.
func RegisterFS(fsys fs.FS, dir string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if _, dup := sources[id]; dup {
			return fmt.Errorf("scheme %q is registered twice", id)
		}
		sources[id] = source{fsys, dir + "/" + name}
	}
	return nil
}

func (s *Scheme) validate() error {
	if s.ID == "" || s.Script == "" {
		return fmt.Errorf("id and script are required")
	}
	if s.Base == "" && len(s.Rules) == 0 && len(s.Table) == 0 {
		return fmt.Errorf("a scheme needs rules, a table or a base")
	}
	if s.Base != "" && converters[s.Convert] == nil {
		return fmt.Errorf("unknown converter %q", s.Convert)
	}
	for i, r := range s.Rules {
		if r.From == "" {
			return fmt.Errorf("rule %d has an empty 'from'", i)
		}
		switch r.Pos {
		case "", "initial", "medial", "final":
		default:
			return fmt.Errorf("rule %d has unknown pos %q", i, r.Pos)
		}
		if r.Lengthen && len(s.Long) == 0 {
			return fmt.Errorf("rule %d uses lengthen but the scheme has no 'long' map", i)
		}
	}
	return nil
}

func loadLocked(id string) (*Scheme, error) {
	if s, ok := parsed[id]; ok {
		return s, nil
	}
	src, ok := sources[id]
	if !ok {
		return nil, fmt.Errorf("romanize: unknown scheme %q", id)
	}
	data, err := fs.ReadFile(src.fsys, src.path)
	if err != nil {
		return nil, fmt.Errorf("romanize: %w", err)
	}
	var s Scheme
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("romanize: %s: %w", src.path, err)
	}
	if s.ID != id {
		return nil, fmt.Errorf("romanize: %s declares id %q, file name says %q", src.path, s.ID, id)
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("romanize: %s: %w", src.path, err)
	}
	parsed[id] = &s
	return &s, nil
}

// Schemes lists every available scheme, sorted by ID. It parses every
// registered scheme, so prefer Get when you only need one.
func Schemes() []Info {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Info, 0, len(sources))
	for id := range sources {
		s, err := loadLocked(id)
		if err != nil {
			panic(err)
		}
		out = append(out, Info{s.ID, s.Name, s.Script, s.Standard, s.Status, s.Reversible})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Transliterator converts text using one scheme. It is immutable and safe for
// concurrent use.
type Transliterator struct {
	scheme *Scheme
	index  map[rune][]*compiledRule // first source rune → rules, longest first
	fold   map[rune]rune
}

type compiledRule struct {
	src       string
	from      []rune
	to        string
	pos, next string
	after     string
	geminate  bool
	lengthen  bool
}

func (r *compiledRule) desc() string {
	if r.lengthen {
		return r.src + " → lengthen previous vowel"
	}
	d := r.src + " → " + r.to
	if r.pos != "" {
		d += " [" + r.pos + "]"
	}
	if r.next != "" {
		d += " [before " + r.next + "]"
	}
	if r.geminate {
		d += " [geminate]"
	}
	return d
}

// Get returns the Transliterator for a scheme ID such as "ru-iso9".
func Get(id string) (*Transliterator, error) {
	mu.Lock()
	defer mu.Unlock()
	if t, ok := compiled[id]; ok {
		return t, nil
	}
	s, err := loadLocked(id)
	if err != nil {
		return nil, err
	}
	if s.Base != "" {
		base, err := loadLocked(s.Base)
		if err != nil {
			return nil, err
		}
		s = derive(s, base)
	}
	t := compile(s)
	compiled[id] = t
	return t, nil
}

// MustGet is like Get but panics on an unknown ID. Handy for package-level vars.
func MustGet(id string) *Transliterator {
	t, err := Get(id)
	if err != nil {
		panic(err)
	}
	return t
}

func derive(s, base *Scheme) *Scheme {
	conv := converters[s.Convert]
	d := *base
	d.ID, d.Name, d.Standard, d.Status, d.Reversible = s.ID, s.Name, s.Standard, s.Status, false
	d.Base, d.Convert = "", ""
	d.Rules = make([]Rule, len(base.Rules))
	for i, r := range base.Rules {
		r.To = conv(r.To)
		d.Rules[i] = r
	}
	d.Table = make(map[string]string, len(base.Table))
	for k, v := range base.Table {
		d.Table[k] = conv(v)
	}
	return &d
}

func compile(s *Scheme) *Transliterator {
	t := &Transliterator{scheme: s, fold: map[rune]rune{}, index: map[rune][]*compiledRule{}}
	for k, v := range s.Fold {
		kr, vr := []rune(k), []rune(v)
		if len(kr) == 1 && len(vr) == 1 {
			t.fold[kr[0]] = vr[0]
		}
	}
	add := func(r *compiledRule) {
		t.index[r.from[0]] = append(t.index[r.from[0]], r)
	}
	key := func(from string) []rune {
		if !s.CaseSensitive {
			from = strings.ToLower(from)
		}
		return []rune(from)
	}
	for _, r := range s.Rules {
		add(&compiledRule{src: r.From, from: key(r.From), to: r.To, pos: r.Pos, next: r.Next,
			after: r.After, geminate: r.Geminate, lengthen: r.Lengthen})
	}
	for from, to := range s.Table {
		if from != "" {
			add(&compiledRule{src: from, from: key(from), to: to})
		}
	}
	// Longest match wins; ties keep file order, so put specific rules first.
	for _, rules := range t.index {
		sort.SliceStable(rules, func(i, j int) bool { return len(rules[i].from) > len(rules[j].from) })
	}
	return t
}

// Info returns metadata about the scheme in use.
func (t *Transliterator) Info() Info {
	s := t.scheme
	return Info{s.ID, s.Name, s.Script, s.Standard, s.Status, s.Reversible}
}

// Reverse returns a Transliterator that converts back to the original script.
// It fails for schemes that are not marked reversible.
func (t *Transliterator) Reverse() (*Transliterator, error) {
	if !t.scheme.Reversible {
		return nil, fmt.Errorf("romanize: scheme %q is not reversible", t.scheme.ID)
	}
	rev := &Scheme{
		ID: t.scheme.ID + "~reverse", Name: t.scheme.Name + " (reverse)",
		Script: "Latin", Standard: t.scheme.Standard, Status: t.scheme.Status,
		Reversible: true, CaseSensitive: t.scheme.CaseSensitive,
	}
	for _, r := range t.scheme.Rules {
		rev.Rules = append(rev.Rules, Rule{From: r.To, To: r.From})
	}
	return compile(rev), nil
}

// Transliterate converts s. Characters without a rule pass through unchanged,
// so mixed-script text is safe to process.
func (t *Transliterator) Transliterate(s string) string {
	var b strings.Builder
	for _, st := range t.Explain(s) {
		b.WriteString(st.Output)
	}
	return b.String()
}

// Explain performs the conversion and reports every rule that fired.
// Useful for debugging a scheme, teaching, and highlighting in UIs.
// Concatenating the Output of every step gives exactly Transliterate's result.
func (t *Transliterator) Explain(s string) []Step {
	runes := []rune(s)
	match := make([]rune, len(runes))
	for i, r := range runes {
		m := r
		if !t.scheme.CaseSensitive {
			m = unicode.ToLower(m)
		}
		if f, ok := t.fold[m]; ok {
			m = f
		}
		match[i] = m
	}

	var steps []Step
	prevOut := "" // output of the previous step if it came from a rule
	offset := 0
	for i := 0; i < len(runes); {
		r, n := t.matchAt(runes, match, i, prevOut)
		if r == nil {
			src := string(runes[i])
			steps = t.push(steps, Step{Source: src, Output: src, Offset: offset})
			prevOut = ""
			offset += len(src)
			i++
			continue
		}

		consumed := n // runes of input used by this step
		switch {
		case r.lengthen:
			// Merge into the previous step: "こ"+"う" → "kō".
			last := &steps[len(steps)-1]
			rs := []rune(last.Output)
			last.Output = string(rs[:len(rs)-1]) + t.scheme.Long[string(rs[len(rs)-1])]
			last.Source += string(runes[i : i+n])
			last.Rule += " + " + r.desc()
			prevOut = last.Output
			offset += len(string(runes[i : i+n]))
		case r.geminate:
			out, desc := r.to, r.desc()
			if r2, n2 := t.matchAt(runes, match, i+n, ""); r2 != nil && !r2.geminate && !r2.lengthen && t.gemDouble(r2.to) != "" {
				// Fuse with the next syllable: "っ"+"か" → "kka".
				out = t.gemDouble(r2.to) + r2.to
				desc += " + " + r2.desc()
				consumed = n + n2
			}
			src := string(runes[i : i+consumed])
			steps = t.push(steps, Step{Source: src, Output: out, Rule: desc, Offset: offset})
			prevOut = out
			offset += len(src)
		default:
			out := r.to
			if !t.scheme.CaseSensitive {
				out = applyCase(out, runes, i, n)
			}
			src := string(runes[i : i+n])
			steps = t.push(steps, Step{Source: src, Output: out, Rule: r.desc(), Offset: offset})
			prevOut = out
			offset += len(src)
		}
		i += consumed
	}
	return steps
}

// push appends a step, adding the scheme's separator between adjacent word
// characters when at least one of the two sides came from a rule.
func (t *Transliterator) push(steps []Step, st Step) []Step {
	if sep := t.scheme.Separator; sep != "" && len(steps) > 0 {
		prev := steps[len(steps)-1]
		pr := []rune(prev.Source)
		cr := []rune(st.Source)
		if (prev.Rule != "" || st.Rule != "") && isWordRune(pr[len(pr)-1]) && isWordRune(cr[0]) {
			st.Output = sep + st.Output
		}
	}
	return append(steps, st)
}

// gemDouble returns the text to put in front of out to double its first
// consonant, or "" when out cannot be doubled (vowels, the moraic n).
func (t *Transliterator) gemDouble(out string) string {
	for prefix, double := range t.scheme.GeminateAs {
		if strings.HasPrefix(out, prefix) {
			return double
		}
	}
	if out == "n" || out == "n'" {
		return ""
	}
	c, _ := firstRune(out)
	if !unicode.IsLetter(c) || strings.ContainsRune("aeiouāēīōūâêîôû", c) {
		return ""
	}
	return string(c)
}

func firstRune(s string) (rune, bool) {
	for _, r := range s {
		return r, true
	}
	return 0, false
}

func (t *Transliterator) matchAt(runes, match []rune, i int, prevOut string) (*compiledRule, int) {
	if i >= len(runes) {
		return nil, 0
	}
	for _, r := range t.index[match[i]] {
		n := len(r.from)
		if i+n > len(runes) || !equal(match[i:i+n], r.from) {
			continue
		}
		prevWord := i > 0 && isWordRune(runes[i-1])
		nextWord := i+n < len(runes) && isWordRune(runes[i+n])
		switch r.pos {
		case "initial":
			if prevWord {
				continue
			}
		case "final":
			if nextWord {
				continue
			}
		case "medial":
			if !prevWord || !nextWord {
				continue
			}
		}
		if r.next != "" {
			if i+n >= len(runes) || !strings.ContainsRune(r.next, match[i+n]) {
				continue
			}
		}
		if r.lengthen && !t.canLengthen(r, prevOut) {
			continue
		}
		return r, n
	}
	return nil, 0
}

func (t *Transliterator) canLengthen(r *compiledRule, prevOut string) bool {
	last, ok := lastRune(prevOut)
	if !ok {
		return false
	}
	if _, ok := t.scheme.Long[string(last)]; !ok {
		return false
	}
	return r.after == "" || strings.ContainsRune(r.after, last)
}

func lastRune(s string) (rune, bool) {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0, false
	}
	return rs[len(rs)-1], true
}

func equal(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }

// applyCase carries the capitalisation of the source over to the output:
// "Ж" → "Zh", but "ЖЖ" and "СССР" → "ZHZH", "SSSR".
func applyCase(out string, runes []rune, i, n int) string {
	if out == "" || !unicode.IsUpper(runes[i]) {
		return out
	}
	allUpper := true
	for _, r := range runes[i : i+n] {
		if !unicode.IsUpper(r) {
			allUpper = false
		}
	}
	neighbourUpper := (i+n < len(runes) && unicode.IsUpper(runes[i+n])) ||
		(i > 0 && unicode.IsUpper(runes[i-1]))
	if (n > 1 && allUpper) || neighbourUpper {
		return strings.ToUpper(out)
	}
	o := []rune(out)
	o[0] = unicode.ToUpper(o[0])
	return string(o)
}
