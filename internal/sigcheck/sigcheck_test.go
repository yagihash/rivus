package sigcheck

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

const depSource = `package dep

type Request struct{}
type Option func(*Request)
type Values map[string][]string

func (v Values) Get(key string) string { return "" }
`

const plusSource = `package plus

type A struct{}

func Take(a A) {}
`

const libSource = `package lib

import "example.com/dep/v2"

type Request = dep.Request

type Client struct{ inner }
type inner struct{}

func (inner) Ping() {}
func (c *Client) Do(r *Request, opts ...dep.Option) (int, error) { return 0, nil }
func (c Client) Name() string { return "" }

type Doer interface{ Do(cmd string) error }

type Box[T any] struct{}

func (b *Box[T]) Load() *T { return nil }

func Run(name string, args ...string) error { return nil }
func Map[S ~[]E, E comparable, R any](s S, f func(E) R) []R { return nil }
func Sum[N ~int | ~int64](n ...N) N { return 0 }
func Short[T ~int](T)               {}
func Long[T interface{ ~int }](T)   {}
func Shapes(a [4]byte, c <-chan rune, m map[string]any, s struct{ A, B int }, i interface{ Get(string) string }) {}
func Keys(v dep.Values) {}
func Tag(s struct{ A int "json:\"a.b\"" }) {}

var Hook = func(string) {}
`

type imports map[string]*types.Package

func (m imports) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}
	return importer.Default().Import(path)
}

func program(t *testing.T) *Index {
	t.Helper()
	pkgs := imports{}
	for _, src := range []struct{ path, code string }{{"example.com/dep/v2", depSource}, {"example.com/lib", libSource}, {"example.com/c++/plus", plusSource}} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "a.go", src.code, 0)
		if err != nil {
			t.Fatal(err)
		}
		conf := types.Config{Importer: pkgs}
		p, err := conf.Check(src.path, fset, []*ast.File{f}, nil)
		if err != nil {
			t.Fatal(err)
		}
		pkgs[src.path] = p
	}
	// only the root is given: the dependency is found through its imports
	return NewIndex([]*types.Package{pkgs["example.com/lib"], pkgs["example.com/c++/plus"]})
}

