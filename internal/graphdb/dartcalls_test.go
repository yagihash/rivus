package graphdb

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A Dart function whose rows of calls all name a method has nothing for dartImplicit to answer: ok is false, so that implicitOf
// tries its other hands as for a function with no row. A row that names a function value answers.
func TestDartImplicitNeedsARowThatNamesAFunction(t *testing.T) {
	t.Parallel()
	rs, err := model.Parse(strings.NewReader(`ruleset: t@1
propagators:
  - symbol: dart:core#A.onlyMethod
    calls: [{method: m}]
  - symbol: dart:core#A.both
    calls: [{method: m}, {fn: arg0}]
  - symbol: dart:core#A.fn
    calls: [{fn: arg0}]
`), "t.yaml")
	if err != nil {
		t.Fatal(err)
	}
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
