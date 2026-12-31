// Package setteralias: a setter puts a pointer it was given into a field of another object it was given, and the caller writes through
// that field: the write is to the object that was given. The same for a function (not a method) that puts it into an object that it
// makes and hands back by pointer, also inside another such object. A setter that only calls a setter, a setter given what a
// global pointer variable points to, a store into an element of a map that is itself the parameter, and a pointer put
// into an interface field are not followed. A store into an element of a slice that is the parameter is followed (the elements
// are not told apart).
package setteralias

import "example.com/cases/lib"

type O struct{ val string }

type B struct{ o *O }

func (b *B) set(o *O) { b.o = o }

func (b *B) write(s string) { b.o.val = s }

func newB(o *O) *B { return &B{o: o} }

func (b *B) setTwice(o *O) { b.set(o) }

type Outer struct{ in B }

func (w *Outer) set(o *O) { w.in.o = o }

type L struct{ list []*O }

func (l *L) put(o *O) { l.list[0] = o }

func Direct() {
	o, b := &O{}, &B{}
	b.set(o)
	b.o.val = lib.Source() // @source(direct)
	lib.Sink(o.val)        // @sink(direct)
}

func ByMethod() {
	o, b := &O{}, &B{}
	b.set(o)
	b.write(lib.Source()) // @source(method)
	lib.Sink(o.val)       // @sink(method)
}

func ByConstructor() {
	o := &O{}
	b := newB(o)
	b.o.val = lib.Source() // @source(ctor)
	lib.Sink(o.val)        // @sink(ctor)
}

func ByConstructorMethod() {
	o := &O{}
	b := newB(o)
	b.write(lib.Source()) // @source(ctormethod)
	lib.Sink(o.val)       // @sink(ctormethod)
}

type M struct{ m map[string]string }

func newM(m map[string]string) *M { return &M{m: m} }

func ByConstructorMap() {
	m := map[string]string{}
	c := newM(m)
	c.m["a"] = lib.Source() // @source(ctormap)
	lib.Sink(m["a"])        // @sink(ctormap)
}

// The object made holds another object: no flow.
func ConstructorOtherObject() {
	o, other := &O{}, &O{}
	b := newB(o)
	b.o.val = lib.Source()
	lib.Sink(other.val) // @sink(none)
}

func newCopyB(o *O) *B {
	c := *o
	return &B{o: &c}
}

