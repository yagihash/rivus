package main

import (
	"regexp"
	"strings"
	"testing"
)

// A field of an element that was taken out of a container has what the caller put in the element
// (testdata/dart/cases/elemfield, whose list has an iterator of a dependency): a function whose name ends in F has a
// finding, one that ends in C has none, one that ends in X has a finding that says that the elements of the container
// are not told apart (a known false positive), and one that ends in P has a finding that says that it goes through
// aliasing (a write through the element that was taken out).
func TestDartElementFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemfield")
	rep := fx.analyze(t, nil)
	got := sinkFuncs(rep)
	// what a finding of a function with that ending has to say
	notes := map[string]string{"X": "container_element_imprecision", "P": "pointer_alias"}
	for _, finding := range rep.Findings {
		want := notes[finding.Sink.Func[len(finding.Sink.Func)-1:]]
		if want == "" {
			continue
		}
		noted := false
		for _, u := range finding.Uncertainties {
			noted = noted || u.Kind == want
		}
		if !noted {
			t.Errorf("%s: a finding without %s", finding.Sink.Func, want)
		}
	}
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FCXP])\(`).FindAllStringSubmatch(fx.read(t, "elemfield.dart"), -1) {
		cases++
		if want := !strings.HasSuffix(m[1], "C"); got[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], got[m[1]], want)
		}
	}
	if cases < 24 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
