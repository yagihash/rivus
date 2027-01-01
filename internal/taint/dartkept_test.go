package taint

import (
	"slices"
	"strings"
	"testing"
)

// A function that keeps an object on its own side and returns it: each function of testdata/dart/cases/kept whose name
// ends in F has a finding, and those that end in C have none. The summary says that the result is what the cell holds
// for an object that the function makes, and not for an argument: that adds no finding, and its callers do not end.
func TestDartCaseKeptResult(t *testing.T) {
	e := testDartCaseFC(t, "kept", 11)
	toCell := map[string]bool{} // whether the summary says that the result is what a cell points to
	for fn, sum := range e.summaries {
		name := string(fn.ID)[strings.LastIndex(string(fn.ID), "#")+1:]
		toCell[name] = slices.ContainsFunc(sum.Aliases, func(a AliasOut) bool { return a.Kind == aliasRet && a.TPath != "" })
	}
	for name, want := range map[string]bool{"Q.mk": true, "L.mk": true, "Q.keep": false, "L.reg": false} {
		if got, ok := toCell[name]; !ok || got != want {
			t.Errorf("%s: summarised %v, result is what a cell holds %v, want %v", name, ok, got, want)
		}
	}
}
