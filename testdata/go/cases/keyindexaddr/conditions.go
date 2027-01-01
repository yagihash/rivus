package keyindexaddr

import "example.com/cases/lib"

// A callee that is given the address of an element writes the key where no store of a field shows (keyindex_methodwrite.go).

// No case here calls its rename: the types are given up for a write anywhere in the program, and a call would hand the value to
// code that is not seen, which carries it to the read by itself.

type BodylessElem struct{ tag, v string }

type Bodyless struct{ ts []BodylessElem }

func (d *Bodyless) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Bodyless) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Bodyless) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func fillBodyless(e *BodylessElem, to string)

// the callee has no body
func (d *Bodyless) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		fillBodyless(&d.ts[i], to)
	}
}

func ViaBodylessF() {
	d := &Bodyless{}
	d.ts = append(d.ts, BodylessElem{tag: "a"})
	d.put("a", lib.Source()) // @source(bodyless)
	lib.Sink(d.get("b"))     // @sink(bodyless)
}

type UnknownElem struct{ tag, v string }

type Unknown struct{ ts []UnknownElem }

func (d *Unknown) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Unknown) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Unknown) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

var unknownHook func(*UnknownElem, string)

// SetHook is how code outside gives the hook.
func SetHook(f func(*UnknownElem, string)) { unknownHook = f }

// the function value called has no candidate
func (d *Unknown) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		unknownHook(&d.ts[i], to)
	}
}

func ViaUnknownF() {
	d := &Unknown{}
	d.ts = append(d.ts, UnknownElem{tag: "a"})
	d.put("a", lib.Source()) // @source(unknownfn)
	lib.Sink(d.get("b"))     // @sink(unknownfn)
}

type PartialElem struct{ tag, v string }

type Partial struct{ ts []PartialElem }

func (d *Partial) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Partial) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Partial) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func noopPartial(e *PartialElem, to string) {}

func fillPartial(e *PartialElem, to string)

// one of the candidates of the function value has no body
func (d *Partial) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		h := noopPartial
		if from == to {
			h = fillPartial
		}
		h(&d.ts[i], to)
	}
}

func ViaPartialF() {
	d := &Partial{}
	d.ts = append(d.ts, PartialElem{tag: "a"})
	d.put("a", lib.Source()) // @source(partialfn)
	lib.Sink(d.get("b"))     // @sink(partialfn)
}

type WholeElem struct{ tag, v string }

type Whole struct{ ts []WholeElem }

func (d *Whole) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Whole) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Whole) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func (e *WholeElem) reset(o WholeElem) { *e = o }

// the callee writes the whole element
func (d *Whole) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		d.ts[i].reset(WholeElem{tag: to})
	}
}

func ViaWholeF() {
	d := &Whole{}
	d.ts = append(d.ts, WholeElem{tag: "a"})
	d.put("a", lib.Source()) // @source(whole)
	lib.Sink(d.get("b"))     // @sink(whole)
}

type NestedElem struct{ tag, v string }

type Nested struct{ ts []NestedElem }

func (d *Nested) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Nested) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Nested) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func (e *NestedElem) inner(o NestedElem) { *e = o }

func (e *NestedElem) outer(o NestedElem) { e.inner(o) }

// what the callee calls writes the whole element
func (d *Nested) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		d.ts[i].outer(NestedElem{tag: to})
	}
}

func ViaNestedF() {
	d := &Nested{}
	d.ts = append(d.ts, NestedElem{tag: "a"})
	d.put("a", lib.Source()) // @source(nested)
	lib.Sink(d.get("b"))     // @sink(nested)
}

type CandidateElem struct{ tag, v string }

type Candidate struct{ ts []CandidateElem }

func (d *Candidate) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Candidate) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Candidate) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

func noopCand(e *CandidateElem, o CandidateElem) {}

func writeCand(e *CandidateElem, o CandidateElem) { *e = o }

// one candidate of the function value writes the whole element
func (d *Candidate) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		h := noopCand
		if from != to {
			h = writeCand
		}
		h(&d.ts[i], CandidateElem{tag: to})
	}
}

func ViaCandidateF() {
	d := &Candidate{}
	d.ts = append(d.ts, CandidateElem{tag: "a"})
	d.put("a", lib.Source()) // @source(candidate)
	lib.Sink(d.get("b"))     // @sink(candidate)
}
