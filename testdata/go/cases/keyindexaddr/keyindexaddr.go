// Package keyindexaddr: a key field of the elements of a searched slice that is written through the address of the element taken first
// (`e := &X[i]; e.k = ..`) still moves the element to another key; the cells of the keys are given up (dropKeyWrites), so a read of the
// new key finds what was written under the old one. A write by a method of the element (`X[i].retag(to)`) gives them up too (a call that hands the address of
// an element to a callee that may write the key field); a method that writes only other fields does not.
package keyindexaddr

import "example.com/cases/lib"

type tagged struct{ tag, v string }

type Tags struct{ ts []tagged }

func (d *Tags) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Tags) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Tags) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

// The address of the element is kept in a variable and the key is written through it.
func (d *Tags) renameViaAddr(from, to string) {
	if i := d.byTag(from); i >= 0 {
		e := &d.ts[i]
		e.tag = to
	}
}

func ViaAddr() {
	d := &Tags{ts: []tagged{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(addr)
	d.renameViaAddr("a", "b")
	lib.Sink(d.get("b")) // @sink(addr)
}

// Control: the same search with no write of the key field keeps a cell for each key.
type fixed struct{ tag, v string }

type Fixed struct{ ts []fixed }

func (d *Fixed) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Fixed) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Fixed) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func Control() {
	d := &Fixed{ts: []fixed{{tag: "a"}, {tag: "b"}}}
	d.put("a", lib.Source())
	lib.Sink(d.get("b")) // @sink(none)
}

// The key is written by a method of the element with a pointer receiver (a type of its own, so that the write through an address
// above does not give its cells up).
type retagged struct{ tag, v string }

type Retagged struct{ ts []retagged }

func (t *retagged) retag(to string) { t.tag = to }

func (d *Retagged) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Retagged) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Retagged) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func (d *Retagged) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		d.ts[i].retag(to)
	}
}

func ViaMethod() {
	d := &Retagged{ts: []retagged{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(method)
	d.rename("a", "b")
	lib.Sink(d.get("b")) // @sink(method)
}

// Control: a method of the element that writes only a field that is not the key.
type noted struct{ tag, v, note string }

type Noted struct{ ts []noted }

func (n *noted) annotate(s string) { n.note = s }

func (d *Noted) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Noted) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Noted) note(tag string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].annotate("x")
	}
}

func (d *Noted) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func ControlMethod() {
	d := &Noted{ts: []noted{{tag: "a"}, {tag: "b"}}}
	d.put("a", lib.Source())
	d.note("a")
	lib.Sink(d.get("b")) // @sink(none)
}

// The key is written below a cycle of calls: the walk meets walkA again through walkB (taken as no write inside the walk) and
// still finds the write that walkA makes after the call.
type cyc struct{ tag, v string }

type Cyc struct{ ts []cyc }

func walkA(e *cyc, n int) {
	if n > 0 {
		walkB(e, n-1)
	}
	e.tag = "moved"
}

func walkB(e *cyc, n int) { walkA(e, n) }

func (d *Cyc) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Cyc) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Cyc) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func (d *Cyc) rename(from string) {
	if i := d.byTag(from); i >= 0 {
		walkB(&d.ts[i], 1)
	}
}

func ViaCycle() {
	d := &Cyc{ts: []cyc{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(cycle)
	d.rename("a")
	lib.Sink(d.get("moved")) // @sink(cycle)
}
