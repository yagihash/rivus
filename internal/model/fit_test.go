package model

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

type fakeGoProgram struct {
	fakeResolver
	pkgs []*types.Package
}

func (p fakeGoProgram) PackagePaths() []string {
	var out []string
	for _, pkg := range p.pkgs {
		out = append(out, pkg.Path())
	}
	return out
}

func (p fakeGoProgram) TypesPackages() []*types.Package { return p.pkgs }
func (p fakeGoProgram) CallsFunction(string) bool       { return false }

// fitProgram is a program that has major 2 of x.org/m: a generic Box that implements Doer, used with int.
func fitProgram(t *testing.T) (*ir.Program, fakeGoProgram) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "m.go",
		"package m\ntype Doer interface{ Do(string) string }\ntype Box[T any] struct{}\nfunc (*Box[T]) Do(string) string { return \"\" }\nfunc (*Box[T]) Get(string) string { return \"\" }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("x.org/m/v2", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	code := &ir.Program{Instances: []string{"(*x.org/m/v2.Box[int]).Do", "(*x.org/m/v2.Box[int]).Get"}}
	return code, fakeGoProgram{fakeResolver{"(x.org/m/v2.Doer).Do": {"(*x.org/m/v2.Box).Do"}}, []*types.Package{pkg}}
}

// The steps of Fit read the rows that the ones before them made: Do is reached through an interface, Get is named by any
// major of its module.
func TestFitOrder(t *testing.T) {
	code, prog := fitProgram(t)
	const iface, major = "(x.org/m/v2.Doer).Do", "(*x.org/m/v*.Box).Get"
	r := Merge(&RuleSet{
		Sinks: []Sink{{Symbol: iface, Match: MatchImplementations, Category: "out"}, {Symbol: major, Category: "out"}},
		// both methods take a string: these rows are for another signature
		Sanitizers: []Sanitizer{
			{Symbol: iface, Match: MatchImplementations, Signature: "func(int) string"},
			{Symbol: major, Signature: "func(int) string"},
		},
	})
	r.ReadUnmodeled()
	expansions, err := r.Fit(code, prog, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(expansions) != 2 {
		t.Errorf("expansions = %+v", expansions)
	}
	for _, sym := range []string{
		"(*x.org/m/v2.Box).Do", "(*x.org/m/v2.Box[int]).Do", "(*x.org/m/v2.Box).Get", "(*x.org/m/v2.Box[int]).Get",
	} {
		if len(r.Sinks[sym]) != 1 {
			t.Errorf("%s: sinks = %+v", sym, r.Sinks[sym])
		}
		if len(r.Sanitizers[sym]) != 0 {
			t.Errorf("%s: sanitizers = %+v", sym, r.Sanitizers[sym])
		}
	}
}

// The rows that Fit makes are renamed like the rows of the sets.
func TestFitRenamesTheRowsItMade(t *testing.T) {
	code, prog := fitProgram(t)
	code.TypeAliases = []ir.TypeAlias{{Name: "(*x.org/m/v2.Box).Do", Target: "web::do"}}
	r := Merge(&RuleSet{Sinks: []Sink{{Symbol: "(x.org/m/v2.Doer).Do", Match: MatchImplementations, Category: "out"}}})
	if _, err := r.Fit(code, prog, 0); err != nil {
		t.Fatal(err)
	}
	if len(r.Sinks["web::do"]) != 1 {
		t.Errorf("sinks = %+v", r.Sinks)
	}
}

// Rows that disagree under one name are refused. Rows that only the renaming gives one name are not: in a program of Go and
// another language, the aliases of the other must not stop a run that the other alone does not stop.
func TestFitValidatesBeforeTheRenaming(t *testing.T) {
	row := func(symbol, from string) Propagator {
		return Propagator{Symbol: symbol, Flows: []Flow{{From: from, To: "result", Alias: true}}}
	}
	aliases := &ir.Program{TypeAliases: []ir.TypeAlias{{Name: "web::f", Target: "web::inner::f"}}}
	one := Merge(&RuleSet{Propagators: []Propagator{row("web::f", "arg0"), row("web::f", "arg1")}})
	if _, err := one.Fit(aliases, fakeGoProgram{}, 0); err == nil {
		t.Error("one name with two alias arguments is accepted")
	}
	two := Merge(&RuleSet{Propagators: []Propagator{row("web::f", "arg0"), row("web::inner::f", "arg1")}})
	if _, err := two.Fit(aliases, fakeGoProgram{}, 0); err != nil {
		t.Errorf("two names that an alias makes one: %v", err)
	}
	if got := two.Propagators["web::inner::f"]; len(got) != 2 {
		t.Errorf("renamed rows: %+v", got)
	}
}

// A program that is not Go has its rows renamed, and none made for majors or implementations.
func TestFitWithoutGoProgram(t *testing.T) {
	r := Merge(&RuleSet{Sinks: []Sink{
		{Symbol: "web::Query::get", Category: "out"},
		{Symbol: "(x.org/m/v*.Doer).Do", Match: MatchImplementations, Category: "out"},
	}})
	code := &ir.Program{TypeAliases: []ir.TypeAlias{{Name: "web::Query", Target: "web::query::Query"}}}
	expansions, err := r.Fit(code, nil, 0)
	if err != nil || len(expansions) != 0 {
		t.Fatalf("expansions = %+v, err = %v", expansions, err)
	}
	var got []string
	for k := range r.Sinks {
		got = append(got, k)
	}
	slices.Sort(got)
	if want := []string{"(x.org/m/v*.Doer).Do", "web::query::Query::get"}; !slices.Equal(got, want) {
		t.Errorf("sinks = %v, want %v", got, want)
	}
}
