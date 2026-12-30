package ifacestored

import "example.com/cases/lib"

// A write through an interface that was stored in a field reaches the object behind it: one that a setter or a constructor
// was given, and one that the struct fills the field with, which has no other name than the field.

type obj struct{ a string }

type putter interface{ Put(string) }

type byPtr struct{ o *obj }

func (v *byPtr) Put(s string) { v.o.a = s }

type byVal struct{ o *obj }

func (v byVal) Put(s string) { v.o.a = s }

type holder struct{ p putter }

func (h *holder) set(p putter) { h.p = p }

func setPointer() {
	o := &obj{}
	h := &holder{}
	h.set(&byPtr{o})
	h.p.Put(lib.Source()) // @source(ptr)
	lib.Sink(o.a)         // @sink(ptr)
}

func setValue() {
	o := &obj{}
	h := &holder{}
	h.set(byVal{o})
	h.p.Put(lib.Source()) // @source(val)
	lib.Sink(o.a)         // @sink(val)
}

func newHolder(p putter) *holder { return &holder{p} }

func ctorValue() {
	o := &obj{}
	newHolder(byVal{o}).p.Put(lib.Source()) // @source(ctor)
	lib.Sink(o.a)                           // @sink(ctor)
}

func setOtherObject() {
	o, o2 := &obj{}, &obj{}
	h := &holder{}
	h.set(&byPtr{o})
	h.p.Put(lib.Source()) // @source(none)
	lib.Sink(o2.a)
}

type keeper interface {
	Keep(string)
	Kept() string
}

type memo struct{ seen []string }

func (m *memo) Keep(s string) { m.seen = append(m.seen, s) }
func (m *memo) Kept() string  { return m.seen[0] }

type drop struct{}

func (drop) Keep(string)  {}
func (drop) Kept() string { return "" }

func pick(name string) keeper {
	if name == "memo" {
		return &memo{}
	}
	return drop{}
}

// filled by what a call returns
type index struct{ words keeper }

func (x *index) open()        { x.words = pick("memo") }
func (x *index) put(s string) { x.words.Keep(s) }
func (x *index) list() string { return x.words.Kept() }

func filledByCall() {
	x := &index{}
	x.open()
	x.put(lib.Source()) // @source(call)
	lib.Sink(x.list())  // @sink(call)
}

// filled by an allocation
type cache struct{ last keeper }

func (c *cache) open()        { c.last = &memo{} }
func (c *cache) put(s string) { c.last.Keep(s) }
func (c *cache) get() string  { return c.last.Kept() }

func filledByAlloc() {
	c := &cache{}
	c.open()
	c.put(lib.Source()) // @source(alloc)
	lib.Sink(c.get())   // @sink(alloc)
}

type pair struct{ words keeper }

func (p *pair) open()        { p.words = &memo{} }
func (p *pair) put(s string) { p.words.Keep(s) }
func (p *pair) list() string { return p.words.Kept() }

func filledOtherObject() {
	p, q := &pair{}, &pair{}
	p.open()
	q.open()
	p.put(lib.Source()) // @source(none)
	lib.Sink(q.list())
}

// Only given from outside: the write is not put below the field's cell, so a read through the field misses it. The call
// that writes has a note (paramfield.go). This pins the limit, which keeps the summaries from growing.
type view struct{ words keeper }

func (v *view) open(k keeper) { v.words = k }
func (v *view) put(s string)  { v.words.Keep(s) }
func (v *view) list() string  { return v.words.Kept() }

func givenOnly() {
	v := &view{}
	v.open(pick("memo"))
	v.put(lib.Source()) // @source(none)
	lib.Sink(v.list())
}

// Set where the struct is built, with an object that already exists: not the struct filling its field, so noted.
type wrap struct{ next keeper }

func (w *wrap) put(s string) { w.next.Keep(s) }
func (w *wrap) list() string { return w.next.Kept() }

func builtAround() {
	k := pick("memo")
	w := &wrap{next: k}
	w.put(lib.Source()) // @source(none)
	lib.Sink(w.list())
}