func TestCheck(t *testing.T) {
	const (
		do   = "(*example.com/lib.Client).Do"
		run  = "example.com/lib.Run"
		mapf = "example.com/lib.Map"
	)
	ix := program(t)
	for _, c := range []struct {
		name, symbol, signature string
		want                    Result
	}{
		{"name only", run, "", Match},
		{"same", run, "func(string, ...string) error", Match},
		{"names of parameters", run, "func(cmd string, rest ...string) (err error)", Match},
		{"parameter type", run, "func([]byte, ...string) error", Mismatch},
		{"parameter count", run, "func(string) error", Mismatch},
		{"result", run, "func(string, ...string)", Mismatch},
		{"slice for variadic", run, "func(string, []string) error", Mismatch},
		{"not a type", run, "string", Mismatch},

		{"generic", mapf, "func[S ~[]E, E comparable, R any](S, func(E) R) []R", Match},
		{"generic, other names", mapf, "func[A ~[]B, B comparable, C interface{}](A, func(B) C) []C", Match},
		{"generic, constraint", mapf, "func[S ~[]E, E any, R any](S, func(E) R) []R", Mismatch},
		{"generic, order", mapf, "func[S ~[]E, E comparable, R any](S, func(R) E) []R", Mismatch},
		{"generic, not generic", mapf, "func([]string, func(string) int) []int", Mismatch},
		{"union", "example.com/lib.Sum", "func[T ~int | ~int64](...T) T", Match},
		{"union, one term", "example.com/lib.Sum", "func[T ~int](...T) T", Mismatch},
		{"constraint written short, declared long", "example.com/lib.Long", "func[T ~int](T)", Match},
		{"constraint written long, declared short", "example.com/lib.Short", "func[T interface{ ~int }](T)", Match},
		{"constraint written short, declared short", "example.com/lib.Short", "func[T ~int](T)", Match},
		{"constraint written long, declared long", "example.com/lib.Long", "func[T interface{ ~int }](T)", Match},
		{"constraint, another term", "example.com/lib.Long", "func[T ~string](T)", Mismatch},
		{"constraint without the tilde", "example.com/lib.Long", "func[T int](T)", Mismatch},
		{"generic receiver", "(*example.com/lib.Box[T]).Load", "func() *T", Match},
		{"generic receiver, type", "(*example.com/lib.Box[T]).Load", "func() T", Mismatch},

		{"pointer receiver, alias", do, "func(*example.com/lib.Request, ...example.com/dep/v2.Option) (int, error)", Match},
		{"pointer receiver, aliased type", do, "func(*example.com/dep/v2.Request, ...example.com/dep/v2.Option) (int, error)", Match},
		{"other package", do, "func(*example.com/dep.Request, ...example.com/dep/v2.Option) (int, error)", Mismatch},
		{"value receiver", "(example.com/lib.Client).Name", "func() string", Match},
		{"value receiver of a dependency", "(example.com/dep/v2.Values).Get", "func(string) string", Match},
		{"value receiver, type", "(example.com/dep/v2.Values).Get", "func(int) string", Mismatch},
		{"interface method", "(example.com/lib.Doer).Do", "func(string) error", Match},
		{"other shapes", "example.com/lib.Shapes", "func([4]uint8, <-chan int32, map[string]interface{}, struct{ A int; B int }, interface{ Get(k string) string })", Match},
		{"array length", "example.com/lib.Shapes", "func([8]byte, <-chan rune, map[string]any, struct{ A, B int }, interface{ Get(string) string })", Mismatch},
		{"named map", "example.com/lib.Keys", "func(map[string][]string)", Mismatch},
		{"dot in a tag", "example.com/lib.Tag", `func(s struct{A int "json:\"a.b\""})`, Match},
		{"dot in a raw tag", "example.com/lib.Tag", "func(struct{ A int `json:\"a.b\"` })", Match},
		{"another tag", "example.com/lib.Tag", `func(struct{A int "json:\"a.c\""})`, Mismatch},
		{"plus in an import path", "example.com/c++/plus.Take", "func(a example.com/c++/plus.A)", Match},

		{"no such function", "example.com/lib.Walk", "func()", NotFound},
		{"no such package", "example.com/other.Run", "", NotFound},
		{"no such type", "(*example.com/lib.Server).Do", "", NotFound},
		{"pointer written for a value receiver", "(*example.com/lib.Client).Name", "", NotFound},
		{"value written for a pointer receiver", "(example.com/lib.Client).Do", "", NotFound},
		{"promoted method", "(*example.com/lib.Client).Ping", "", NotFound},
		{"a variable", "example.com/lib.Hook", "func(string)", NotFound},
	} {
		if got := ix.Check(c.symbol, c.signature); got != c.want {
			t.Errorf("%s: Check(%q, %q) = %v, want %v", c.name, c.symbol, c.signature, got, c.want)
		}
	}
}

// What types.TypeString prints for a function of the standard library matches that function.
func TestCheckPrintedTypes(t *testing.T) {
	if testing.Short() {
		t.Skip("loads the standard library")
	}
	loaded, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes | packages.NeedImports | packages.NeedDeps}, "std")
	if err != nil {
		t.Fatal(err)
	}
	var roots []*types.Package
	for _, p := range loaded {
		roots = append(roots, p.Types)
	}
	ix := NewIndex(roots)
	checked := 0
	check := func(f *types.Func) {
		checked++
		written := types.TypeString(f.Signature(), nil)
		if got := ix.Check(f.FullName(), written); got != Match {
			t.Errorf("Check(%q, %q) = %v", f.FullName(), written, got)
		}
	}
	for _, p := range roots {
		for _, name := range p.Scope().Names() {
			switch obj := p.Scope().Lookup(name).(type) {
			case *types.Func:
				if name != "init" && name != "_" {
					check(obj)
				}
			case *types.TypeName:
				if named, ok := obj.Type().(*types.Named); ok && !obj.IsAlias() {
					for m := range named.Methods() {
						if m.Name() != "_" {
							check(m)
						}
					}
				}
			}
		}
		if t.Failed() {
			break
		}
	}
	if checked < 1000 {
		t.Fatalf("checked %d functions", checked)
	}
	t.Logf("checked %d functions", checked)
}
