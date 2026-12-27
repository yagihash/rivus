package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
)

// A key that is a parameter of a Dart function is not analysed again for each constant a caller gives it
// (testdata/dart/cases/keyargs: two chains of 12 functions, each function giving the next a constant of its own). The findings stay (the key falls to any
// element), and the number of reanalyses stays near the number of functions: with a reanalysis for each constant down a chain it is
// the square of the length, which only the scale watch of main caught before this test.
func TestDartKeyParamsAreNotReanalysed(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "keyargs")
	c := exec.Command(binary, "analyze", "-ir", fx.ir, "-rules", filepath.Join(fx.dir, "rules.yaml"), "-rules", filepath.Join(fx.dir, "rules.rules.yaml"), "-pass-stats")
	c.Dir = fx.dir
	out, err := c.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Stats struct {
			Reanalyses   int `json:"reanalyses"`
			SummaryElems int `json:"summary_elems"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	// 28 and 36 when the key is not noted; 132 and 102 when each constant has the callee analysed again
	if rep.Stats.Reanalyses > 40 || rep.Stats.SummaryElems > 50 {
		t.Errorf("reanalyses=%d summary_elems=%d: a key parameter is analysed again for each constant (want at most 40 and 50)", rep.Stats.Reanalyses, rep.Stats.SummaryElems)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, name := range []string{"map11", "idx11"} {
			if !seen[name] {
				t.Errorf("%v: no finding at %s", flags, name)
			}
		}
	}
}
