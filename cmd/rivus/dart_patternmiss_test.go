package main

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A Dart pattern that may fail to match has a path for the failure (extractor/dart/lib/patterns.dart): testdata/dart/cases/patternmiss.
// A function that ends in F has a finding, one that ends in C has none.
func TestDartPatternMiss(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "patternmiss")
	src := fx.read(t, "patternmiss.dart")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1) {
		cases++
		if want := m[1][len(m[1])-1] == 'F'; seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 25 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
	// A finding does not tell whether the code of the right side of an `||` is reached (an unreached block is analysed
	// too), so the stream is read: in the last case of an exhaustive switch the left side still fails into the right one,
	// which calls the getter.
	prog, err := ir.Read(bytes.NewReader(fx.stream))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(prog.Funcs, func(f *ir.Func) bool { return strings.HasSuffix(string(f.ID), "#lastOrF") })
	if i < 0 {
		t.Fatal("no function lastOrF in the stream")
	}
	f := prog.Funcs[i]
	reached := map[ir.BlockID]bool{}
	calls := false
	for work := []ir.BlockID{0}; len(work) > 0; {
		b := &f.Blocks[work[len(work)-1]]
		work = work[:len(work)-1]
		if reached[b.ID] {
			continue
		}
		reached[b.ID] = true
		for _, in := range b.Instrs {
			calls = calls || in.Callee != nil && strings.HasSuffix(string(in.Callee.Func), "#Square.boom")
		}
		for _, e := range b.Succs {
			work = append(work, e.To)
		}
	}
	if !calls {
		t.Error("lastOrF: the right side of `||` is not reached from the entry")
	}
}