// A copy was put in: no flow.
func ConstructorCopy() {
	o := &O{}
	b := newCopyB(o)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// The field was given another object before the write: as for the setter, the flow is still said.
func ConstructorReplaced() {
	o := &O{}
	b := newB(o)
	b.o = &O{}
	b.o.val = lib.Source() // @source(ctorreplaced)
	lib.Sink(o.val)        // @sink(ctorreplaced)
}

func (o *O) newB() *B { return &B{o: o} }

// Missed: a method says nothing of the object it makes.
func ByFactoryMethod() {
	o := &O{}
	b := o.newB()
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

type F struct{}

func (F) newB(o *O) *B { return &B{o: o} }

// Missed: also when what it holds is an argument.
func ByMethodArgument() {
	o := &O{}
	b := F{}.newB(o)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

type D struct{ b *B }

func newD(o *O) *D { return &D{b: newB(o)} }

func TwoConstructors() {
	o := &O{}
	d := newD(o)
	d.b.o.val = lib.Source() // @source(twoctors)
	lib.Sink(o.val)          // @sink(twoctors)
}

func newDLocal(o *O) *D {
	b := &B{o: o}
	return &D{b: b}
}

func Inside() {
	o := &O{}
	d := newDLocal(o)
	d.b.o.val = lib.Source() // @source(inside)
	lib.Sink(o.val)          // @sink(inside)
}

type N struct {
	next *N
	o    *O
}

// A constructor that calls itself ends: the paths of the aliases are bounded.
func newN(o *O, n int) *N {
	if n == 0 {
		return &N{o: o}
	}
	return &N{next: newN(o, n-1), o: o}
}

func Recursive() {
	o := &O{}
	l := newN(o, 3)
	l.next.o.val = lib.Source() // @source(recursive)
	lib.Sink(o.val)             // @sink(recursive)
}

// Missed: the alias of the setter that is called is not passed on.
func TwoSteps() {
	o, b := &O{}, &B{}
	b.setTwice(o)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

func Nested() {
	o, w := &O{}, &Outer{}
	w.set(o)
	w.in.o.val = lib.Source() // @source(nested)
	lib.Sink(o.val)           // @sink(nested)
}

func Element() {
	o, l := &O{}, &L{list: make([]*O, 1)}
	l.put(o)
	l.list[0].val = lib.Source() // @source(elem)
	lib.Sink(o.val)              // @sink(elem)
}

// Another object was put in: no flow.
func OtherObject() {
	o, other, b := &O{}, &O{}, &B{}
	b.set(other)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// The object was replaced before the write: the alias does not know the order of the two calls, so the flow is still said.
func Replaced() {
	o, other, b := &O{}, &O{}, &B{}
	b.set(o)
	b.set(other)
	b.o.val = lib.Source() // @source(replaced)
	lib.Sink(o.val)        // @sink(replaced)
}

var current = &O{}

// Missed: the object that a global pointer variable points to is not made an alias (it is often a sentinel).
func GlobalPointer() {
	b := &B{}
	b.set(current)
	b.o.val = lib.Source()
	lib.Sink(current.val) // @sink(none)
}

var variable O

func GlobalAddress() {
	b := &B{}
	b.set(&variable)
	b.o.val = lib.Source() // @source(address)
	lib.Sink(variable.val) // @sink(address)
}

var holder B

func IntoGlobal() {
	o := &O{}
	holder.set(o)
	holder.o.val = lib.Source() // @source(into)
	lib.Sink(o.val)             // @sink(into)
}

var empty = &O{}

// The sentinel was replaced before the write: what is written afterwards is not read out of the sentinel.
func Sentinel() {
	b := &B{}
	b.set(empty)
	b.set(&O{})
	b.o.val = lib.Source()
	lib.Sink(empty.val) // @sink(none)
}

func putList(l []*O, o *O) { l[0] = o }

// An element of a parameter that is itself the list is followed.
func ListParameter() {
	o, l := &O{}, make([]*O, 1)
	putList(l, o)
	l[0].val = lib.Source() // @source(listparam)
	lib.Sink(o.val)         // @sink(listparam)
}

func putMap(m map[string]*O, o *O) { m["k"] = o }

// Missed: an element of a map is not.
func MapParameter() {
	o, m := &O{}, map[string]*O{}
	putMap(m, o)
	m["k"].val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

type List []*O

func (l *List) put(o *O) { (*l)[0] = o }

// So is one of a list that the parameter points to.
func ListPointer() {
	o, l := &O{}, make(List, 1)
	l.put(o)
	l[0].val = lib.Source() // @source(listpointer)
	lib.Sink(o.val)         // @sink(listpointer)
}

type W interface{ Put(string) }

func (o *O) Put(s string) { o.val = s }

type IW struct{ w W }

func (i *IW) set(o *O) { i.w = o }

// Missed: a pointer put into an interface field is not followed.
func InterfaceField() {
	o, i := &O{}, &IW{}
	i.set(o)
	i.w.Put(lib.Source())
	lib.Sink(o.val) // @sink(none)
}

// The object in the interface field was replaced before the write: no flow.
func InterfaceReplaced() {
	o, x, i := &O{}, &O{}, &IW{}
	i.set(o)
	i.set(x)
	i.w.Put(lib.Source())
	lib.Sink(o.val) // @sink(none)
}

func newList(o *O) []*O { return []*O{o} }

// Missed: an element of a list or a map that is handed back is not followed.
func ReturnedList() {
	o := &O{}
	l := newList(o)
	l[0].val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}
