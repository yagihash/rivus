package main

import (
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
