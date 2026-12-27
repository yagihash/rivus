package graphdb

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sg"
)

// A Dart function whose rows of calls all name a method has nothing for dartImplicit to answer: ok is false, so that implicitOf
// tries its other hands as for a function with no row. A row that names a function value answers.
func TestDartImplicitNeedsARowThatNamesAFunction(t *testing.T) {
	t.Parallel()
	rs := ModelSet(t, `entries:
    - calls:
        - method: m
      function: dart:core#A.onlyMethod
    - calls:
        - method: m
        - function_at: arg0
      function: dart:core#A.both
    - calls:
        - function_at: arg0
      function: dart:core#A.fn
language: dart
model: migrated/dartcalls-16
`)
	rules := model.Merge(rs)
	call := func(sym string) *sg.Instr {
		return &sg.Instr{Callee: &ir.Callee{Kind: ir.CalleeDynamic, Symbol: sym}}
	}
	for _, tc := range []struct {
		sym string
		ok  bool
	}{
		{"dart:core#A.onlyMethod", false},
		{"dart:core#A.both", true},
		{"dart:core#A.fn", true},
		{"dart:core#A.none", false},
	} {
		if _, _, ok := dartImplicit(rules, nil, call(tc.sym)); ok != tc.ok {
			t.Errorf("%s: ok = %v, want %v", tc.sym, ok, tc.ok)
		}
	}
	if _, _, ok := dartImplicit(nil, nil, call("dart:core#A.fn")); ok {
		t.Error("without rules: ok")
	}
}

// ModelSet is the rule set of one model file.
func ModelSet(t *testing.T, file string) *model.RuleSet {
	t.Helper()
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte(file)}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := layered.RuleSet(modelfile.FileID{Name: "m.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	return rs
}
