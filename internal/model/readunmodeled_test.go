package model

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/yagihash/rivus/internal/sigcheck"
)

// The marks of a set (read_impls, self_first) are of its rows: a row that is taken out for another signature takes its
// marks with it, also when the function keeps a row of another set.
func TestDropMismatchedMarks(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", "package p\nfunc F(string) string { return \"\" }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("x/p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const sym, right, wrong = "x/p.F", "func(string) string", "func(int) string"
	row := func(signature string) []Propagator {
		return []Propagator{{Symbol: sym, Signature: signature, Pure: true}}
	}
	for _, tc := range []struct {
		name                 string
		sets                 []*RuleSet
		readImpls, selfFirst bool
	}{
		{"the marked row is taken out", []*RuleSet{
			{ReadImpls: true, SelfFirst: true, Propagators: row(wrong)}, {Propagators: row(right)},
		}, false, false},
		{"the marked row stays", []*RuleSet{
			{ReadImpls: true, SelfFirst: true, Propagators: row(right)}, {Propagators: row(wrong)},
		}, true, true},
		{"each mark goes with its own row", []*RuleSet{
			{ReadImpls: true, Propagators: row(wrong)}, {SelfFirst: true, Propagators: row(right)},
		}, false, true},
		{"a mark that both rows give stays", []*RuleSet{
			{ReadImpls: true, Propagators: row(wrong)}, {ReadImpls: true, Propagators: row("")},
		}, true, false},
		{"no row stays", []*RuleSet{
			{ReadImpls: true, SelfFirst: true, Propagators: row(wrong)},
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Merge(tc.sets...)
			ix := sigcheck.NewIndex([]*types.Package{pkg})
			// a second call finds nothing more to take out
			for range 2 {
				r.DropMismatched(ix)
				if r.ReadImpls[sym] != tc.readImpls || r.SelfFirst[sym] != tc.selfFirst {
					t.Errorf("read_impls %v, self_first %v; want %v, %v",
						r.ReadImpls[sym], r.SelfFirst[sym], tc.readImpls, tc.selfFirst)
				}
			}
		})
	}
}

// The rows that are made for a major of a module keep the marks of their set.
func TestDropMismatchedMarksOfMajor(t *testing.T) {
	pkg := types.NewPackage("x/p/v2", "p")
	str := types.NewTuple(types.NewVar(token.NoPos, pkg, "", types.Typ[types.String]))
	pkg.Scope().Insert(types.NewFunc(token.NoPos, pkg, "F", types.NewSignatureType(nil, nil, nil, str, str, false)))
	row := func(signature string) []Propagator {
		return []Propagator{{Symbol: "x/p/v*.F", Signature: signature, Pure: true}}
	}
	r := Merge(
		&RuleSet{ReadImpls: true, Propagators: row("func(string) string")},
		&RuleSet{SelfFirst: true, Propagators: row("func(int) string")},
	)
	r.ExpandMajors([]string{"x/p/v2"})
	r.DropMismatched(sigcheck.NewIndex([]*types.Package{pkg}))
	const sym = "x/p/v2.F"
	if !r.ReadImpls[sym] || r.SelfFirst[sym] {
		t.Errorf("read_impls %v, self_first %v; want true, false", r.ReadImpls[sym], r.SelfFirst[sym])
	}
}

// A function is marked as one with calls while a row of calls stays.
func TestDropMismatchedCalls(t *testing.T) {
	pkg := types.NewPackage("x/p", "p")
	pkg.Scope().Insert(types.NewFunc(token.NoPos, pkg, "F", types.NewSignatureType(nil, nil, nil, nil, nil, false)))
	const sym = "x/p.F"
	for _, kept := range []bool{false, true} {
		calls := Propagator{Symbol: sym, Signature: "func(int)", Calls: []CallRow{{}}}
		if kept {
			calls.Signature = "func()"
		}
		r := Merge(&RuleSet{Propagators: []Propagator{calls, {Symbol: sym, Signature: "func(string)", Pure: true}, {Symbol: sym, Pure: true}}})
		r.DropMismatched(sigcheck.NewIndex([]*types.Package{pkg}))
		if r.Calls[sym] != kept {
			t.Errorf("row of calls kept %v: Calls %v", kept, r.Calls[sym])
		}
	}
}
