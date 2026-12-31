// Package keyindexmiss pins the form of a write of a key field that the index of keys (dropKeyWrites) does not see: the cells of the
// keys stay, and a read of the new key does not find what was written under the old one. Its sink is marked none: the test says that
// the flow is missed today, and fails when one is found, so that the case is moved to a found one then (see keyindex_methodwrite.go).
// Beside it are forms that look like it and are found, because an address of an element is held (keyindex_heldaddr.go).
package keyindexmiss

import "example.com/cases/lib"

type FieldAddrElem struct{ tag, v string }

type FieldAddr struct{ ts []FieldAddrElem }

func (d *FieldAddr) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *FieldAddr) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *FieldAddr) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func set(p *string, to string) { *p = to }

func (d *FieldAddr) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		set(&d.ts[i].tag, to)
	}
}

func ViaFieldAddr() {
	d := &FieldAddr{ts: []FieldAddrElem{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(fieldaddr)
	d.rename("a", "b")
	lib.Sink(d.get("b")) // @sink(none): missed, the address of the key field is given, not of the element
}

type BoundElem struct{ tag, v string }

type Bound struct{ ts []BoundElem }

func (d *Bound) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Bound) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Bound) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func (t *BoundElem) retag(to string) { t.tag = to }

func (d *Bound) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		f := d.ts[i].retag
		f(to)
	}
}

func ViaBoundMethod() {
	d := &Bound{ts: []BoundElem{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(bound)
	d.rename("a", "b")
	lib.Sink(d.get("b")) // @sink(bound): the function value holds the address
}

type StashedElem struct{ tag, v string }

type Stashed struct{ ts []StashedElem }

func (d *Stashed) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Stashed) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Stashed) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

var last *StashedElem

func stash(p *StashedElem) { last = p }

func retagLast(to string) { last.tag = to }

func (d *Stashed) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		stash(&d.ts[i])
		retagLast(to)
	}
}

func ViaGlobal() {
	d := &Stashed{ts: []StashedElem{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(global)
	d.rename("a", "b")
	lib.Sink(d.get("b")) // @sink(global): the callee keeps the address and another function writes through it
}

// Control: with no write of the key the flow under the same key is found (the case has a flow to hold on to).
func Control() {
	d := &Bound{ts: []BoundElem{{tag: "a"}}}
	d.put("a", lib.Source()) // @source(control)
	lib.Sink(d.get("a"))     // @sink(control)
}
