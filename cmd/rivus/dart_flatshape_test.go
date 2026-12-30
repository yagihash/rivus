package main

import (
	"regexp"
	"strings"
	"testing"
)

// testdata/dart/cases/flatshape: records that a function copies (a spread) or puts into a list or a map (`add`, a store by index or by key), and a
// read of another field of an element. A function whose name ends in F has a finding, C has none, FpC has none to be found and is reported now (a known false
// positive; the name is to be changed when it is fixed).
func TestDartFlatShape(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "flatshape")
	src := fx.read(t, "flatshape.dart")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+(?:FpC|F|C))\(`).FindAllStringSubmatch(src, -1) {
		cases++
		want := strings.HasSuffix(m[1], "F") || strings.HasSuffix(m[1], "FpC")
		if seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases != 14 {
		t.Errorf("%d cases read from the fixture, want 14", cases)
	}
}

// With -pass-stats a step of a path says when it is the application of a summary that did not keep the shape of what it read (Step.Flat),
// and stats.flat_outputs counts such elements of the summaries by why. The false positive of the fixture goes through such a step:
// `addAll` (a model).
func TestDartFlatShapeCauses(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "flatshape")
	rep := fx.analyze(t, []string{"-pass-stats"})
	if len(rep.Stats.FlatOutputs) == 0 {
		t.Errorf("stats.flat_outputs is empty")
	}
	want := map[string]string{"addAllForFpC": "model"}
	got := map[string]string{}
	for _, f := range rep.Findings {
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
		for _, p := range f.Paths {
			for _, st := range p.StepList() {
				if st.Flat != "" {
					got[name] = st.Flat
				}
			}
		}
	}
	for name, cause := range want {
		if got[name] != cause {
			t.Errorf("%s: flat hop = %q, want %q", name, got[name], cause)
		}
	}
}
