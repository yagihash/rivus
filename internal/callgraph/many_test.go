package callgraph

import (
	"fmt"
	"strings"
)

// manyShapes returns a program whose calls of one signature, and of one method
// of an interface, have n candidates each: the calls whose arguments, results
// and callees the copy of VTA handles apart from upstream. The candidates take
// values, pointers, pointers to interfaces and to functions, function values
// and interfaces, hand them back through references and results, and are
// variadic or generic.
func manyShapes(n int) string {
	var b strings.Builder
	b.WriteString(`package many

type S interface{ Str() string }
type T struct{ v string }

func (t T) Str() string { return t.v }

type H interface {
	Do(v S, p *S, f func() S, g *func() S, more ...S) (S, func() S)
}

type N func(string) string
type K interface{ Name(s S) S }

func (n N) Name(s S) S { n("x"); return s }

func echo(s string) string { return s }

var sink S
var fsink func() S

`)
	for i := range n {
		fmt.Fprintf(&b, `type V%[1]d struct{ T }
type H%[1]d struct{}

func (H%[1]d) Do(v S, p *S, f func() S, g *func() S, more ...S) (S, func() S) {
	if p != nil {
		*p = V%[1]d{}
	}
	if g != nil {
		*g = own%[1]d
	}
	for _, m := range more {
		sink = m
	}
	return f(), own%[1]d
}

func own%[1]d() S { return V%[1]d{} }

func take%[1]d(v S, p *S, f func() S, g *func() S, more ...S) (S, func() S) {
	sink = v
	fsink = f
	if p != nil {
		sink = *p
		*p = V%[1]d{}
	}
	if g != nil {
		fsink = *g
		*g = own%[1]d
	}
	return v, f
}

func one%[1]d(x *T, q **S) *T { return x }

func gen%[1]d[E S](e E) E { return e }

type K%[1]d struct{}

func (K%[1]d) Name(s S) S { return V%[1]d{} }

`, i)
	}
	b.WriteString("var takes = []func(S, *S, func() S, *func() S, ...S) (S, func() S){\n")
	for i := range n {
		fmt.Fprintf(&b, "\ttake%d,\n", i)
	}
	b.WriteString("}\n\nvar ones = []func(*T, **S) *T{\n")
	for i := range n {
		fmt.Fprintf(&b, "\tone%d,\n", i)
	}
	b.WriteString("}\n\nvar gens = []func(T) T{\n")
	for i := range n {
		fmt.Fprintf(&b, "\tgen%d[T],\n", i)
	}
	b.WriteString("}\n\nvar hs = []H{\n")
	for i := range n {
		fmt.Fprintf(&b, "\tH%d{},\n", i)
	}
	b.WriteString("}\n\nvar ks = []K{N(echo),\n")
	for i := range n {
		fmt.Fprintf(&b, "\tK%d{},\n", i)
	}
	b.WriteString("}\n")
	// a few callers, each with a value of its own, so that what they give
	// and get back can be told apart from the candidates
	for i := range 3 {
		fmt.Fprintf(&b, `
type A%[1]d struct{ T }

func Call%[1]d(i int) {
	var s S = A%[1]d{}
	var t T
	p := &s
	f := own%[1]d
	g := &f
	r, rf := takes[i](s, p, f, g, s, s)
	r.Str()
	rf().Str()
	(*p).Str()
	(*g)().Str()
	x := ones[i](&t, &p)
	x.Str()
	(*p).Str()
	gens[i](t).Str()
	hr, hf := hs[i].Do(s, p, f, g, s)
	hr.Str()
	hf().Str()
	(*p).Str()
	go hs[i].Do(s, p, f, g)
	defer takes[i](s, p, f, g)
	ks[i].Name(s).Str()
	sink.Str()
	fsink().Str()
}
`, i)
	}
	return b.String()
}
