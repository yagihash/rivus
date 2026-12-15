// Package keyindexaddr: a key field of the elements of a searched slice that is written by a form other than `X[i].k = ..` (the address of
// the element taken first, a method on the element) still moves the element to another key; the cells of the keys are given up
// (dropKeyWrites), so a read of the new key finds what was written under the old one.
package keyindexaddr

import "example.com/cases/lib"

type tagged struct{ tag, v string }

func (t *tagged) retag(to string) { t.tag = to }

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

// The key is written by a method of the element.
func (d *Tags) renameViaMethod(from, to string) {
	if i := d.byTag(from); i >= 0 {
		d.ts[i].retag(to)
	}
}

func ViaAddr() {
	d := &Tags{ts: []tagged{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(addr)
	d.renameViaAddr("a", "b")
	lib.Sink(d.get("b")) // @sink(addr)
}

func ViaMethod() {
	d := &Tags{ts: []tagged{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(method)
	d.renameViaMethod("a", "b")
	lib.Sink(d.get("b")) // @sink(method)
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
