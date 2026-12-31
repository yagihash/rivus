// Package elemappend: a struct that holds an interface value is appended to a slice, and a write through a method of the
// value that is read back out of the slice reaches what was appended. Which element it is is not told.
package elemappend

import "example.com/cases/lib"

type meta struct{ m map[string]string }

func (x *meta) set(k, v string) { x.m[k] = v }

type node interface{ meta() *meta }

type file struct{ mt *meta }

func (f *file) meta() *meta { return f.mt }

func newFile() *file { return &file{&meta{map[string]string{}}} }

type ent struct {
	name string
	node node
}

type dir struct {
	ents  []ent
	other []ent
}

func (d *dir) open(i int) node { return d.ents[i].node }

func One() {
	d := &dir{}
	d.ents = append(d.ents, ent{"a", newFile()})
	d.open(0).meta().set("k", lib.Source()) // @source(one)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(one)
}

func Two() {
	d := &dir{}
	n, n2 := newFile(), newFile()
	d.ents = append(d.ents, ent{"a", n})
	d.ents = append(d.ents, ent{"b", n2})
	d.open(0).meta().set("k", lib.Source()) // @source(two)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(two)
}

func Variable() {
	d := &dir{}
	n := newFile()
	d.ents = append(d.ents, ent{"a", n})
	d.open(0).meta().set("k", lib.Source()) // @source(variable)
	lib.Sink(n.mt.m["k"])                   // @sink(variable)
}

func Spread() {
	d := &dir{}
	es := []ent{{"a", newFile()}}
	d.ents = append(d.ents, es...)
	d.open(0).meta().set("k", lib.Source()) // @source(spread)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(spread)
}

func OtherField() {
	d := &dir{}
	d.ents = append(d.ents, ent{"a", newFile()})
	d.other = append(d.other, ent{"a", newFile()})
	d.open(0).meta().set("k", lib.Source()) // @source(otherfield)
	lib.Sink(d.other[0].node.meta().m["k"]) // @sink(none)
}

func OtherDir() {
	d, e := &dir{}, &dir{}
	d.ents = append(d.ents, ent{"a", newFile()})
	e.ents = append(e.ents, ent{"a", newFile()})
	d.open(0).meta().set("k", lib.Source()) // @source(otherdir)
	lib.Sink(e.open(0).meta().m["k"])       // @sink(none)
}

type pent struct{ f *file }

func PtrField() {
	var xs []pent
	f := newFile()
	xs = append(xs, pent{f})
	xs[0].f.mt.set("k", lib.Source()) // @source(ptrfield)
	lib.Sink(f.mt.m["k"])             // @sink(ptrfield)
}

func LocalVar() {
	d := &dir{}
	e := ent{"a", newFile()}
	d.ents = append(d.ents, e)
	d.open(0).meta().set("k", lib.Source()) // @source(localvar)
	lib.Sink(e.node.meta().m["k"])          // @sink(localvar)
}

func Loop() {
	d := &dir{}
	for range 3 {
		d.ents = append(d.ents, ent{"a", newFile()})
		d.ents = append(d.ents, d.ents...)
	}
	d.open(0).meta().set("k", lib.Source()) // @source(loop)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(loop)
}

type leaf struct{ v string }

type inner struct{ a *leaf }

type outer struct{ in inner }

func NestedLiteral() {
	x := &leaf{}
	var ws []outer
	ws = append(ws, outer{inner{a: x}})
	ws[0].in.a.v = lib.Source() // @source(nestedliteral)
	lib.Sink(x.v)               // @sink(nestedliteral)
}

func NestedVariable() {
	x := &leaf{}
	var ws []outer
	w := outer{inner{a: x}}
	ws = append(ws, w)
	ws[0].in.a.v = lib.Source() // @source(nestedvariable)
	lib.Sink(x.v)               // @sink(nestedvariable)
}

func InnerVariable() {
	x := &leaf{}
	var ws []outer
	t := inner{a: x}
	ws = append(ws, outer{in: t})
	ws[0].in.a.v = lib.Source() // @source(innervariable)
	lib.Sink(x.v)               // @sink(innervariable)
}

func FieldOfVariable() {
	x := &leaf{}
	var ts []inner
	w := outer{inner{a: x}}
	ts = append(ts, w.in)
	ts[0].a.v = lib.Source() // @source(fieldofvariable)
	lib.Sink(x.v)            // @sink(fieldofvariable)
}

func fieldOfParam(w outer) {
	var ts []inner
	ts = append(ts, w.in)
	ts[0].a.v = lib.Source() // @source(fieldofparam)
	lib.Sink(w.in.a.v)       // @sink(fieldofparam)
}

func ofParam(t inner) {
	var ts []inner
	ts = append(ts, t)
	ts[0].a.v = lib.Source() // @source(ofparam)
	lib.Sink(t.a.v)          // @sink(ofparam)
}
