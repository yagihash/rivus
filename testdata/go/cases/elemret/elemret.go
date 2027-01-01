// Package elemret: a pointer that a callee returns out of an element of a list or a map of its parameter (the element
// itself, or its address) is a part of that parameter in the caller. Which element it is is not told.
package elemret

import "example.com/cases/lib"

type leaf struct{ v, w string }

type reg struct {
	ptrs []*leaf
	vals []leaf
	byID map[string]*leaf
}

func pick(q []*leaf) *leaf { return q[0] }

func at(s []leaf, i int) *leaf { return &s[i] }

func (g *reg) first() *leaf { return g.ptrs[0] }

func (g *reg) at(i int) *leaf { return &g.vals[i] }

func (g *reg) get(id string) *leaf { return g.byID[id] }

func (g *reg) find(w string) *leaf {
	for _, l := range g.ptrs {
		if l.w == w {
			return l
		}
	}
	return nil
}

func outer(q []*leaf) *leaf { return pick(q) }

func Element() {
	m := []*leaf{{}}
	other := []*leaf{{}}
	pick(m).v = lib.Source() // @source(elem)
	lib.Sink(m[0].v)         // @sink(elem)
	lib.Sink(m[0].w)         // @sink(none)
	lib.Sink(other[0].v)     // @sink(none)
}

func Address() {
	s := []leaf{{}}
	other := []leaf{{}}
	at(s, 0).v = lib.Source() // @source(addr)
	lib.Sink(s[0].v)          // @sink(addr)
	lib.Sink(s[0].w)          // @sink(none)
	lib.Sink(other[0].v)      // @sink(none)
}

func Method() {
	g := &reg{ptrs: []*leaf{{}}, vals: []leaf{{}}}
	g.first().v = lib.Source() // @source(method)
	lib.Sink(g.ptrs[0].v)      // @sink(method)
	lib.Sink(g.vals[0].v)      // @sink(none)
}

func MethodAddress() {
	g := &reg{ptrs: []*leaf{{}}, vals: []leaf{{}}}
	g.at(0).v = lib.Source() // @source(methodaddr)
	lib.Sink(g.vals[0].v)    // @sink(methodaddr)
	lib.Sink(g.ptrs[0].v)    // @sink(none)
}

func TwoLevels() {
	m := []*leaf{{}}
	other := []*leaf{{}}
	outer(m).v = lib.Source() // @source(levels)
	lib.Sink(m[0].v)          // @sink(levels)
	lib.Sink(other[0].v)      // @sink(none)
}

func MapValue() {
	g := &reg{ptrs: []*leaf{{}}, byID: map[string]*leaf{"a": {}}}
	g.get("a").v = lib.Source() // @source(mapvalue)
	lib.Sink(g.byID["a"].v)     // @sink(mapvalue)
	lib.Sink(g.ptrs[0].v)       // @sink(none)
}

func Range() {
	g := &reg{ptrs: []*leaf{{}}, vals: []leaf{{}}}
	g.find("x").v = lib.Source() // @source(range)
	lib.Sink(g.ptrs[0].v)        // @sink(range)
	lib.Sink(g.vals[0].v)        // @sink(none)
}

// The result is read after a write through the list: the other direction.
func Read() {
	m := []*leaf{{}}
	m[0].v = lib.Source() // @source(read)
	lib.Sink(pick(m).v)   // @sink(read)
	lib.Sink(pick(m).w)   // @sink(none)
}

// Which element is returned is not told: the read of another one finds it too (with a note).
func OtherElement() {
	m := []*leaf{{}, {}}
	pick(m).v = lib.Source() // @source(otherelem)
	lib.Sink(m[1].v)         // @sink(otherelem)
}

func row(q [][]string) []string { return q[0] }

// Missed: an element is said only of a result of a pointer type, not of a slice or a map.
func SliceResult() {
	m := [][]string{{""}}
	row(m)[0] = lib.Source()
	lib.Sink(m[0][0]) // @sink(none)
}

// The object is read through its own variable, not through the list: it is what the list holds.
func Held() {
	o, other := &leaf{}, &leaf{}
	m := []*leaf{o}
	pick(m).v = lib.Source() // @source(held)
	lib.Sink(o.v)            // @sink(held)
	lib.Sink(o.w)            // @sink(none)
	lib.Sink(other.v)        // @sink(none)
}

type mount struct{ n *leaf }

type table struct{ ms []mount }

func (t *table) node(i int) *leaf { return t.ms[i].n }

func (t *table) mount(i int) *mount { return &t.ms[i] }

// A pointer that a field of an element holds is what the element holds too.
func HeldField() {
	o, other := &leaf{}, &leaf{}
	t := &table{[]mount{{o}}}
	t.node(0).v = lib.Source() // @source(heldfield)
	lib.Sink(o.v)              // @sink(heldfield)
	lib.Sink(other.v)          // @sink(none)
}

// What is written through the address of an element reaches the objects that the elements hold. Which element was
// returned is not said, so the object of another element is reached too.
func AddressOfElement() {
	n, n2 := &leaf{}, &leaf{}
	t := &table{[]mount{{n}, {n2}}}
	t.mount(1).n.v = lib.Source() // @source(addrheld)
	lib.Sink(n2.v)                // @sink(addrheld)
	lib.Sink(n.v)                 // @sink(addrheld)
}

// An object that no element holds is not reached.
func AddressOfElementOther() {
	n, other := &leaf{}, &leaf{}
	t := &table{[]mount{{n}}}
	t.mount(0).n.v = lib.Source() // @source(addrother)
	lib.Sink(n.v)                 // @sink(addrother)
	lib.Sink(other.v)             // @sink(none)
}

func fill(t *table, v string) { t.mount(0).n.v = v }

// The write is in another function than the object is made and read in.
func AddressOfElementFar() {
	n, other := &leaf{}, &leaf{}
	t := &table{[]mount{{n}}}
	fill(t, lib.Source()) // @source(addrfar)
	lib.Sink(n.v)         // @sink(addrfar)
	lib.Sink(other.v)     // @sink(none)
}
