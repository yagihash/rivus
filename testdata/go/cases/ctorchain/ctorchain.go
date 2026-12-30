package ctorchain

import "example.com/cases/lib"

// A function that hands back what a constructor made: what the constructor's result holds is held by its result too, so a write
// through it is a write to what the caller put in.

type obj struct{ a string }

type setter struct{ o *obj }

func (x *setter) Put(s string) { x.o.a = s }

type Putter interface{ Put(s string) }

type box struct{ s *setter }

func newSetter(o *obj) *setter { return &setter{o} }
func returned(o *obj) *setter  { return newSetter(o) }
func held(o *obj) *setter {
	x := newSetter(o)
	return x
}
func withError(o *obj) (*setter, error) {
	x := newSetter(o)
	return x, nil
}
func third(o *obj) *setter     { return returned(o) }
func wrap(s *setter) *box      { return &box{s} }
func wrapped(o *obj) *box      { return wrap(newSetter(o)) }
func wrappedTwice(o *obj) *box { return wrapped(o) }

func newPutter(o *obj) Putter      { return &setter{o} }
func returnedPutter(o *obj) Putter { return newPutter(o) }

// the constructor ignores one of what it is given
func second(_, b *obj) *setter { return newSetter(b) }

// the result of the constructor is dropped
func dropped(a, b *obj) *setter {
	newSetter(a)
	return newSetter(b)
}

// a chain of boxes as long as it is asked for: the aliases of the summary are bounded
type link struct {
	next *link
	o    *obj
}

func chain(o *obj, n int) *link {
	if n == 0 {
		return &link{o: o}
	}
	return &link{next: chain(o, n-1)}
}

func passed(o *obj, n int) *link {
	if n == 0 {
		return &link{o: o}
	}
	return passed(o, n-1)
}

// objects held deeper than an alias is told: the write through the innermost field is not followed, and that is noted (the
// sixth object is the first whose own cell is over the depth, the seventh is not gone into)
type l1 struct{ x *setter }
type l2 struct{ x *l1 }
type l3 struct{ x *l2 }
type l4 struct{ x *l3 }
type l5 struct{ x *l4 }
type l6 struct{ x *l5 }
type l7 struct{ x *l6 }

func sixDeep(o *obj) *l6 {
	x0 := newSetter(o)
	x1 := &l1{x0}
	x2 := &l2{x1}
	x3 := &l3{x2}
	x4 := &l4{x3}
	x5 := &l5{x4}
	x6 := &l6{x5}
	return x6
}

func sevenDeep(o *obj) *l7 {
	x0 := newSetter(o)
	x1 := &l1{x0}
	x2 := &l2{x1}
	x3 := &l3{x2}
	x4 := &l4{x3}
	x5 := &l5{x4}
	x6 := &l6{x5}
	x7 := &l7{x6}
	return x7
}

func ofReturned() {
	o := &obj{}
	returned(o).Put(lib.Source()) // @source(returned)
	lib.Sink(o.a)                 // @sink(returned)
}

func ofHeld() {
	o := &obj{}
	held(o).Put(lib.Source()) // @source(held)
	lib.Sink(o.a)             // @sink(held)
}

func ofWithError() {
	o := &obj{}
	x, _ := withError(o)
	x.Put(lib.Source()) // @source(witherror)
	lib.Sink(o.a)       // @sink(witherror)
}

func ofThird() {
	o := &obj{}
	third(o).Put(lib.Source()) // @source(third)
	lib.Sink(o.a)              // @sink(third)
}

func ofWrapped() {
	o := &obj{}
	wrappedTwice(o).s.Put(lib.Source()) // @source(wrapped)
	lib.Sink(o.a)                       // @sink(wrapped)
}

func ofPutter() {
	o := &obj{}
	returnedPutter(o).Put(lib.Source()) // @source(putter)
	lib.Sink(o.a)                       // @sink(putter)
}

func ofPassed() {
	o := &obj{}
	passed(o, 3).o.a = lib.Source() // @source(passed)
	lib.Sink(o.a)                   // @sink(passed)
}

func ofChain() {
	o := &obj{}
	chain(o, 1).next.o.a = lib.Source() // @source(chain)
	lib.Sink(o.a)                       // @sink(chain)
}

func otherObject() {
	a, b := &obj{}, &obj{}
	second(a, b).Put(lib.Source())
	lib.Sink(a.a)
}

func constant() {
	o := &obj{}
	returned(o).Put("constant")
	lib.Sink(o.a)
}

func droppedResult() {
	a, b := &obj{}, &obj{}
	dropped(a, b).Put(lib.Source())
	lib.Sink(a.a)
}

// by value: the struct that a constructor made is handed on
type pair struct {
	o *obj
	n int
}

func newPair(o *obj) pair    { return pair{o: o} }
func handedPair(o *obj) pair { return newPair(o) }
func heldPair(o *obj) pair {
	p := newPair(o)
	return p
}

func ofPair() {
	o := &obj{}
	handedPair(o).o.a = lib.Source() // @source(pair)
	lib.Sink(o.a)                    // @sink(pair)
}

func ofHeldPair() {
	o := &obj{}
	p := heldPair(o)
	p.o.a = lib.Source() // @source(heldpair)
	lib.Sink(o.a)        // @sink(heldpair)
}

// changed in its variable before it is handed on, and put into another struct
func changedPair(o *obj) pair {
	p := newPair(o)
	p.n = 1
	return p
}

type nest struct{ p pair }

func nestedPair(o *obj) nest { return nest{newPair(o)} }

func ofChangedPair() {
	o := &obj{}
	p := changedPair(o)
	p.o.a = lib.Source() // @source(changedpair)
	lib.Sink(o.a)        // @sink(changedpair)
}

func ofNestedPair() {
	o := &obj{}
	n := nestedPair(o)
	n.p.o.a = lib.Source() // @source(nestedpair)
	lib.Sink(o.a)          // @sink(nestedpair)
}

// an interface parameter that is handed on to the constructor
type writer struct{ p Putter }

func newWriter(p Putter) *writer    { return &writer{p} }
func handedWriter(p Putter) *writer { return newWriter(p) }

func ofWriter() {
	o := &obj{}
	handedWriter(&setter{o}).p.Put(lib.Source()) // @source(writer)
	lib.Sink(o.a)                                // @sink(writer)
}

func secondPair(_, b *obj) pair { return newPair(b) }

func otherPair() {
	a, b := &obj{}, &obj{}
	secondPair(a, b).o.a = lib.Source()
	lib.Sink(a.a)
}
