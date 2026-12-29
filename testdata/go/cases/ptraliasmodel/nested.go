// Writes to places that are made from what a pointer that is held in a field points to: the address of a field or of an
// element of it, and a pointer, slice or map that is read from it.

package ptraliasmodel

import (
	"bytes"
	"fmt"
	"strings"

	"example.com/cases/lib"
)

type inner struct{ l string }

func (i *inner) set(v string) { i.l = v }

type deep struct {
	l   string
	in  inner
	ip  *inner
	b   bytes.Buffer
	sb  strings.Builder
	m   map[string]string
	arr [2]string
	sl  []string
}

type outer struct{ d *deep }

func newDeep() *deep { return &deep{ip: &inner{}, m: map[string]string{}, sl: make([]string, 2)} }

func putInner(i *inner, v string) { i.l = v }

// Each Deep function puts o into b and then replaces it there: the flows to o are not real, and only the note says that
// they may not be.

func DeepField() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.in.l = lib.Source()
	lib.Sink(o.in.l)
}

func DeepMethod() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.in.set(lib.Source())
	lib.Sink(o.in.l)
}

func DeepArg() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	putInner(&b.d.in, lib.Source())
	lib.Sink(o.in.l)
}

func DeepAddr() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	p := &b.d.in
	p.l = lib.Source()
	lib.Sink(o.in.l)
}

func DeepBuffer() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.b.WriteString(lib.Source())
	lib.Sink(o.b.String())
}

func DeepBuilder() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.sb.WriteString(lib.Source())
	lib.Sink(o.sb.String())
}

func DeepArray() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.arr[0] = lib.Source()
	lib.Sink(o.arr[0])
}

func DeepArrayCopy() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	copy(b.d.arr[:], []string{lib.Source()})
	lib.Sink(o.arr[0])
}

func DeepMap() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.m["k"] = lib.Source()
	lib.Sink(o.m["k"])
}

func DeepSlice() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.sl[0] = lib.Source()
	lib.Sink(o.sl[0])
}

func DeepPointer() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	b.d.ip.l = lib.Source()
	lib.Sink(o.ip.l)
}

func DeepFieldAddr() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	p := &b.d.l
	*p = lib.Source()
	lib.Sink(o.l)
}

func DeepScan() {
	o := newDeep()
	b := &outer{d: o}
	b.d = newDeep()
	fmt.Sscanf(lib.Source(), "%s", &b.d.l)
	lib.Sink(o.l)
}

// PlainDeep and PlainLocal write without a pointer held in a cell: no note.
func PlainDeep() {
	o := newDeep()
	putInner(&o.in, lib.Source())
	lib.Sink(o.in.l)
}

func PlainLocal() {
	o := newDeep()
	p := o
	p.in.l = lib.Source()
	lib.Sink(o.in.l)
}
