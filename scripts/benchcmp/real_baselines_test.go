package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"testing"
)

// The real baselines (scripts/bench/*.json) hold go, dart and rust. A job of one language (BENCH_LANGS=go, as the matrix of ci.yml runs it) measures
// only that language: the counts it measured are the baseline's own, restricted to it, and they must pass with -langs of that language and
// with the pair go,dart (the job of before Rust), while the whole file without -langs must still fail for a language that was not measured.
func TestRealBaselinesPassPerLanguage(t *testing.T) {
	for _, name := range []string{"baseline.json", "baseline-default.json"} {
		f, err := os.Open("../bench/" + name)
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
	f, err := os.Open("../bench/calls-baseline.json")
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
			t.Fatalf("calls-baseline.json has no %s", l)
		}
		if !base[l].hasExtra {
			t.Errorf("calls-baseline.json: %s does not guard extra", l)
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

// Every field of the real baselines is one that the ratchet judges (README, "基準のファイルの決まり"): a number that is not judged goes stale in the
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
	}{{"baseline.json", flows}, {"baseline-default.json", flows}, {"calls-baseline.json", calls}} {
		file, err := os.ReadFile("../bench/" + f.name)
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
				judged[n] = true
				if _, ok := counts[n]; !ok {
					t.Errorf("%s: %s has no %s, which the ratchet judges", f.name, lang, n)
				}
			}
			for k := range counts {
				if !judged[k] {
					t.Errorf("%s: %s has %s, which the ratchet does not judge (a number that is only read goes in a document such as scripts/bench/calls-notes.md, with the run it was measured in)", f.name, lang, k)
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
