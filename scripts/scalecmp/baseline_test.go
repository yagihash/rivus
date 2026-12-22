package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// baselineReport makes a report of one shape at the sizes 1 and 2 whose counts are all v.
func baselineReport(name string, v int64) *Report {
	s := ShapeResult{Name: name, Param: "fields"}
	for _, n := range []int{1, 2} {
		work := map[string]int64{}
		for _, m := range baselineCounts {
			work[m] = v
		}
		s.Runs = append(s.Runs, Run{N: n, Work: work})
	}
	return &Report{OK: true, Shapes: []ShapeResult{s}}
}

func written(t *testing.T, path string, rep *Report, all bool) *Baseline {
	t.Helper()
	if err := writeBaseline(path, rep, all); err != nil {
		t.Fatal(err)
	}
	b, err := loadBaseline(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBaselineCompare(t *testing.T) {
	base := written(t, filepath.Join(t.TempDir(), "b.json"), baselineReport("a", 100), true)

	rep := baselineReport("a", 100)
	if notes := base.compare(rep, true); !rep.OK || len(notes) != 0 {
		t.Fatalf("the same counts: ok=%v failures=%v notes=%v", rep.OK, rep.Failures, notes)
	}

	rep = baselineReport("a", 100)
	rep.Shapes[0].Runs[1].Work["adds_total"] = 125
	base.compare(rep, true)
	want := []string{"a fields=2: adds_total 100 → 125 (+25, +25.0%) is above the baseline"}
	if rep.OK || !slices.Equal(rep.Failures, want) {
		t.Fatalf("one count above: ok=%v failures=%q", rep.OK, rep.Failures)
	}

	rep = baselineReport("a", 99)
	if notes := base.compare(rep, true); !rep.OK || len(notes) != 2*len(baselineCounts) {
		t.Fatalf("counts below: ok=%v notes=%d", rep.OK, len(notes))
	}

	rep = baselineReport("new", 1)
	base.compare(rep, true)
	got := strings.Join(rep.Failures, "\n")
	for _, w := range []string{"new fields=1: not in the baseline", "a 1: in the baseline and not measured", "a 2: in the baseline and not measured"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in %q", w, got)
		}
	}

	rep = &Report{OK: true}
	if base.compare(rep, false); !rep.OK {
		t.Errorf("with -only, a shape that was not asked for is not a failure: %v", rep.Failures)
	}
}

func TestWriteBaselineIsIdempotentAndKeepsTheShapesNotMeasured(t *testing.T) {
	p := filepath.Join(t.TempDir(), "b.json")
	written(t, p, baselineReport("a", 1), true)
	written(t, p, baselineReport("b", 2), false)
	first, _ := os.ReadFile(p)
	b := written(t, p, baselineReport("b", 2), false)
	second, _ := os.ReadFile(p)
	if string(first) != string(second) {
		t.Errorf("the same report twice:\n%s\n%s", first, second)
	}
	if len(b.Shapes) != 2 || b.Shapes["a"]["2"]["passes"] != 1 || b.Shapes["b"]["2"]["passes"] != 2 {
		t.Errorf("shapes %v", b.Shapes)
	}
	if b := written(t, p, baselineReport("b", 2), true); len(b.Shapes) != 1 {
		t.Errorf("a whole run leaves only what it measured: %v", b.Shapes)
	}
}

func TestLoadBaselineRefusesAMissingCount(t *testing.T) {
	p := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(p, []byte(`{"schema":1,"shapes":{"a":{"1":{"passes":1}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBaseline(p); err == nil {
		t.Fatal("a size with one count was read")
	}
}

// A shape or a size of the heavy configurations without its baseline would make the watch of main fail, so the files
// are checked where a pull request runs.
func TestHeavyBaselinesHaveTheShapesAndSizesOfTheWatch(t *testing.T) {
	for _, lang := range []string{"", "-dart"} {
		shapes, err := loadShapes("shapes-heavy" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		base, err := loadBaseline("baseline-heavy" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		want, got := []string{}, []string{}
		for _, s := range shapes {
			s.Steps = 2
			for _, n := range s.sizes() {
				want = append(want, s.Name+" "+strconv.Itoa(n))
			}
		}
		for name, sizes := range base.Shapes {
			for n := range sizes {
				got = append(got, name+" "+n)
			}
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(want, got) {
			t.Errorf("baseline-heavy%s.json has %v, the watch measures %v (write it again: see doc.go)", lang, got, want)
		}
		// values in the fields add work that the sizes of the summaries do not show
		if !slices.ContainsFunc(shapes, func(s Shape) bool { return s.Name == "wrapwide-filled" }) {
			t.Errorf("shapes-heavy%s.json has no wrapwide-filled", lang)
		}
	}
}
