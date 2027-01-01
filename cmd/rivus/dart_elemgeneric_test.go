package main

import (
	"regexp"
	"strings"
	"testing"
)

// The fields of an element stay apart where its static type names no class and it is taken out of a list by a member of
// the library, a loop or a callback (testdata/dart/cases/elemgeneric): a function that ends in F has a finding, one that
// ends in C has none.
func TestDartElementOfNoClassKeepsFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemgeneric")
	// the sink is in the callback of the case (`firstF$1`) or in the case itself
	seen := map[string]bool{}
	for fn := range sinkFuncs(fx.analyze(t, nil)) {
		name, _, _ := strings.Cut(fn, "$")
		seen[name] = true
	}
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(\)`).FindAllStringSubmatch(fx.read(t, "elemgeneric.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 24 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}

// `Iterator.current` and the `value` and `key` of a `MapEntry` keep the fields of an element too (elemmap.dart). The
// helpers are shared by the element types, so a finding counts for a case only when its source is in the case itself.
func TestDartElementOfAMapOrIteratorKeepsFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemgeneric")
	name := func(fn string) string {
		fn, _, _ = strings.Cut(fn[strings.LastIndex(fn, "#")+1:], "$")
		return fn
	}
	seen := map[string]bool{}
	for _, f := range fx.analyze(t, nil).Findings {
		if name(f.Source.Func) == name(f.Sink.Func) {
			seen[name(f.Sink.Func)] = true
		}
	}
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(\)`).FindAllStringSubmatch(fx.read(t, "elemmap.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 48 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
