// The fixture of fieldvalues_test.go: each "ask" comment says what the walk is to answer for the field of the object
// of type X (or Y) that its line makes: the types and functions it may hold, or "untraced" and a part of the reason.
// What the field holds when the program runs is always in the list.
package main

import (
	"reflect"
	"sort"
	"sync"
	"unsafe"
)

type Out interface{ E(string) }

type A struct{}

func (A) E(string) {}

type B struct{}

func (B) E(string) {}

type P struct{ n int }

func (*P) E(string) {}

type M struct{ A }

type X struct {
	opt struct{ v bool }
	out Out
	fn  func(string)
	n   int

	// one field for each kind of type that nil or a zero value is stored in
	ptr   *int
	done  func()
	list  []int
	val   any
	err   error
	lit   interface{ E(string) }
	value B
	array [1]B
}

func (x *X) Add(s string)  { x.out.E(s) }
func (x *X) Open(o Out)    { x.out = o }
func (x *X) set()          { x.out = B{} }
func (x *X) Run()          { x.out = B{} }
func (x X) copySet()       { x.out = B{} }
func plain(string)         {}
func other(string)         {}
func cond() bool           { return len("") == 0 }
func sinkAny(v any)        {}
func keepAll(x ...*X) []*X { return x }

// The stores that are all seen.

func literal() {
	a := &X{out: A{}} // ask out: A
	b := &X{out: B{}} // ask out: B
	a.Add("a")
	b.Add("b")
}

func newX(o Out) *X    { return &X{out: o} }
func newDeep(o Out) *X { return newX(o) }

func constructors() {
	a := newX(A{})    // ask out: A
	b := newDeep(B{}) // ask out: B
	a.Add("a")
	b.Add("b")
}

func setter() {
	a := &X{} // ask out: A B
	a.Open(A{})
	a.Open(B{})
	a.Add("a")
}

func pointerAndEmbedded() {
	a := &X{out: &P{}} // ask out: *P
	b := &X{out: M{}}  // ask out: M
	a.Add("a")
	b.Add("b")
}

func funcValues() {
	a := &X{fn: plain}           // ask fn: plain
	b := &X{fn: func(string) {}} // ask fn: funcValues$1
	c := &X{fn: A{}.E}           // ask fn: E$bound
	d := &X{fn: plain}           // ask fn: other plain
	d.fn = other
	a.fn("a")
	b.fn("b")
	c.fn("c")
	d.fn("d")
}

func nothing() {
	a := &X{}         // ask out:
	b := &X{out: nil} // ask out:
	a.Add("a")
	b.Add("b")
}

// a method value handed on reads the field, and does not write it
func methodValue() {
	a := &X{out: A{}} // ask out: A
	dump(a.out.E)
}

func dump(w func(string)) { w("") }

func load(x *X) { x.Add("a") }
func mid(x *X)  { load(x) }

func loaded() {
	a := &X{out: A{}} // ask out: A
	mid(a)
	go load(a)
	defer load(a)
}

func otherField() {
	a := &X{out: A{}} // ask out: A
	if a.opt.v {
		a.n++
	}
	p := &a.opt
	p.v = true
}

// a read of the whole object is a copy: writes of the copy do not reach the object
func copied() {
	a := &X{out: A{}} // ask out: A
	c := *a
	c.out = B{}
	a.copySet()
	sinkInt(c.n)
}

func sinkInt(int) {}

// Every store is seen, through another name, in a function, a method or a closure of the object.

func twice() {
	a := &X{out: A{}} // ask out: A B
	a.Open(B{})
}

func swap(x *X) { x.out = B{} }

func callee() {
	a := &X{out: A{}} // ask out: A B
	swap(a)
}

func s1(x *X) { s2(x) }
func s2(x *X) { s3(x) }
func s3(x *X) { x.out = B{} }

func calleeDeep() {
	a := &X{out: A{}} // ask out: A B
	s1(a)
}

func goAndDefer() {
	a := &X{out: A{}} // ask out: A B
	b := &X{out: A{}} // ask out: A B
	go swap(a)
	defer swap(b)
}

func id(x *X) *X { return x }

func returned() {
	a := &X{out: A{}} // ask out: A B
	id(a).out = B{}
}

