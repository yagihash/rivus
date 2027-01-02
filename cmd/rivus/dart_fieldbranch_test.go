package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A side of a branch that no store of the field can take reaches no sink; a field that may be written where no store is seen
// keeps both (testdata/dart/cases/fieldbranch for a program, fieldbranch_lib for a library beside one, and fieldbranch_erased and
// fieldbranch_mirrors for what opens every class: a case is a function with a source; F must be found, C must not).
func TestDartBranchOnAFieldThatOnlyHoldsConstants(t *testing.T) {
	t.Parallel()
	for name, least := range map[string]int{"fieldbranch": 9, "fieldbranch_lib": 6, "fieldbranch_erased": 1, "fieldbranch_mirrors": 1} {
		t.Run(name, func(t *testing.T) { t.Parallel(); runDartFieldBranch(t, name, least) })
	}
}

func runDartFieldBranch(t *testing.T, name string, least int) {
	fx := dartFixture(t, name)
	// (a program that nothing imports is under bin/)
	topic := "topic.dart"
	if _, err := os.Stat(filepath.Join(fx.dir, "bin", topic)); err == nil {
		topic = "../bin/" + topic
	}
	src := fx.read(t, topic)
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sourceFuncs(fx.analyze(t, flags))
		cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1)
		if len(cases) < least {
			t.Fatalf("only %d cases read from the fixture", len(cases))
		}
		for _, m := range cases {
			if want := !strings.HasSuffix(m[1], "C"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
	}
}
