// Package elemifaceimpls: what a method called through an interface with several implementations returns is what any of
// them returns.
package elemifaceimpls

import "example.com/cases/lib"

type meta struct{ m map[string]string }

func (x *meta) set(k, v string) { x.m[k] = v }

func fresh() *meta { return &meta{map[string]string{}} }

type node interface{ meta() *meta }

type file struct{ mt *meta }

func (f *file) meta() *meta { return f.mt }

type mem struct{ mt *meta }

func (m *mem) meta() *meta { return m.mt }

type ent struct{ node node }

type dir struct{ ents []ent }

func (d *dir) open(i int) node { return d.ents[i].node }

func newDir() *dir { return &dir{[]ent{{&file{fresh()}}, {&mem{fresh()}}}} }

func Two() {
	d := &dir{[]ent{{&file{fresh()}}, {&mem{fresh()}}}}
	e := &dir{[]ent{{&file{fresh()}}, {&mem{fresh()}}}}
	d.open(0).meta().set("k", lib.Source()) // @source(two)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(two)
	lib.Sink(e.open(0).meta().m["k"])       // @sink(none)
}

// Three implementations, one in a plain field.
type three interface{ data() *meta }

type a3 struct{ x *meta }

func (a *a3) data() *meta { return a.x }

type b3 struct{ y *meta }

func (b *b3) data() *meta { return b.y }

type c3 struct{ z *meta }

func (c *c3) data() *meta { return c.z }

type hold struct{ n three }

func Three(i int) {
	var n, m three = &a3{fresh()}, &a3{fresh()}
	if i == 1 {
		n, m = &b3{fresh()}, &b3{fresh()}
	}
	if i == 2 {
		n, m = &c3{fresh()}, &c3{fresh()}
	}
	h, o := &hold{n}, &hold{m}
	h.n.data().set("k", lib.Source()) // @source(three)
	lib.Sink(h.n.data().m["k"])       // @sink(three)
	lib.Sink(o.n.data().m["k"])       // @sink(none)
}

// Only one implementation returns its field; the other makes a new object.
type maker interface{ got() *meta }

type keeps struct{ mt *meta }

func (k *keeps) got() *meta { return k.mt }

type makes struct{ mt *meta }

func (*makes) got() *meta { return fresh() }

func OneKeeps(c bool) {
	k := &keeps{fresh()}
	var n maker = k
	if c {
		n = &makes{fresh()}
	}
	n.got().set("k", lib.Source()) // @source(onekeeps)
	lib.Sink(k.mt.m["k"])          // @sink(onekeeps)
}

// Every implementation makes a new object.
type newer interface{ newMeta() *meta }

type n1 struct{ mt *meta }

func (*n1) newMeta() *meta { return fresh() }

type n2 struct{ mt *meta }

func (*n2) newMeta() *meta { return fresh() }

func AllNew(c bool) {
	a, b := &n1{fresh()}, &n2{fresh()}
	var n newer = a
	if c {
		n = b
	}
	n.newMeta().set("k", lib.Source()) // @source(allnew)
	lib.Sink(a.mt.m["k"])              // @sink(none)
	lib.Sink(b.mt.m["k"])              // @sink(none)
}

// A method with several implementations returns an interface value held in an element.
type tree interface{ child() node }

type wide struct{ kids []node }

func (w *wide) child() node { return w.kids[0] }

type deep struct{ more []node }

func (p *deep) child() node { return p.more[1] }

func Child(c bool) {
	// only wide holds a node: deep, which comes first of the implementations, holds none
	var t, u tree = &wide{[]node{&file{fresh()}}}, &wide{[]node{&file{fresh()}}}
	if c {
		t, u = &deep{}, &deep{}
	}
	t.child().meta().set("k", lib.Source()) // @source(child)
	lib.Sink(t.child().meta().m["k"])       // @sink(child)
	lib.Sink(u.child().meta().m["k"])       // @sink(none)
}

// The implementation that returns its field comes after the one that makes a new object.
type later interface{ last() *meta }

type aMakes struct{ mt *meta }

func (*aMakes) last() *meta { return fresh() }

type zKeeps struct{ mt *meta }

func (k *zKeeps) last() *meta { return k.mt }

func SecondKeeps(c bool) {
	k := &zKeeps{fresh()}
	var n later = k
	if c {
		n = &aMakes{fresh()}
	}
	n.last().set("k", lib.Source()) // @source(second)
	lib.Sink(k.mt.m["k"])           // @sink(second)
}

// One implementation returns what it is given and the other an object that holds a value of its own: the result is not
// taken to be nothing but the argument.
type picker interface{ pick(*meta) *meta }

type echo struct{}

func (echo) pick(m *meta) *meta { return m }

type own struct{}

func (own) pick(*meta) *meta { return &meta{map[string]string{"k": lib.Source()}} } // @source(own)

func Pick(c bool) {
	var p picker = echo{}
	if c {
		p = own{}
	}
	lib.Sink(p.pick(fresh()).m["k"]) // @sink(own)
}

// A function whose only call with a callee to ask is the one of several implementations.
type bare interface{ held() *meta }

type h1 struct{ mt *meta }

func (h *h1) held() *meta { return h.mt }

type h2 struct{ mt *meta }

func (h *h2) held() *meta { return h.mt }

// put has no call of one function: what it writes through is known only from the implementations.
func put(b bare, v string) { b.held().m["k"] = v }

func Bare() {
	h := &h1{&meta{map[string]string{}}}
	var b bare = h
	put(b, lib.Source())  // @source(bare)
	lib.Sink(h.mt.m["k"]) // @sink(bare)
}
