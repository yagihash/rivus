package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

// The real baselines (scripts/bench/baselines/) hold go, dart and rust. A job of one language (BENCH_LANGS=go, as the matrix of ci.yml runs it) measures
// only that language: the counts it measured are the baseline's own, restricted to it, and they must pass with -langs of that language and
// with the pair go,dart (the job of before Rust), while the whole file without -langs must still fail for a language that was not measured.
func TestRealBaselinesPassPerLanguage(t *testing.T) {
	for _, name := range []string{"flow", "flow-default"} {
		f, err := openBaseline("../bench/baselines/" + name)
		if err != nil {
			t.Fatal(err)
		}
		base, err := ReadBaseline(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []string{"go", "dart", "rust"} {
			if _, ok := base[l]; !ok {
				t.Fatalf("%s has no %s", name, l)
			}
			if got := CheckRatchetLangs(base, RatchetFile{l: base[l]}, []string{l}); len(got) != 0 {
				t.Errorf("%s, -langs %s: %v", name, l, got)
			}
			// a job whose match_caveat is one off the baseline fails (the baseline must be updated)
			off := base[l]
			off.MatchCaveat++
			if got := CheckRatchetLangs(base, RatchetFile{l: off}, []string{l}); len(got) == 0 {
				t.Errorf("%s, -langs %s: a match_caveat one off the baseline must fail", name, l)
			}
		}
		godart := RatchetFile{"go": base["go"], "dart": base["dart"]}
		if got := CheckRatchetLangs(base, godart, []string{"go", "dart"}); len(got) != 0 {
			t.Errorf("%s, -langs go,dart: %v", name, got)
		}
		if got := CheckRatchet(base, godart); len(got) == 0 {
			t.Errorf("%s: without -langs, rust not measured must fail", name)
		}
	}
	f, err := openBaseline("../bench/baselines/calls")
	if err != nil {
		t.Fatal(err)
	}
	base, err := ReadCallsBaseline(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []string{"go", "dart", "rust"} {
		if _, ok := base[l]; !ok {
			t.Fatalf("baselines/calls has no %s", l)
		}
		if !base[l].hasExtra() {
			t.Errorf("baselines/calls: %s does not guard extra", l)
		}
		if got := CheckCallsRatchetLangs(base, CallsRatchetFile{l: base[l]}, []string{l}); len(got) != 0 {
			t.Errorf("calls, -langs %s: %v", l, got)
		}
	}
	godart := CallsRatchetFile{"go": base["go"], "dart": base["dart"]}
	if got := CheckCallsRatchetLangs(base, godart, []string{"go", "dart"}); len(got) != 0 {
		t.Errorf("calls, -langs go,dart: %v", got)
	}
	if got := CheckCallsRatchet(base, godart); len(got) == 0 {
		t.Error("calls: without -langs, rust not measured must fail")
	}
}

// Every field of the real baselines is one that the ratchet judges (doc.go, "Rules for the baseline files"): a number that is not judged goes stale in the
// file (#948). For each language of each file, the keys must be the judged metrics (the guarded counts, and match_caveat for the flows), and moving
// any one of them by one must make the ratchet of that language fail.
func TestRealBaselinesHoldOnlyJudgedFields(t *testing.T) {
	type kind struct {
		// judged returns the names that the ratchet judges for lang of the file.
		judged func(file []byte, lang string) ([]string, error)
		// check reads base as the baseline and now as the measured counts of lang, and returns the lines that make the ratchet fail.
		check func(base, now []byte, lang string) ([]string, error)
	}
	flows := kind{
		judged: func(file []byte, lang string) ([]string, error) {
			b, err := ReadBaseline(bytes.NewReader(file))
			if err != nil {
				return nil, err
			}
			// match_caveat is judged apart from the counts (checkCaveats, ratchet_caveat.go)
			return append(metricNames(b.counts()[lang]), "match_caveat"), nil
		},
		check: func(base, now []byte, lang string) ([]string, error) {
			b, err := ReadBaseline(bytes.NewReader(base))
			if err != nil {
				return nil, err
			}
			n, err := ReadBaseline(bytes.NewReader(now))
			if err != nil {
				return nil, err
			}
			return CheckRatchetLangs(b, RatchetFile{lang: n[lang]}, []string{lang}), nil
		},
	}
	calls := kind{
		judged: func(file []byte, lang string) ([]string, error) {
			b, err := ReadCallsBaseline(bytes.NewReader(file))
			if err != nil {
				return nil, err
			}
			return metricNames(b.counts()[lang]), nil
		},
		check: func(base, now []byte, lang string) ([]string, error) {
			b, err := ReadCallsBaseline(bytes.NewReader(base))
			if err != nil {
				return nil, err
			}
			n, err := ReadCallsBaseline(bytes.NewReader(now))
			if err != nil {
				return nil, err
			}
			return CheckCallsRatchetLangs(b, CallsRatchetFile{lang: n[lang]}, []string{lang}), nil
		},
	}
	for _, f := range []struct {
		name string
		kind kind
	}{{"flow", flows}, {"flow-default", flows}, {"calls", calls}} {
		file, err := realBaselineFile("../bench/baselines/" + f.name)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]map[string]int
		if err := json.Unmarshal(file, &fields); err != nil {
			t.Fatalf("%s: %v", f.name, err)
		}
		if len(fields) == 0 {
			t.Fatalf("%s has no language", f.name)
		}
		for lang, counts := range fields {
			names, err := f.kind.judged(file, lang)
			if err != nil {
				t.Fatalf("%s: %v", f.name, err)
			}
			judged := map[string]bool{}
			for _, n := range names {
				if n == "extra_structure" {
					continue // judged, but derived (extra - extra_context): the file does not have it
				}
				judged[n] = true
				if _, ok := counts[n]; !ok {
					t.Errorf("%s: %s has no %s, which the ratchet judges", f.name, lang, n)
				}
			}
			for k := range counts {
				if !judged[k] {
					t.Errorf("%s: %s has %s, which the ratchet does not judge (a number that is only read goes in the body of the pull request, with the run it was measured in)", f.name, lang, k)
					continue
				}
				moved := map[string]map[string]int{}
				for l, c := range fields {
					moved[l] = maps.Clone(c)
				}
				moved[lang][k]++
				now, err := json.Marshal(moved)
				if err != nil {
					t.Fatal(err)
				}
				got, err := f.kind.check(file, now, lang)
				if err != nil {
					t.Fatalf("%s: %v", f.name, err)
				}
				if len(got) == 0 {
					t.Errorf("%s: %s %s moved by one, but the ratchet passed: the field is not judged", f.name, lang, k)
				}
			}
		}
	}
}

func metricNames(m metrics) []string {
	names := make([]string, 0, len(m))
	for _, c := range m {
		names = append(names, c.name)
	}
	return names
}

// The real baseline of the combos (baselines/combos) follows the same rules: it is written in the form of -update (so that it holds the judged
// counts and nothing else), every count of it is judged (moving any one by one makes the ratchet of its language fail), and each language of it passes
// on its own with -langs (the jobs of CI measure one language each). Rust is not in it while rivus-bench has no ground truth of its combos.
func TestRealCombosBaseline(t *testing.T) {
	file, err := realBaselineFile("../bench/baselines/combos")
	if err != nil {
		t.Fatal(err)
	}
	base, err := ReadCombosBaseline(bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	var again bytes.Buffer
	if err := WriteCombosBaseline(&again, base); err != nil {
		t.Fatal(err)
	}
	if again.String() != string(file) {
		t.Errorf("baselines/combos is not in the form that -update writes (a field that is not judged, or one that is missing?):\n%s", again.String())
	}
	if len(base) == 0 {
		t.Fatal("baselines/combos has no language")
	}
	// a language is measured with its return direction ("<lang>:ret", rivus-bench v0.11.0) and the one of the other module ("<lang>:xmod", v0.18.0), which
	// -langs checks with it: of is the measurement of a key with its other directions as the baseline has them
	of := func(l string, b ComboLangBaseline) CombosRatchetFile {
		f := CombosRatchetFile{l: b}
		for _, d := range keyedDirs() {
			if r, ok := base[dirKey(l, d)]; ok && !strings.Contains(l, ":") {
				f[dirKey(l, d)] = r
			}
		}
		return f
	}
	for l, b := range base {
		if strings.Contains(l, ":") {
			continue // checked with its language
		}
		if got := CheckCombosRatchet(base, comboMeasured{File: of(l, b)}, []string{l}); len(got) != 0 {
			t.Errorf("combos, -langs %s: %v", l, got)
		}
		if b.has(true) {
			if got := CheckCombosRatchet(base, comboMeasured{File: of(l, b), Default: true}, []string{l}); len(got) != 0 {
				t.Errorf("combos, -default-flags -langs %s: %v", l, got)
			}
		}
	}
	// every number of the file, moved by one: the ratchet of its language fails
	var raw map[string]any
	if err := json.Unmarshal(file, &raw); err != nil {
		t.Fatal(err)
	}
	var paths [][]string
	var walk func(v any, path []string)
	walk = func(v any, path []string) {
		switch x := v.(type) {
		case map[string]any:
			for k, c := range x {
				walk(c, append(append([]string(nil), path...), k))
			}
		case float64:
			paths = append(paths, path)
		}
	}
	walk(raw, nil)
	if len(paths) == 0 {
		t.Fatal("baselines/combos has no number")
	}
	for _, p := range paths {
		var moved map[string]any
		if err := json.Unmarshal(file, &moved); err != nil {
			t.Fatal(err)
		}
		m := moved
		for _, k := range p[:len(p)-1] {
			m = m[k].(map[string]any)
		}
		m[p[len(p)-1]] = m[p[len(p)-1]].(float64) + 1
		b, err := json.Marshal(moved)
		if err != nil {
			t.Fatal(err)
		}
		now, err := ReadCombosBaseline(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		// a count of flow_default is judged by the check of the default flags (combos-ratchet -default-flags)
		def := slices.Contains(p, sideFlowDefault)
		measured := CombosRatchetFile{p[0]: now[p[0]]}
		if !def && !strings.Contains(p[0], ":") {
			measured = of(p[0], now[p[0]])
			measured[p[0]] = now[p[0]]
		}
		if got := CheckCombosRatchet(base, comboMeasured{File: measured, Default: def}, []string{p[0]}); len(got) == 0 {
			t.Errorf("baselines/combos: %s moved by one, but the ratchet passed: the field is not judged", strings.Join(p, "."))
		}
	}
}

// realBaselineFile is a real baseline (a directory of scripts/bench/baselines) in the form of the single file that -update writes: the files put together,
// indented, with a trailing newline.
func realBaselineFile(dir string) ([]byte, error) {
	b, err := readBaselineBytes(dir)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}
