package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// The values and the memory of recheck (recheck.go). An access path is never cut and two objects are never merged:
// a path is "/segment" strings, "/Name" for a field, "/[c]" for the element of the constant c, "/[]" for an element that
// is not known, "/~k" for the keys of a map, "/#name" for a part that a model writes beside a value.

// reObj is one object of the memory: an allocation in one context, a parameter of a root, a global, or what a load found
// nothing stored in (made from the place that was read, so that the same read twice is the same object).
type reObj int32

// reRef is an address: a place inside an object. chain lists the types of the structs whose fields were read to get here
// (the path is left when the same type is in it three times); it is a property of the read, not of the place, and is not
// stored.
type reRef struct {
	obj   reObj
	path  string
	chain string
}

// reClosure is a function value with what it captured.
type reClosure struct {
	fn       *sg.Func
	bindings []reVal
}

// reCell is what one place holds. It is never changed once it is shared: a union makes a new one.
type reCell struct {
	elems map[Elem]bool
	refs  map[reRef]bool
	funcs map[*reClosure]bool
	// over: the place was written over. What a place above it holds as a taint does not cover it or what is below it any
	// more. A union keeps it, also from a way on which it was not written over (the answer there is "unknown").
	over bool
}

// reVal is a value: the cells below it, by their path relative to it ("" for the value itself).
type reVal map[string]*reCell

func unionSet[K comparable](a, b map[K]bool) (map[K]bool, bool) {
	var out map[K]bool
	for k := range b {
		if a[k] {
			continue
		}
		if out == nil {
			out = make(map[K]bool, len(a)+1)
			for x := range a {
				out[x] = true
			}
		}
		out[k] = true
	}
	if out == nil {
		return a, false
	}
	return out, true
}

// join is the union of two cells; changed is false when b adds nothing to a.
func (a *reCell) join(b *reCell) (*reCell, bool) {
	if b == nil || b.empty() {
		return a, false
	}
	if a == nil {
		return b, true
	}
	elems, c1 := unionSet(a.elems, b.elems)
	refs, c2 := unionSet(a.refs, b.refs)
	funcs, c3 := unionSet(a.funcs, b.funcs)
	if !c1 && !c2 && !c3 && (a.over || !b.over) {
		return a, false
	}
	return &reCell{elems, refs, funcs, a.over || b.over}, true
}

func (a *reCell) empty() bool { return len(a.elems)+len(a.refs)+len(a.funcs) == 0 && !a.over }

// add joins c into the value at rel.
func (v reVal) add(rel string, c *reCell) bool {
	n, changed := v[rel].join(c)
	if changed {
		v[rel] = n
	}
	return changed
}

func (v reVal) addAll(o reVal, prefix string) bool {
	changed := false
	for rel, c := range o {
		changed = v.add(prefix+rel, c) || changed
	}
	return changed
}

// own is the cell of the value itself (an empty one when it has none).
func (v reVal) own() *reCell {
	if c := v[""]; c != nil {
		return c
	}
	return &reCell{}
}

func elemsVal(elems map[Elem]bool) reVal {
	if len(elems) == 0 {
		return reVal{}
	}
	return reVal{"": {elems: elems}}
}

func refVal(r reRef) reVal { return reVal{"": {refs: map[reRef]bool{r: true}}} }

func segments(p string) []string {
	if p == "" {
		return nil
	}
	return strings.Split(p[1:], "/")
}

// segMatch says whether a read of the segment r finds what was written at the segment w: an element that is not known may
// be any element.
func segMatch(w, r string) bool {
	if w == r {
		return true
	}
	elem := func(s string) bool { return strings.HasPrefix(s, "[") }
	return (w == "[]" && elem(r)) || (r == "[]" && elem(w))
}

// below splits a written path against a read one: rel is the part of the written path below the read one (under), or
// whole is true when the written path is above the read one (what is there covers the whole of what is read).
func below(written, read []string) (rel string, under, whole bool) {
	for i := range min(len(written), len(read)) {
		if !segMatch(written[i], read[i]) {
			return "", false, false
		}
	}
	if len(written) >= len(read) {
		if len(written) == len(read) {
			return "", true, false
		}
		return "/" + strings.Join(written[len(read):], "/"), true, false
	}
	return "", false, true
}