// the same call returns the object to two callers: a write through either is seen
func inner(x *X) *X  { return x }
func helper(x *X) *X { return inner(x) }
func first(x *X)     { helper(x) }
func second(x *X)    { helper(x).out = B{} }
func twoCallers() {
	a := &X{out: A{}} // ask out: A B
	first(a)
	second(a)
}

func phi() {
	a := &X{out: A{}} // ask out: A B
	b := &X{out: A{}} // ask out: A B
	c := a
	if cond() {
		c = b
	}
	c.out = B{}
}

func set(x *X, o Out) { x.out = o }

func nilArgument() {
	a := &X{} // ask out: A
	set(a, nil)
	set(a, A{})
}

func compared() {
	a := &X{out: A{}} // ask out: A
	b := &X{}         // ask out:
	if a == b {
		a.Add("a")
	}
}

func parameter() {
	a := &X{out: A{}} // ask out: A B
	set(a, B{})
}

func boundSet() {
	a := &X{out: A{}} // ask out: A B
	f := a.set
	f()
}

type Runner interface{ Run() }

func throughInterface() {
	a := &X{out: A{}} // ask out: A B
	var r Runner = a
	r.Run()
}

func asserted() {
	a := &X{out: A{}} // ask out: A B
	var v any = a
	v.(*X).out = B{}
}

func pick(x *X) *X {
	if cond() {
		return x
	}
	return &X{out: B{}}
}

func mayBeAnother() {
	a := &X{out: A{}} // ask out: A
	b := pick(a)      // ask out: A B
	b.Add("b")
}

// A value the walk cannot tell.

func anyOut() Out {
	if cond() {
		return A{}
	}
	return B{}
}

func unknownValue() {
	a := &X{out: A{}} // ask out: untraced the type of a stored value
	set(a, anyOut())
}

func phiValue() {
	var o Out = A{}
	if cond() {
		o = B{}
	}
	a := &X{out: o} // ask out: untraced the type of a stored value
	a.Add("a")
}

func passedIn(o Out) {
	a := &X{out: o} // ask out: untraced the type of a stored value
	a.Add("a")
}

// In the body of a generic function, a type parameter is no type; each instance of the function tells its own.

type Wrap[T Out] struct{}

func (Wrap[T]) E(string) {}

func generic[T Out]() {
	a := &X{out: Wrap[T]{}} // ask-generic out: untraced the type of a stored value
	a.Add("a")
}

func instances() {
	generic[A]()
}

// An object that is not made where the walk starts.

func merged() {
	a := &X{out: A{}}
	b := &X{out: B{}}
	c := a
	if cond() {
		c = b
	}
	ask(c) // ask out: untraced not made in what is walked
}

func ask(x *X) {}

func newOrNil() *X {
	if cond() {
		return nil
	}
	return &X{out: A{}}
}

func nilConstructor() {
	a := newOrNil() // ask out: untraced not made in what is walked
	a.Add("a")
}

func never() *X { panic("") }

func noReturn() {
	a := never() // ask out: untraced returns nothing
	a.Add("a")
}

var maker = newX

func valueConstructor() {
	a := maker(A{}) // ask out: untraced not made in what is walked
	a.Add("a")
}

// An object that may be handed to what is not walked.

var global *X

func toGlobal() {
	a := &X{out: A{}} // ask out: untraced a use that is not followed
	global = a
	global.out = B{}
}

type H struct{ x *X }

func poke(h *H) { h.x.out = B{} }

func holder() {
	a := &X{out: A{}} // ask out: untraced stored in a field
	h := &H{x: a}
	poke(h)
}

type W struct{ *X }

func (w W) set() { w.out = B{} }

func holderCopied() {
	a := &X{out: A{}} // ask out: untraced stored in a field
	o := W{a}
	o.set()
}

func holderSent() {
	a := &X{out: A{}} // ask out: untraced stored in a field
	c := make(chan W, 1)
	c <- W{a}
	(<-c).out = B{}
}

func library() *X {
	a := &X{out: A{}} // ask out: untraced returned
	return a
}

func ctorKeeps(o Out) *X {
	x := &X{out: o} // ask out: untraced a use that is not followed
	global = x
	return x
}

