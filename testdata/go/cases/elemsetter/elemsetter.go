// Package elemsetter: a setter appends a struct that holds an interface value to a slice of its receiver, and a write through
// a method of the value that the caller reads back out of the slice reaches what was appended. Which element it is is not told.
package elemsetter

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
	v     string
}

func (d *dir) add(name string, n node) { d.ents = append(d.ents, ent{name, n}) }
func (d *dir) put(e ent)               { d.ents = append(d.ents, e) }
func (d *dir) putAll(es []ent)         { d.ents = append(d.ents, es...) }
func (d *dir) open(i int) node         { return d.ents[i].node }

// addV appends and returns its receiver: the result is still the receiver, so an overwrite through either counts.
func (d *dir) addV(n node, v string) *dir {
	d.v = v
	d.ents = append(d.ents, ent{"a", n})
	return d
}

func Add() {
	d := &dir{}
	n := newFile()
	d.add("a", n)
	d.open(0).meta().set("k", lib.Source()) // @source(add)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(add)
}

func AddVariable() {
	d := &dir{}
	n := newFile()
	d.add("a", n)
	d.open(0).meta().set("k", lib.Source()) // @source(addvariable)
	lib.Sink(n.mt.m["k"])                   // @sink(addvariable)
}

func AddRange() {
	d := &dir{}
	n := newFile()
	d.add("a", n)
	for _, e := range d.ents {
		e.node.meta().set("k", lib.Source()) // @source(addrange)
	}
	lib.Sink(n.mt.m["k"]) // @sink(addrange)
}

func Put() {
	d := &dir{}
	n := newFile()
	d.put(ent{"a", n})
	d.open(0).meta().set("k", lib.Source()) // @source(put)
	lib.Sink(n.mt.m["k"])                   // @sink(put)
}

func PutVariable() {
	d := &dir{}
	n := newFile()
	e := ent{"a", n}
	d.put(e)
	d.open(0).meta().set("k", lib.Source()) // @source(putvariable)
	lib.Sink(n.mt.m["k"])                   // @sink(putvariable)
}

func PutAll() {
	d := &dir{}
	n := newFile()
	es := []ent{{"a", n}}
	d.putAll(es)
	d.open(0).meta().set("k", lib.Source()) // @source(putall)
	lib.Sink(n.mt.m["k"])                   // @sink(putall)
}

func OtherDir() {
	d, e := &dir{}, &dir{}
	n, n2 := newFile(), newFile()
	d.add("a", n)
	e.add("a", n2)
	d.open(0).meta().set("k", lib.Source()) // @source(otherdir)
	lib.Sink(n2.mt.m["k"])                  // @sink(none)
}

func OtherField() {
	d := &dir{}
	n, n2 := newFile(), newFile()
	d.add("a", n)
	d.other = append(d.other, ent{"a", n2})
	d.open(0).meta().set("k", lib.Source()) // @source(otherfield)
	lib.Sink(n2.mt.m["k"])                  // @sink(none)
}

func AtConstant() {
	d := &dir{}
	n := newFile()
	d.put(ent{"a", n})
	d.ents[0].node.meta().set("k", lib.Source()) // @source(atconstant)
	lib.Sink(n.mt.m["k"])                        // @sink(atconstant)
}

func AtConstantCopy() {
	d := &dir{}
	n := newFile()
	d.add("a", n)
	e := d.ents[0]
	e.node.meta().set("k", lib.Source()) // @source(atconstantcopy)
	lib.Sink(n.mt.m["k"])                // @sink(atconstantcopy)
}

func Returned() {
	d := &dir{}
	r := d.addV(newFile(), lib.Source()) // @source(returned)
	lib.Sink(r.v)                        // @sink(returned)
}

func Chained() {
	d := &dir{}
	d.addV(newFile(), lib.Source()).addV(newFile(), "x") // @source(chained)
	lib.Sink(d.v)                                        // @sink(none)
}

func OverwrittenByResult() {
	d := &dir{}
	r := d.addV(newFile(), lib.Source()) // @source(byresult)
	r.v = "x"
	lib.Sink(r.v) // @sink(none)
}

func OverwrittenByReceiver() {
	d := &dir{}
	r := d.addV(newFile(), lib.Source()) // @source(byreceiver)
	d.v = "x"
	lib.Sink(r.v) // @sink(none)
}
