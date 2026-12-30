package resultholds

import "example.com/cases/lib"

// What a result holds is read from the cells of the result, however the function filled them: not only its own stores of a
// parameter, but what a constructor that it called put there, taken apart and put into another object.

type obj struct{ a string }

type inner struct{ o *obj }

type box struct{ o *obj }

func (b *box) put(s string) { b.o.a = s }

func newInner(o *obj) *inner     { return &inner{o} }
func newInnerValue(o *obj) inner { return inner{o} }

func fieldOfResult(o *obj) *box {
	b := &box{}
	b.o = newInner(o).o
	return b
}

func rewrapped(o *obj) *box {
	x := newInner(o)
	return &box{x.o}
}

func rewrappedValue(o *obj) *box {
	x := newInnerValue(o)
	return &box{x.o}
}

func addressOfValue(o *obj) *inner {
	x := newInnerValue(o)
	return &x
}

func byValue(o *obj) box {
	x := newInner(o)
	return box{x.o}
}

func loaded(b *box) *box { return &box{b.o} }

// what an interface parameter is asserted to hold
func asserted(x any) *box { return &box{x.(*obj)} }

type holder struct{ v any }

func intoInterface(o *obj) *holder { return &holder{o} }

// the field is given another object before the result is returned: the flow is not there at run time, and the pointer_alias
// note says that it may not be
func replaced(o *obj) *box {
	b := &box{newInner(o).o}
	b.o = &obj{}
	return b
}

// a method says nothing of an object that it hands back by pointer
type factory struct{}

func (factory) make(o *obj) *box {
	b := &box{}
	b.o = newInner(o).o
	return b
}

// but it does of a struct that it hands back by value
func (factory) value(o *obj) box {
	x := newInner(o)
	return box{x.o}
}

// the object that the constructor was given is not the one that is returned
func another(o, p *obj) *box {
	newInner(o)
	return &box{p}
}

func inSlice(o *obj) []*obj { return []*obj{newInner(o).o} }

func ofFieldOfResult() {
	o := &obj{}
	fieldOfResult(o).put(lib.Source()) // @source(field)
	lib.Sink(o.a)                      // @sink(field)
}

func ofRewrapped() {
	o := &obj{}
	rewrapped(o).put(lib.Source()) // @source(rewrap)
	lib.Sink(o.a)                  // @sink(rewrap)
}

func ofRewrappedValue() {
	o := &obj{}
	rewrappedValue(o).put(lib.Source()) // @source(rewrapvalue)
	lib.Sink(o.a)                       // @sink(rewrapvalue)
}

func ofAddressOfValue() {
	o := &obj{}
	addressOfValue(o).o.a = lib.Source() // @source(address)
	lib.Sink(o.a)                        // @sink(address)
}

func ofByValue() {
	o := &obj{}
	x := byValue(o)
	x.o.a = lib.Source() // @source(byvalue)
	lib.Sink(o.a)        // @sink(byvalue)
}

func ofLoaded() {
	o := &obj{}
	loaded(&box{o}).put(lib.Source()) // @source(loaded)
	lib.Sink(o.a)                     // @sink(loaded)
}

func ofAsserted() {
	o := &obj{}
	asserted(o).put(lib.Source()) // @source(asserted)
	lib.Sink(o.a)                 // @sink(asserted)
}

func ofIntoInterface() {
	o := &obj{}
	intoInterface(o).v.(*obj).a = lib.Source() // @source(iface)
	lib.Sink(o.a)                              // @sink(iface)
}

func ofReplaced() {
	o := &obj{}
	replaced(o).put(lib.Source()) // @source(replaced)
	lib.Sink(o.a)                 // @sink(replaced)
}

func ofMethodValue() {
	o := &obj{}
	x := factory{}.value(o)
	x.o.a = lib.Source() // @source(methodvalue)
	lib.Sink(o.a)        // @sink(methodvalue)
}

func ofMethod() {
	o := &obj{}
	factory{}.make(o).put(lib.Source())
	lib.Sink(o.a)
}

func ofAnother() {
	o, p := &obj{}, &obj{}
	another(o, p).put(lib.Source())
	lib.Sink(o.a)
}

func ofSlice() {
	o := &obj{}
	inSlice(o)[0].a = lib.Source()
	lib.Sink(o.a)
}