func ctorEscapes() {
	a := ctorKeeps(A{}) // ask out: untraced a use that is not followed
	global.out = B{}
	a.Add("a")
}

func inSlice() {
	a := &X{out: A{}} // ask out: untraced a use that is not followed
	for _, x := range keepAll(a) {
		x.out = B{}
	}
}

func onChannel() {
	a := &X{out: A{}} // ask out: untraced no body
	c := make(chan *X, 1)
	c <- a
	(<-c).out = B{}
}

func thrown() {
	a := &X{out: A{}} // ask out: untraced a use that is not followed
	panic(a)
}

func overwritten() {
	a := &X{out: A{}} // ask out: untraced a use that is not followed
	b := &X{out: B{}} // ask out: B
	*a = *b
}

func captured() {
	a := &X{out: A{}} // ask out: untraced a use that is not followed
	f := func() { a.out = B{} }
	f()
}

func fieldAddress() {
	a := &X{out: A{}} // ask out: untraced address
	p := &a.out
	*p = B{}
}

func addressOfAnother() {
	a := &X{out: A{}} // ask out: A
	n := &a.n
	sinkInt(*n)
}

func neighbourAddress() {
	a := &X{out: A{}} // ask out: untraced the address of a field is converted
	p := (*Out)(unsafe.Add(unsafe.Pointer(&a.opt), unsafe.Offsetof(a.out)))
	*p = B{}
}

func toUnsafe() {
	a := &X{out: A{}} // ask out: untraced converted to another type
	sinkPointer(unsafe.Pointer(a))
}

func sinkPointer(unsafe.Pointer) {}

func reflected() {
	a := &X{out: A{}} // ask out: untraced
	reflect.ValueOf(a).Elem()
}

func (x *X) Len() int           { return 2 }
func (x *X) Less(i, j int) bool { return true }
func (x *X) Swap(i, j int)      { x.out = B{} }

func stdSort() {
	a := &X{out: A{}} // ask out: untraced
	sort.Sort(a)
}

// a method value is only called by whoever has it, and what the method stores is seen
func stdOnce() {
	a := &X{out: A{}} // ask out: A B
	var o sync.Once
	o.Do(a.set)
}

func toAny() {
	a := &X{out: A{}} // ask out: untraced
	sinkAny(struct{ x *X }{a})
}

type Setter interface{ Set(x *X) }
type SB struct{}

func (SB) Set(x *X) { x.out = B{} }

func apply(s Setter, x *X) { s.Set(x) }

func interfaceArgument() {
	a := &X{out: A{}} // ask out: untraced through an interface
	apply(SB{}, a)
}

func call(f func(*X), x *X) { f(x) }

func functionValue() {
	a := &X{out: A{}} // ask out: untraced a call of a function value
	call(func(x *X) { x.out = B{} }, a)
}

func forever(x *X, n int) {
	if n > 0 {
		forever(x, n-1)
	}
}

func recursion() {
	a := &X{out: A{}} // ask out: untraced too many calls
	forever(a, 3)
}

func zeroValues() {
	a := &X{}
	a.ptr, a.done, a.list = nil, nil, nil
	a.val, a.err, a.lit = nil, nil, nil
	a.value = B{}
	a.array = [1]B{}
}

type Y[T Out] struct{ out T }

func zeroInField() {
	a := &Y[B]{out: B{}}
	a.out.E("a")
}

func zeroOfParameter[T Out]() {
	var z T
	a := &Y[T]{out: z}
	a.out.E("a")
}

func zeroInstances() { zeroOfParameter[B]() }

// A nil of a type with a name is a value of it: a method is called with it as its receiver.
type NM map[string]int

func (NM) E(string) {}

type NF func()

func (NF) E(string) {}

func typedNils() {
	a := &Y[*P]{out: nil}
	a.out.E("a")
	b := &Y[NM]{out: nil}
	b.out.E("b")
	c := &Y[NF]{out: nil}
	c.out.E("c")
}

// The zero value of a type written by an alias is of the type behind it.
type AL = B

type Z struct{ out AL }

func zeroOfAlias() {
	a := &Z{out: AL{}}
	a.out.E("a")
}

func main() {}
