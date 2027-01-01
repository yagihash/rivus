// Package elemwrite: a method writes through what it read out of an element of its receiver (an interface value that a
// slice of structs holds), and the caller sees the write, by reading it the same way or through the value that was put in.
// Which element it is is not told.
package elemwrite

import (
	"bytes"
	"io"

	"example.com/cases/lib"
)

type meta struct{ m map[string]string }

func (x *meta) set(k, v string) { x.m[k] = v }

// node has two implementations, sole (below) one.
type node interface{ meta() *meta }

type file struct{ mt *meta }

func (f *file) meta() *meta { return f.mt }

type link struct{ mt *meta }

func (l *link) meta() *meta { return l.mt }

func newFile() *file { return &file{&meta{map[string]string{}}} }
func newLink() *link { return &link{&meta{map[string]string{}}} }

type sole interface{ own() *meta }

type only struct{ mt *meta }

func (o *only) own() *meta { return o.mt }

type ent struct {
	name string
	node node
}

type dir struct{ ents []ent }

func (d *dir) add(n node)   { d.ents = append(d.ents, ent{"a", n}) }
func (d *dir) open() node   { return d.ents[0].node }
func (d *dir) set(v string) { d.open().meta().set("k", v) }

// setHere reads the element itself, with no method in between.
func (d *dir) setHere(v string) { d.ents[0].node.meta().set("k", v) }

func Literal() {
	f := newFile()
	d := &dir{ents: []ent{{"a", f}}}
	other := &dir{ents: []ent{{"a", newFile()}}}
	d.set(lib.Source())                  // @source(literal)
	lib.Sink(d.open().meta().m["k"])     // @sink(literal)
	lib.Sink(f.mt.m["k"])                // @sink(literal)
	lib.Sink(other.open().meta().m["k"]) // @sink(none)
}

func LiteralHere() {
	d := &dir{ents: []ent{{"a", newLink()}}}
	d.setHere(lib.Source())          // @source(here)
	lib.Sink(d.open().meta().m["k"]) // @sink(here)
}

func Appended() {
	d, other := &dir{}, &dir{}
	f := newFile()
	d.add(f)
	other.add(newFile())
	d.set(lib.Source())                  // @source(appended)
	lib.Sink(d.open().meta().m["k"])     // @sink(appended)
	lib.Sink(f.mt.m["k"])                // @sink(appended)
	lib.Sink(other.open().meta().m["k"]) // @sink(none)
}

type holder struct{ d *dir }

// set only calls the method that writes.
func (h *holder) set(v string) { h.d.set(v) }

func Forwarded() {
	h := &holder{&dir{ents: []ent{{"a", newFile()}}}}
	h.set(lib.Source())                // @source(forwarded)
	lib.Sink(h.d.open().meta().m["k"]) // @sink(forwarded)
}

// The same with an interface of one implementation.

type oent struct{ node sole }

type odir struct{ ents []oent }

func (d *odir) open() sole   { return d.ents[0].node }
func (d *odir) set(v string) { d.open().own().set("k", v) }

func Sole() {
	d := &odir{ents: []oent{{&only{&meta{map[string]string{}}}}}}
	d.set(lib.Source())             // @source(sole)
	lib.Sink(d.open().own().m["k"]) // @sink(sole)
}

// A pointer field of an element, and an element that is found by its address.

type fsys struct{ root *dir }

type mount struct {
	prefix string
	fs     *fsys
}

type table struct{ ms []mount }

func (t *table) mount(p string, f *fsys) { t.ms = append(t.ms, mount{p, f}) }

func (t *table) find(p string) *mount {
	for i := range t.ms {
		if t.ms[i].prefix == p {
			return &t.ms[i]
		}
	}
	return nil
}

func (t *table) set(p, v string) {
	m := t.find(p)
	m.fs.root.open().meta().set("k", v)
}

func (t *table) read(p string) string {
	m := t.find(p)
	return m.fs.root.open().meta().m["k"]
}

func Mounted() {
	a := &fsys{&dir{}}
	a.root.add(newFile())
	t := &table{}
	t.mount("/", a)
	t.set("/", lib.Source()) // @source(mounted)
	lib.Sink(t.read("/"))    // @sink(mounted)
}

func MountedLiteral() {
	a := &fsys{&dir{ents: []ent{{"a", newFile()}}}}
	t := &table{[]mount{{"/", a}}}
	other := &table{[]mount{{"/", &fsys{&dir{ents: []ent{{"a", newFile()}}}}}}}
	t.set("/", lib.Source())  // @source(mountedliteral)
	lib.Sink(t.read("/"))     // @sink(mountedliteral)
	lib.Sink(other.read("/")) // @sink(none)
}

func emit(v string, ws ...io.Writer) { io.WriteString(ws[0], v) }

// Only b is written. c is reported too, as the elements are not told apart: the finding says so by its note.
func OtherWriter() {
	var b, c bytes.Buffer
	emit(lib.Source(), &b, &c) // @source(variadic)
	lib.Sink(c.String())       // @sink(variadic)
}

// The place written is deeper than an access path holds: the cut mixes the two fields, and the findings say that it did.

type pair struct{ v, other string }
type pairNode interface{ pair() *pair }
type pairFile struct{ p *pair }
type pairLink struct{ p *pair }

func (f *pairFile) pair() *pair { return f.p }
func (l *pairLink) pair() *pair { return l.p }

type deep1 struct{ y pairFile }
type deep2 struct{ x deep1 }
type deep3 struct{ w deep2 }

func setPair(ns []pairNode, v string) { ns[0].pair().v = v }

func Deep() {
	w := &deep3{deep2{deep1{pairFile{&pair{}}}}}
	setPair([]pairNode{&w.w.x.y}, lib.Source()) // @source(deep)
	lib.Sink(w.w.x.y.p.v)                       // @sink(deep)
	lib.Sink(w.w.x.y.p.other)                   // @sink(deep)
}

// The element is a struct value that a setter appended, and what is written through is a pointer field of it: the cell
// holds no interface value, and what was put there is still known only by what the setter said.
type slot struct{ f *file }
type shelf struct{ slots []slot }

func (s *shelf) add(e slot)   { s.slots = append(s.slots, e) }
func (s *shelf) set(v string) { s.slots[0].f.mt.set("k", v) }

func PointerInAValue() {
	f := newFile()
	s := &shelf{}
	s.add(slot{f})
	s.set(lib.Source())   // @source(slot)
	lib.Sink(f.mt.m["k"]) // @sink(slot)
}

// A pointer field of an element that is a copy: of a literal, of what an append was given, or filled in a range. Only the
// copy says what the field points to.
type tag struct{ v string }
type tagged struct{ p *tag }
type tags struct{ ents []tagged }

func (t *tags) set(v string) { t.ents[0].p.v = v }

func TaggedLiteral() {
	i := &tag{}
	t := &tags{ents: []tagged{{i}}}
	t.set(lib.Source()) // @source(taglit)
	lib.Sink(i.v)       // @sink(taglit)
}

func TaggedAppended() {
	i := &tag{}
	t := &tags{}
	t.ents = append(t.ents, tagged{i})
	t.set(lib.Source()) // @source(tagapp)
	lib.Sink(i.v)       // @sink(tagapp)
}

func TaggedInRange() {
	i := &tag{}
	t := &tags{ents: make([]tagged, 2)}
	for k := range t.ents {
		t.ents[k].p = i
	}
	t.set(lib.Source()) // @source(tagrange)
	lib.Sink(i.v)       // @sink(tagrange)
}
