package main

import (
	"regexp"
	"strings"
	"testing"
)

// A field of an element that was taken out of a container has what the caller put in the element
// (testdata/dart/cases/elemfield, whose list has an iterator of a dependency): a function whose name ends in F has a
// finding, one that ends in C has none, and one that ends in X has a finding that says that the elements of the
// container are not told apart (a known false positive).
func TestDartElementFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemfield")
	rep := fx.analyze(t, nil)
	got := sinkFuncs(rep)
	for _, finding := range rep.Findings {
		if !strings.HasSuffix(finding.Sink.Func, "X") {
			continue
		}
		noted := false
		for _, u := range finding.Uncertainties {
			noted = noted || u.Kind == "container_element_imprecision"
		}
		if !noted {
			t.Errorf("%s: a known false positive without container_element_imprecision", finding.Sink.Func)
		}
	}
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FCX])\(`).FindAllStringSubmatch(fx.read(t, "elemfield.dart"), -1) {
		cases++
		if want := !strings.HasSuffix(m[1], "C"); got[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], got[m[1]], want)
		}
	}
	if cases < 19 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
