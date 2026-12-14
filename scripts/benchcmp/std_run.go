package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// StdRow is a flow row of a standard-library function (stdlib/<lang>/truth/<kind>.flow.jsonl of rivus-bench), classified as the rows of truth/<lang> are.
// A fixture of stdlib/ is the call of one std function and nothing else, so the class of a row says whether rivus's model of that function carries the value
// the way the real function does. Carry is what the run decided (whole, part, derived, none); a derived row (a length, an index) counts as a flow.
type StdRow struct {
	Row
	Kind    string // strings, format, encoding, errors, collections
	Carry   string
	StdFunc string
	StdPkg  string
	// ValueDependent is the mark of a row of carry none whose verdict is decided by the values the take used (int.tryParse(s) ?? 0 is always 0 for the four
	// non-numeric sources, and a numeric one would flow): a static tool cannot tell it from a real none, so it is counted apart (see CarryKey).
	ValueDependent bool
}

// stdCarryValueDependent is the carry key under which the rows marked value_dependent are counted: their own entry, next to the none of the rows with no mark.
const stdCarryValueDependent = "none_value_dependent"

// CarryKey is the carry under which a row is counted: its carry, except that a value_dependent row has an entry of its own.
func (r StdRow) CarryKey() string {
	if r.ValueDependent {
		return stdCarryValueDependent
	}
	return r.Carry
}

// stdResult is what the measurement of the std functions gives for one language.
type stdResult struct {
	Lang string
	Rows []StdRow
	// NoTruth: the checkout has no stdlib/ tree of the language.
	NoTruth bool
}

// stdTag is what a row of stdlib/ has besides the fields of a row of truth/<lang>.
type stdTag struct {
	Kind    string `json:"std_kind"`
	Carry   string `json:"carry"`
	StdFunc string `json:"std_func"`
	StdPkg  string `json:"std_pkg"`
	// ValueDependent is omitted by a row with no mark.
	ValueDependent bool `json:"value_dependent"`
}

func readStdTags(b []byte) ([]stdTag, error) {
	var out []stdTag
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t stdTag
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if t.Kind == "" || t.Carry == "" || t.StdFunc == "" {
			return nil, fmt.Errorf("line %d: no std_kind, carry or std_func: is this a row of stdlib/ (rivus-bench v0.15.0 or newer)?", n)
		}
		if t.ValueDependent && t.Carry != "none" {
			return nil, fmt.Errorf("line %d: value_dependent is only for a row whose carry is none, not %q", n, t.Carry)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

func stdRoot(bench, lang string) string { return filepath.Join(bench, "stdlib", lang) }

// stdKinds gives the kinds of a language that have a ground truth (the name of a truth file), sorted.
func stdKinds(bench, lang string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(stdRoot(bench, lang), "truth", "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		out = append(out, strings.TrimSuffix(filepath.Base(f), ".flow.jsonl"))
	}
	sort.Strings(out)
	return out, nil
}

// stdLang gives the Lang that runs rivus on the fixtures of stdlib/<lang>/<kind>. ok is false for a language with no ground truth in this checkout. A
// fixture of Go is a package main of the module of rivus-bench, as a fixture of fixtures/go is, so it has the same rules and the same places.
func stdLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	kinds, err := stdKinds(bench, l.Name)
	if err != nil || len(kinds) == 0 {
		return Lang{}, false, err
	}
	if l.Name == "dart" {
		// the extractor and the SDK are checked before the packages are fetched: a machine without them says so, not "pub get failed"
		if err := checkDart(bench, dartExtractor); err != nil {
			return Lang{}, false, err
		}
		ws, err := dartStdWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, false, err
		}
		return dartStdLang(ws), true, nil
	}
	if l.Name == "rust" {
		// as for Dart: the fixtures and the extractor are checked before the workspace is made
		if err := checkRust(bench, rustExtractor); err != nil {
			return Lang{}, false, err
		}
		ws, err := rustStdWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, false, err
		}
		return rustStdLang(ws), true, nil
	}
	if l.Name != "go" {
		return Lang{}, false, fmt.Errorf("stdlib/%s has a ground truth, and benchcmp does not know how to run it yet", l.Name)
	}
	dir := func(kind string) string { return filepath.Join(stdRoot(bench, "go"), kind) }
	return Lang{
		Name:  "go",
		Title: "Go",
		Rules: func(_, kind string) (string, error) {
			return render("rules", goRulesTmpl, struct{ Package string }{path.Join(modulePath, "stdlib/go", kind)})
		},
		Args:   func(_, kind string) []string { return []string{"-C", dir(kind)} },
		Source: func(_, kind string) (*Source, error) { return LoadSource(dir(kind)) },
		Check:  func(string) error { return nil },
	}, true, nil
}

