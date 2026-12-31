// Package elemiface: a method of an interface value that a callee returns out of an element of its parameter writes to
// what the element holds. Which element it is is not told.
package elemiface

import "example.com/cases/lib"

type meta struct{ m map[string]string }

func (x *meta) set(k, v string) { x.m[k] = v }

type node interface{ meta() *meta }

type file struct{ mt *meta }

func (f *file) meta() *meta { return f.mt }

type ent struct{ node node }

type dir struct {
	ents  []ent
	other []ent
}

func (d *dir) open(i int) node { return d.ents[i].node }

func Two() {
	d := &dir{ents: []ent{{&file{&meta{map[string]string{}}}}, {&file{&meta{map[string]string{}}}}}, other: []ent{{&file{&meta{map[string]string{}}}}}}
	d.open(0).meta().set("k", lib.Source()) // @source(two)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(two)
}

func Parens() {
	d := &dir{ents: []ent{{&file{&meta{map[string]string{}}}}, {&file{&meta{map[string]string{}}}}}, other: []ent{{&file{&meta{map[string]string{}}}}}}
	((d.open(0)).meta()).set("k", lib.Source()) // @source(parens)
	lib.Sink(((d.open(0)).meta()).m["k"])       // @sink(parens)
}

func Field() {
	d := &dir{ents: []ent{{&file{&meta{map[string]string{}}}}, {&file{&meta{map[string]string{}}}}}, other: []ent{{&file{&meta{map[string]string{}}}}}}
	d.open(0).meta().set("k", lib.Source()) // @source(field)
	lib.Sink(d.ents[0].node.meta().m["k"])  // @sink(field)
	lib.Sink(d.other[0].node.meta().m["k"]) // @sink(none)
}

func OtherDir() {
	d := &dir{ents: []ent{{&file{&meta{map[string]string{}}}}, {&file{&meta{map[string]string{}}}}}, other: []ent{{&file{&meta{map[string]string{}}}}}}
	e := &dir{ents: []ent{{&file{&meta{map[string]string{}}}}, {&file{&meta{map[string]string{}}}}}, other: []ent{{&file{&meta{map[string]string{}}}}}}
	d.open(0).meta().set("k", lib.Source()) // @source(otherdir)
	lib.Sink(e.open(0).meta().m["k"])       // @sink(none)
}

type setter interface{ set(v string) }

type box struct{ v string }

func (b *box) set(v string) { b.v = v }

type drop struct{ v string }

func (b *drop) set(string) {}

type reg struct {
	all  []setter
	held []*box
}

func (r *reg) get(i int) setter { return r.all[i] }

func One() {
	b := &box{}
	r := &reg{all: []setter{b}}
	r.get(0).set(lib.Source()) // @source(one)
	lib.Sink(b.v)              // @sink(one)
}

func OneRead() {
	r := &reg{all: []setter{&box{}}}
	r.get(0).set(lib.Source())  // @source(oneread)
	lib.Sink(r.get(0).(*box).v) // @sink(oneread)
}

// A second implementation in the same list, which keeps nothing.
func Mixed() {
	b, c := &box{}, &drop{}
	r := &reg{all: []setter{b, c}}
	other := &box{}
	r.get(0).set(lib.Source()) // @source(mixed)
	lib.Sink(b.v)              // @sink(mixed)
	lib.Sink(other.v)          // @sink(none)
}

type table struct{ m map[string]setter }

func (t *table) get(k string) setter { return t.m[k] }

func MapElem() {
	b := &box{}
	t := &table{map[string]setter{"a": b}}
	t.get("a").set(lib.Source()) // @source(mapelem)
	lib.Sink(b.v)                // @sink(mapelem)
}

type wider interface {
	setter
	extra()
}

type wide struct{ v string }

func (w *wide) set(v string) { w.v = v }
func (w *wide) extra()       {}

type narrow struct{ all []wider }

// The element is returned as a narrower interface, and through a second function.
func (n *narrow) get(i int) setter { return n.all[i] }

func outer(n *narrow) setter { return n.get(0) }

func TwoCalls() {
	w := &wide{}
	n := &narrow{all: []wider{w}}
	outer(n).set(lib.Source()) // @source(twocalls)
	lib.Sink(w.v)              // @sink(twocalls)
}

type holder struct{ node node }

// What a method of an interface value hands back is found wherever the value is loaded from again, a field too.
func Held() {
	h := &holder{&file{&meta{map[string]string{}}}}
	other := &holder{&file{&meta{map[string]string{}}}}
	h.node.meta().set("k", lib.Source()) // @source(held)
	lib.Sink(h.node.meta().m["k"])       // @sink(held)
	lib.Sink(other.node.meta().m["k"])   // @sink(none)
}

type rec struct{ f string }

type recSetter interface{ set(v rec) }

type recBox struct{ v rec }

func (b *recBox) set(v rec) { b.v = v }

type recs struct{ all []recSetter }

func (r *recs) get(i int) recSetter { return r.all[i] }

// Tainted below its top: the write is below each element, and the read of the other one has the note too.
func Struct() {
	b, c := &recBox{}, &recBox{}
	r := &recs{all: []recSetter{b, c}}
	r.get(0).set(rec{f: lib.Source()}) // @source(struct)
	lib.Sink(c.v.f)                    // @sink(struct)
}
