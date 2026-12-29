package sigcheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

// A function whose type cannot be held against the row's is not said to have another one, and a method of an alias is
// found by the name of the alias.
func TestJudge(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", `package p
type T struct{}
func (T) M(int) {}
type A = T
type Box[V any] struct{}
func (*Box[V]) Load(string, V) {}
type Alias[V any] = Box[V]
type Swapped[V any] = Box[[]V]
func G[V any](V) {}
func Broken(Missing) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Error: func(error) {}}
	pkg, _ := conf.Check("x/p", fset, []*ast.File{f}, nil)
	ix := NewIndex([]*types.Package{pkg})
	for _, c := range []struct {
		symbol, signature string
		result            Result
		reason            string
	}{
		{"(x/p.A).M", "func(int)", Match, ""},
		{"(x/p.A).M", "func(string)", Mismatch, ""},
		{"(*x/p.Alias[string]).Load", "func(string, string)", Match, ""},
		{"(*x/p.Alias[string]).Load", "func(string, int)", Mismatch, ""},
		{"(*x/p.Swapped[int]).Load", "func(string, []int)", Match, ""},
		{"(*x/p.Alias[x/q.Unknown]).Load", "func(string, string)", Undecided, TypeArguments},
		{"(*x/p.Alias[string, int]).Load", "func(string, string)", Undecided, TypeArguments},
		{"x/p.G[int]", "func(int)", Match, ""},
		{"x/p.G[x/q.Unknown]", "func(int)", Undecided, TypeArguments},
		{"x/p.Broken", "func(string)", Undecided, TypeErrors},
		{"x/p.None", "func()", NotFound, ""},
	} {
		if r, why := ix.Judge(c.symbol, c.signature); r != c.result || why != c.reason {
			t.Errorf("%s %s: %v %q, want %v %q", c.symbol, c.signature, r, why, c.result, c.reason)
		}
	}
	if got := ix.Types("(x/p.A).M"); !slices.Equal(got, []string{"func(int)"}) {
		t.Errorf("types %v", got)
	}
}