// runStd measures the std functions of every language of the list. Every language is checked first.
func runStd(list, rivus, bench string, workers int) ([]stdResult, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "benchcmp-std")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var out []stdResult
	for _, l := range langs {
		sl, ok, err := stdLang(l, bench, tmp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		if !ok {
			out = append(out, stdResult{Lang: l.Name, NoTruth: true})
			continue
		}
		if err := sl.Check(bench); err != nil {
			return nil, err
		}
		if l.Batch != nil {
			kinds, _ := stdKinds(bench, l.Name)
			if err := prefetch(rivus, bench, []string{"./stdlib/go/..."}, tmp, workers, func() {
				for _, k := range kinds {
					_, _ = stdKind(sl, rivus, bench, k, tmp)
				}
			}); err != nil {
				return nil, fmt.Errorf("%s: std: %w", l.Name, err)
			}
		}
		r, err := runStdLang(sl, rivus, bench, tmp, workers)
		if err != nil {
			return nil, fmt.Errorf("%s: std: %w", l.Name, err)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lang < out[j].Lang })
	return out, nil
}

func runStdLang(l Lang, rivus, bench, tmp string, workers int) (stdResult, error) {
	res := stdResult{Lang: l.Name}
	kinds, err := stdKinds(bench, l.Name)
	if err != nil {
		return res, err
	}
	outs := make([][]StdRow, len(kinds))
	errs := make([]error, len(kinds))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, k := range kinds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			outs[i], errs[i] = stdKind(l, rivus, bench, k, tmp)
			if errs[i] != nil {
				errs[i] = fmt.Errorf("%s: %w", k, errs[i])
			}
		}()
	}
	wg.Wait()
	for i := range kinds {
		if errs[i] != nil {
			return res, errs[i]
		}
		res.Rows = append(res.Rows, outs[i]...)
	}
	return res, nil
}

func stdKind(l Lang, rivus, bench, kind, tmp string) ([]StdRow, error) {
	fb, err := os.ReadFile(filepath.Join(stdRoot(bench, l.Name), "truth", kind+".flow.jsonl"))
	if err != nil {
		return nil, err
	}
	truths, err := ParseTruth(bytes.NewReader(fb))
	if err != nil {
		return nil, err
	}
	tags, err := readStdTags(fb)
	if err != nil {
		return nil, err
	}
	for _, t := range truths {
		if t.Fixture != kind {
			return nil, fmt.Errorf("a flow row of fixture %q", t.Fixture)
		}
	}
	var src *Source // nil for a language that compares lines only (Dart)
	if l.Source != nil {
		if src, err = l.Source(bench, kind); err != nil {
			return nil, err
		}
	}
	rules, err := l.Rules(bench, kind)
	if err != nil {
		return nil, err
	}
	rulesFile := filepath.Join(tmp, l.Name+"-std-"+kind+".rules.yaml")
	if err := os.WriteFile(rulesFile, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	args := append(append([]string{}, flowFlags()...), "-detail", "summary", "-rules", rulesFile)
	analysis, err := analyzeUnit(rivus, append(args, l.Args(bench, kind)...))
	if errors.Is(err, errPlanned) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("rivus analyze: %w", err)
	}
	res, err := ParseResult(bytes.NewReader(analysis), src)
	if err != nil {
		return nil, fmt.Errorf("%w%s", err, summaryOf(analysis))
	}
	var rows []StdRow
	for i, r := range ClassifyAll(l.Name, truths, res) {
		t := tags[i]
		rows = append(rows, StdRow{Row: r, Kind: t.Kind, Carry: t.Carry, StdFunc: t.StdFunc, StdPkg: t.StdPkg, ValueDependent: t.ValueDependent})
	}
	return rows, nil
}
