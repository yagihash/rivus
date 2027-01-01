package main

import (
	"regexp"
	"strings"
	"testing"
)

// What is put in a map, a list or a field is found where it is read or written through a wider or a narrower type, and the
// fields stay apart (testdata/dart/cases/wideslot).
func TestDartWideSlotKeepsObjects(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "wideslot")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "wideslot.dart"), -1) {
		cases++
		want := strings.HasSuffix(m[1], "F")
		got := seen[m[1]]
		if sinkIn, ok := map[string]string{"paramF": "takenHit", "paramFieldC": "takenField", "paramCleanC": "takenClean",
			"looseParamF": "heldHit", "looseParamFieldC": "heldField", "looseParamCleanC": "heldClean", "widePutReadArgF": "readTyped"}[m[1]]; ok {
			got = seen[sinkIn]
		}
		if got != want {
			t.Errorf("%s: finding = %v, want %v", m[1], got, want)
		}
	}
	if cases < 138 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
