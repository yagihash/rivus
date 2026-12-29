// Writes that the body of a called function makes (its summary) through what it is given.

package ptraliasmodel

import (
	"bytes"
	"encoding/json"

	"example.com/cases/lib"
)

type leaf struct{ l string }

type box struct {
	s *leaf
	b *bytes.Buffer
	m map[string]string
	v *string
}

func putLeaf(s *leaf, v string) { s.l = v }

func putBuffer(b *bytes.Buffer, v string) { b.WriteString(v) }

func putKey(m map[string]string, v string) { m["k"] = v }

func putAny(d any, v string) { _ = json.Unmarshal([]byte(v), d) }

func putTwice(s *leaf, v string) { putLeaf(s, v) }

// PutReplaced gives a function another object than o: the flow is not real, and only the note says that it may not be.
func PutReplaced() {
	o := &leaf{}
	h := &box{s: o}
	h.s = &leaf{}
	putLeaf(h.s, lib.Source())
	lib.Sink(o.l)
}

// PutReal is PutReplaced without the replacement.
func PutReal() {
	o := &leaf{}
	h := &box{s: o}
	putLeaf(h.s, lib.Source())
	lib.Sink(o.l)
}

// PutNested goes through two bodies.
func PutNested() {
	o := &leaf{}
	h := &box{s: o}
	putTwice(h.s, lib.Source())
	lib.Sink(o.l)
}

// PutBuffer is a body that writes by a row.
func PutBuffer() {
	var b bytes.Buffer
	h := &box{b: &b}
	putBuffer(h.b, lib.Source())
	lib.Sink(b.String())
}

// PutMap is a body that writes an element of a map.
func PutMap() {
	m := map[string]string{}
	h := &box{m: m}
	putKey(h.m, lib.Source())
	lib.Sink(m["k"])
}

// PutInterface gives the pointer in an interface value.
func PutInterface() {
	var v string
	h := &box{v: &v}
	putAny(h.v, lib.Source())
	lib.Sink(v)
}

// PlainPut gives the object itself.
func PlainPut() {
	o := &leaf{}
	putLeaf(o, lib.Source())
	lib.Sink(o.l)
}

// LocalPut gives a copy of the pointer.
func LocalPut() {
	o := &leaf{}
	p := o
	putLeaf(p, lib.Source())
	lib.Sink(o.l)
}

// PlainPutRows are the other bodies given what is not held anywhere.
func PlainPutRows() {
	var b bytes.Buffer
	putBuffer(&b, lib.Source())
	lib.Sink(b.String())
	m := map[string]string{}
	putKey(m, lib.Source())
	lib.Sink(m["k"])
	var v string
	putAny(&v, lib.Source())
	lib.Sink(v)
}

type rec struct{ a, b string }

type recBox struct{ r *rec }

func fillRec(dst *rec, src rec) { *dst = src }

// fillHeld writes dst through a field: its own summary has the note on that write.
func fillHeld(dst *rec, src rec) {
	h := &recBox{r: dst}
	fillRec(h.r, src)
}

// KeptFields reads the field that got no data: the note does not put the fields of src together.
func KeptFields() {
	var d rec
	fillHeld(&d, rec{a: lib.Source(), b: "x"})
	lib.Sink(d.b)
}

// KeptField is the field beside it, which got the data.
func KeptField() {
	var d rec
	fillHeld(&d, rec{a: lib.Source(), b: "x"})
	lib.Sink(d.a)
}
