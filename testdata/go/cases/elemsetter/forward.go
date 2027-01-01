package elemsetter

import "example.com/cases/lib"

type holder struct {
	d     *dir
	spare *dir
}

func newHolder() *holder { return &holder{&dir{}, &dir{}} }

// add and put only call the method that appends.
func (h *holder) add(name string, n node) { h.d.add(name, n) }
func (h *holder) put(e ent)               { h.d.put(e) }

// create forwards a value that it makes itself, and make appends one with no call in between.
func (h *holder) create(name string) { h.d.add(name, newFile()) }
func (d *dir) make(name string)      { d.ents = append(d.ents, ent{name, newFile()}) }

type mnt struct {
	p string
	f *file
}

type table struct{ ms []mnt }

func (t *table) mount(p string, f *file) { t.ms = append(t.ms, mnt{p, f}) }

func Forwarded() {
	h := newHolder()
	n := newFile()
	h.add("a", n)
	h.d.open(0).meta().set("k", lib.Source()) // @source(forwarded)
	lib.Sink(n.mt.m["k"])                     // @sink(forwarded)
}

func ForwardedCopy() {
	h := newHolder()
	n := newFile()
	h.put(ent{"a", n})
	h.d.open(0).meta().set("k", lib.Source()) // @source(forwardedcopy)
	lib.Sink(n.mt.m["k"])                     // @sink(forwardedcopy)
}

func ForwardedOtherField() {
	h := newHolder()
	n, n2 := newFile(), newFile()
	h.add("a", n)
	h.spare.add("a", n2)
	h.d.open(0).meta().set("k", lib.Source()) // @source(forwardedother)
	lib.Sink(n2.mt.m["k"])                    // @sink(none)
}

func Created() {
	h := newHolder()
	h.create("a")
	h.d.open(0).meta().set("k", lib.Source()) // @source(created)
	lib.Sink(h.d.open(0).meta().m["k"])       // @sink(created)
}

func CreatedOther() {
	h, g := newHolder(), newHolder()
	h.create("a")
	g.create("a")
	h.d.open(0).meta().set("k", lib.Source()) // @source(createdother)
	lib.Sink(g.d.open(0).meta().m["k"])       // @sink(none)
}

func Made() {
	d := &dir{}
	d.make("a")
	d.open(0).meta().set("k", lib.Source()) // @source(made)
	lib.Sink(d.open(0).meta().m["k"])       // @sink(made)
}

func MadeOtherDir() {
	d, e := &dir{}, &dir{}
	d.make("a")
	e.make("a")
	d.open(0).meta().set("k", lib.Source()) // @source(madeother)
	lib.Sink(e.open(0).meta().m["k"])       // @sink(none)
}

func Mounted() {
	t := &table{}
	f := newFile()
	t.mount("/", f)
	t.ms[0].f.mt.set("k", lib.Source()) // @source(mounted)
	lib.Sink(f.mt.m["k"])               // @sink(mounted)
}

func MountedRead() {
	t := &table{}
	f := newFile()
	t.mount("/", f)
	f.mt.set("k", lib.Source())   // @source(mountedread)
	lib.Sink(t.ms[0].f.mt.m["k"]) // @sink(mountedread)
}

func MountedOther() {
	t, u := &table{}, &table{}
	f, g := newFile(), newFile()
	t.mount("/", f)
	u.mount("/", g)
	t.ms[0].f.mt.set("k", lib.Source()) // @source(mountedother)
	lib.Sink(g.mt.m["k"])               // @sink(none)
}

type outer struct{ h *holder }

// create forwards the forwarding create.
func (o *outer) create(name string) { o.h.create(name) }

func CreatedTwice() {
	o := &outer{newHolder()}
	o.create("a")
	o.h.d.open(0).meta().set("k", lib.Source()) // @source(createdtwice)
	lib.Sink(o.h.d.open(0).meta().m["k"])       // @sink(createdtwice)
}
