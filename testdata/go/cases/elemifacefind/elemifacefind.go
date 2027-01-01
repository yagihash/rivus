// Package elemifacefind: a callee looks for an element of its parameter and returns a field of its copy of it, an
// interface value. A method of the value writes to what the element holds; a field of the copy is not the element's.
package elemifacefind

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
	ents []ent
	ptrs []*ent
	byN  map[string]ent
}

func (d *dir) find(name string) node {
	for _, e := range d.ents {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

func (d *dir) findIdx(name string) node {
	for i := range d.ents {
		if d.ents[i].name == name {
			return d.ents[i].node
		}
	}
	return nil
}

func (d *dir) findPtr(name string) node {
	for _, e := range d.ptrs {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

func (d *dir) findMap(name string) node {
	for _, e := range d.byN {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

func Range() {
	d := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.find("a").meta().set("k", lib.Source()) // @source(range)
	lib.Sink(d.find("a").meta().m["k"])       // @sink(range)
}

func Index() {
	d := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.findIdx("a").meta().set("k", lib.Source()) // @source(index)
	lib.Sink(d.findIdx("a").meta().m["k"])       // @sink(index)
}

func Pointer() {
	d := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.findPtr("a").meta().set("k", lib.Source()) // @source(pointer)
	lib.Sink(d.findPtr("a").meta().m["k"])       // @sink(pointer)
}

func Map() {
	d := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.findMap("a").meta().set("k", lib.Source()) // @source(map)
	lib.Sink(d.findMap("a").meta().m["k"])       // @sink(map)
}

func Field() {
	d := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.find("a").meta().set("k", lib.Source()) // @source(field)
	lib.Sink(d.ents[0].node.meta().m["k"])    // @sink(field)
	lib.Sink(d.ptrs[0].node.meta().m["k"])    // @sink(none)
}

func OtherDir() {
	d, e := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}, &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}
	d.find("a").meta().set("k", lib.Source()) // @source(otherdir)
	lib.Sink(e.find("a").meta().m["k"])       // @sink(none)
}

// reset writes to the field of its copy of each element, which is not the element's field.
func (d *dir) reset(n node) {
	for _, e := range d.ents {
		e.node = n
	}
}

// What is written to a field of the copy is not written to the element.
func Copy() {
	d, f := &dir{ents: []ent{{"a", newFile()}}, ptrs: []*ent{{"a", newFile()}}, byN: map[string]ent{"a": {"a", newFile()}}}, newFile()
	d.reset(f)
	f.meta().set("k", lib.Source())        // @source(copy)
	lib.Sink(d.ents[0].node.meta().m["k"]) // @sink(none)
	lib.Sink(d.find("a").meta().m["k"])    // @sink(none)
}

type mount struct {
	p string
	d *dir
}

type table struct{ ms []mount }

func (t *table) mountAt(p string) *mount {
	for i := range t.ms {
		if t.ms[i].p == p {
			return &t.ms[i]
		}
	}
	return nil
}

// A method of the interface value is reached through the address of an element that another function returned.
func ElementAddress() {
	d := &dir{ents: []ent{{"a", newFile()}}}
	other := &dir{ents: []ent{{"a", newFile()}}}
	t := &table{[]mount{{"/", d}}}
	t.mountAt("/").d.findIdx("a").meta().set("k", lib.Source()) // @source(elemaddr)
	lib.Sink(t.mountAt("/").d.findIdx("a").meta().m["k"])       // @sink(elemaddr)
	lib.Sink(d.findIdx("a").meta().m["k"])                      // @sink(elemaddr)
	lib.Sink(other.findIdx("a").meta().m["k"])                  // @sink(none)
}
