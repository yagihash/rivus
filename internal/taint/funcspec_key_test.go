package taint

import (
	"go/constant"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The analyses of one function with the same function values given are kept in one table, and the users that run together make
// them in any order: an analysis made at a deeper level passes the values on to fewer functions (maxSpecDepth), so it must not
// stand for the same key as the one a shallower user is owed.
func TestSpecKeyTellsTheDepthApart(t *testing.T) {
	var keys specKeys
	fn := &sg.Func{ID: "package:p/a.dart#f"}
	seeds := []funcSeed{{param: 0, path: "", id: "package:p/a.dart#g"}}
	if keys.key(fn, seeds, nil, nil, nil, nil, 0) == keys.key(fn, seeds, nil, nil, nil, nil, 1) {
		t.Fatal("the same key for two depths")
	}
	first, again := keys.key(fn, seeds, nil, nil, nil, nil, 1), keys.key(fn, seeds, nil, nil, nil, nil, 1)
	if first != again {
		t.Fatal("the key is not stable")
	}
}

// A key that stood for two analyses would apply the summary of one at the call of the other: each difference in what an
// analysis is given must show in its key, also where the parts written one after another could be read in two ways.
func TestSpecKeyTellsWhatIsGivenApart(t *testing.T) {
	var keys specKeys
	f, g := &sg.Func{ID: "f"}, &sg.Func{ID: "g"}
	given := []struct {
		fn     *sg.Func
		seeds  []funcSeed
		consts []constSeed
		passed []branchSeed
		live   []bool
	}{
		{fn: f},
		{fn: g},
		{fn: f, seeds: []funcSeed{{0, "", "a"}}},
		{fn: f, seeds: []funcSeed{{1, "", "a"}}},
		{fn: f, seeds: []funcSeed{{0, "a", ""}}},
		{fn: f, seeds: []funcSeed{{0, "", "b"}}},
		{fn: f, seeds: []funcSeed{{0, "", "a"}, {0, "", "a"}}},
		{fn: f, consts: []constSeed{{0, ""}}},
		{fn: f, consts: []constSeed{{0, "a"}}},
		{fn: f, passed: []branchSeed{{0, ir.ArgFact{Const: constant.MakeString("a")}}}},
		{fn: f, passed: []branchSeed{{0, ir.ArgFact{Const: constant.MakeString("b")}}}},
		{fn: f, passed: []branchSeed{{1, ir.ArgFact{Const: constant.MakeString("a")}}}},
		{fn: f, passed: []branchSeed{{0, ir.ArgFact{Const: constant.MakeString("a")}}, {1, ir.ArgFact{Const: constant.MakeString("a")}}}},
		{fn: f, passed: []branchSeed{{0, ir.ArgFact{}}}},
		{fn: f, live: []bool{true, false, true}},
		{fn: f, live: []bool{true, true, false}},
		{fn: f, seeds: []funcSeed{{0, "", "a"}}, consts: []constSeed{{0, "a"}}},
	}
	seen := map[string]int{}
	for i, v := range given {
		k := keys.key(v.fn, v.seeds, v.consts, v.passed, v.live, nil, 0)
		if j, ok := seen[k]; ok {
			t.Errorf("the same key for %d and %d", j, i)
		}
		seen[k] = i
	}
}
