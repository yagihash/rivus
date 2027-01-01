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

// mountV appends a pointer field and returns its receiver, and keep and addOne store or append a pointer and do: the result
// is still the receiver, so an overwrite through either name counts.
type mtab struct {
	v  string
	ms []mnt
	f  *file
	fs []*file
}

func (t *mtab) mountV(f *file, v string) *mtab {
	t.v = v
	t.ms = append(t.ms, mnt{"a", f})
	return t
}

func (t *mtab) keep(f *file, v string) *mtab {
	t.v = v
	t.f = f
	return t
}

func (t *mtab) addOne(f *file, v string) *mtab {
	t.v = v
	t.fs = append(t.fs, f)
	return t
}

func MountedReturned() {
	t := &mtab{}
	r := t.mountV(newFile(), lib.Source()) // @source(mountret)
	lib.Sink(r.v)                          // @sink(mountret)
}

func MountedChained() {
	t := &mtab{}
	t.mountV(newFile(), lib.Source()).mountV(newFile(), "x") // @source(mountchain)
	lib.Sink(t.v)                                            // @sink(none)
}

func MountedByResult() {
	t := &mtab{}
	r := t.mountV(newFile(), lib.Source()) // @source(mountbyresult)
	r.v = "x"
	lib.Sink(t.v) // @sink(none)
}

func MountedByReceiver() {
	t := &mtab{}
	r := t.mountV(newFile(), lib.Source()) // @source(mountbyreceiver)
	t.v = "x"
	lib.Sink(r.v) // @sink(none)
}

func KeptByResult() {
	t := &mtab{}
	r := t.keep(newFile(), lib.Source()) // @source(keptbyresult)
	r.v = "x"
	lib.Sink(t.v) // @sink(none)
}

func AddedOneByResult() {
	t := &mtab{}
	r := t.addOne(newFile(), lib.Source()) // @source(addonebyresult)
	r.v = "x"
	lib.Sink(t.v) // @sink(none)
}

// chain appends at the end of a list of itself, and returns the one it was called on.
type chain struct {
	v    string
	next *chain
	ents []ent
}

func (t *chain) add(n node, v string) *chain {
	t.v = v
	if v == "l" {
		t.next.add(n, v)
	} else {
		t.ents = append(t.ents, ent{"a", n})
	}
	return t
}

func RecursiveReturned() {
	t := &chain{}
	r := t.add(newFile(), lib.Source()) // @source(recret)
	lib.Sink(r.v)                       // @sink(recret)
}

func RecursiveByReceiver() {
	t := &chain{}
	r := t.add(newFile(), lib.Source()) // @source(recbyreceiver)
	t.v = "x"
	lib.Sink(r.v) // @sink(none)
}

func RecursiveByResult() {
	t := &chain{}
	r := t.add(newFile(), lib.Source()) // @source(recbyresult)
	r.v = "x"
	lib.Sink(t.v) // @sink(none)
}

// The elements of a list that is the receiver are not told apart, whether the method appends or forwards.
type list []*dir

func (l list) addAt(i int, n node) { l[i].add("a", n) }

func ForwardedElement() {
	l := list{&dir{}, &dir{}}
	a, b := newFile(), newFile()
	l.addAt(0, a)
	l.addAt(1, b)
	l[0].open(0).meta().set("k", lib.Source()) // @source(forwardedelem)
	lib.Sink(b.mt.m["k"])                      // @sink(none)
}