// sub is the value below the path p of v. What v holds above p as a taint covers it, unless a place between them was
// written over.
func (v reVal) sub(p string) reVal {
	out := reVal{}
	read := segments(p)
	for path, c := range v {
		rel, under, whole := below(segments(path), read)
		switch {
		case under:
			if rel == "" && c.over {
				// the mark says nothing of the value at its own place
				x := *c
				x.over = false
				c = &x
			}
			out.add(rel, c)
		case whole && !v.writtenOver(path, p):
			out.add("", &reCell{elems: c.elems})
		}
	}
	return out
}

// writtenOver says whether a place below above, at p or above it, was written over.
func (v reVal) writtenOver(above, p string) bool {
	for q, c := range v {
		if c.over && strings.HasPrefix(q, above+"/") && (p == q || strings.HasPrefix(p, q+"/")) {
			return true
		}
	}
	return false
}

// reHeap is the memory at one point of the walk. The maps of an object are copied before they are written.
type reHeap map[reObj]map[string]*reCell

func (h reHeap) clone() reHeap {
	out := make(reHeap, len(h))
	for k, v := range h {
		out[k] = v
	}
	return out
}

// read is what the place of r holds.
func (h reHeap) read(r reRef) reVal { return reVal(h[r.obj]).sub(r.path) }

// overwritten says whether the place suffix below one of refs, or one above it, was written over: a taint of the pointer
// itself is not what is read there any more.
func (h reHeap) overwritten(refs map[reRef]bool, suffix string) bool {
	for r := range refs {
		p := r.path + suffix
		for q, c := range h[r.obj] {
			if c.over && (p == q || strings.HasPrefix(p, q+"/")) {
				return true
			}
		}
	}
	return false
}

// write puts v at the place of r. A strong write takes away what was there (the caller says that r is the only object the
// write can be to).
func (h reHeap) write(r reRef, v reVal, strong bool) {
	old := h[r.obj]
	next := make(map[string]*reCell, len(old)+len(v))
	for p, c := range old {
		if strong && (p == r.path || strings.HasPrefix(p, r.path+"/")) {
			continue
		}
		next[p] = c
	}
	if strong {
		next[r.path], _ = next[r.path].join(&reCell{over: true})
	}
	for rel, c := range v {
		if len(c.refs) > 0 {
			refs := make(map[reRef]bool, len(c.refs))
			for x := range c.refs {
				x.chain = ""
				refs[x] = true
			}
			c = &reCell{c.elems, refs, c.funcs, c.over}
		}
		if n, changed := next[r.path+rel].join(c); changed {
			next[r.path+rel] = n
		}
	}
	h[r.obj] = next
}

// replace makes h hold what b holds.
func (h reHeap) replace(b reHeap) {
	clear(h)
	for obj, cells := range b {
		h[obj] = cells
	}
}

// join adds what b holds to h.
func (h reHeap) join(b reHeap) bool {
	changed := false
	for obj, cells := range b {
		cur := h[obj]
		var next map[string]*reCell
		for p, c := range cells {
			n, ch := cur[p].join(c)
			if !ch {
				continue
			}
			if next == nil {
				next = make(map[string]*reCell, len(cur)+1)
				for k, v := range cur {
					next[k] = v
				}
				cur = next
			}
			next[p] = n
		}
		if next != nil {
			h[obj] = next
			changed = true
		}
	}
	return changed
}

// elems are all the taint of v and of what its pointers hold: a sink or a call that is not read reads the whole value.
func (h reHeap) elems(v reVal) map[Elem]bool {
	out := map[Elem]bool{}
	seen := map[reRef]bool{}
	var visit func(v reVal)
	visit = func(v reVal) {
		for _, c := range v {
			for e := range c.elems {
				out[e] = true
			}
			for r := range c.refs {
				r.chain = ""
				if !seen[r] {
					seen[r] = true
					visit(h.read(r))
				}
			}
		}
	}
	visit(v)
	return out
}

// elementsOnly says whether rel is a path through elements of containers alone.
func elementsOnly(rel string) bool {
	for _, s := range segments(rel) {
		if !strings.HasPrefix(s, "[") {
			return false
		}
	}
	return true
}
