// Package retparam: a function that returns a parameter or its receiver itself hands back that object, so what is written
// through the result is written to what was passed. A copy and another object are not it.
package retparam

import "example.com/cases/lib"

type obj struct {
	a, b string
	next *obj
}

func (o *obj) with(v string) *obj { o.a = v; return o }

func (o *obj) self() *obj { return o }

func (o *obj) again() *obj { return o.self() }

func pick(c bool, x, y *obj) *obj {
	if c {
		return x
	}
	return y
}

func (o *obj) orNew(c bool) *obj {
	if c {
		return o
	}
	return &obj{}
}

func (o *obj) mixed(c bool) *obj {
	x := &obj{}
	if c {
		x = o
	}
	return x
}

func (o *obj) outer(c bool) *obj { return o.orNew(c) }

func (o *obj) nilOr(c bool) (*obj, error) {
	if c {
		return nil, nil
	}
	return o, nil
}

func loop(o *obj, n int) *obj {
	for range n {
		o = o.self()
	}
	return o
}

func (o *obj) recurse(n int) *obj {
	if n > 0 {
		return o.recurse(n - 1)
	}
	return o
}

func (o *obj) clone() *obj { c := *o; return &c }

func (o *obj) child() *obj { return &obj{next: o} }

func (o *obj) second() *obj { return o.next }

func Chain() {
	o := &obj{}
	o.with("x").with(lib.Source()) // @source(chain)
	lib.Sink(o.a)                  // @sink(chain)
	lib.Sink(o.b)                  // @sink(none)
}

func TwoLevels() {
	o := &obj{}
	o.again().b = lib.Source() // @source(levels)
	lib.Sink(o.b)              // @sink(levels)
}

func Either(c bool) {
	x, y, z := &obj{}, &obj{}, &obj{}
	pick(c, x, y).a = lib.Source() // @source(either)
	lib.Sink(x.a)                  // @sink(either)
	lib.Sink(y.a)                  // @sink(either)
	lib.Sink(z.a)                  // @sink(none)
}

func OrNew(c bool) {
	o := &obj{}
	n := o.orNew(c)
	n.a = lib.Source() // @source(ornew)
	lib.Sink(o.a)      // @sink(ornew)
	lib.Sink(n.a)      // @sink(ornew)
}

func Mixed(c bool) {
	o := &obj{}
	o.mixed(c).a = lib.Source() // @source(mixed)
	lib.Sink(o.a)               // @sink(mixed)
}

func Outer(c bool) {
	o := &obj{}
	o.outer(c).a = lib.Source() // @source(outer)
	lib.Sink(o.a)               // @sink(outer)
}

func NilOr(c bool) {
	o := &obj{}
	n, _ := o.nilOr(c)
	n.a = lib.Source() // @source(nilor)
	lib.Sink(o.a)      // @sink(nilor)
}

func Loop() {
	o := &obj{}
	loop(o, 3).a = lib.Source() // @source(loop)
	lib.Sink(o.a)               // @sink(loop)
}

func Recursion() {
	o := &obj{}
	o.recurse(3).a = lib.Source() // @source(recurse)
	lib.Sink(o.a)                 // @sink(recurse)
}

// What is returned instead of the receiver is in the result's own object.
func (o *obj) orLoaded(c bool) *obj {
	if c {
		return o
	}
	return &obj{a: lib.Source()} // @source(orloaded)
}

func OrLoaded(c bool) {
	o := &obj{}
	n := o.orLoaded(c)
	lib.Sink(n.a) // @sink(orloaded)
}

func (o *obj) loaded() *obj { return o }

// A row of the rules speaks of what the call returns: it is kept.
func Row() {
	o := &obj{}
	n := o.loaded() // @source(row)
	lib.Sink(n.a)   // @sink(row)
}

// A rule speaks of the parameter that is handed back: what it says is in the result.
func handle(o *obj) *obj { return o } // @source(param)

func Param() {
	o := &obj{}
	n := handle(o)
	lib.Sink(n.a) // @sink(param)
}

func tagged(o *obj, s string) *obj { return o }

func second(x, y *obj) *obj { return y }

// A call of a function value is a call of the function: its operands are the arguments, not the value that is called.
func FuncVar() {
	f := handBack
	o := &obj{a: lib.Source()} // @source(funcread)
	lib.Sink(f(o).a)           // @sink(funcread)
	p := &obj{}
	f(p).b = lib.Source() // @source(funcwrite)
	lib.Sink(p.b)         // @sink(funcwrite)
}

func handBack(o *obj) *obj { return o }

func MethodValue() {
	o := &obj{a: lib.Source()} // @source(methodvalue)
	f := o.self
	lib.Sink(f().a) // @sink(methodvalue)
	g := (*obj).self
	p := &obj{}
	g(p).b = lib.Source() // @source(methodexpr)
	lib.Sink(p.b)         // @sink(methodexpr)
}

func Literal() {
	f := func(p *obj) *obj { return p }
	o := &obj{}
	f(o).a = lib.Source() // @source(literal)
	lib.Sink(o.a)         // @sink(literal)
}

var hook = func(p *obj) *obj { return p }

func Hook() {
	o := &obj{a: lib.Source()} // @source(hook)
	lib.Sink(hook(o).a)        // @sink(hook)
}

type holder struct{ f func(*obj) *obj }

func Held() {
	h := &holder{f: handBack}
	o := &obj{a: lib.Source()} // @source(held)
	lib.Sink(h.f(o).a)         // @sink(held)
}

func Second() {
	f := second
	x, y := &obj{}, &obj{}
	f(x, y).a = lib.Source() // @source(second)
	lib.Sink(y.a)            // @sink(second)
	lib.Sink(x.a)            // @sink(none)
}

// Through an interface the receiver is what the interface value points to, not the value itself.
type selfer interface{ self() *obj }

func selfOf(i selfer) *obj { return i.self() }

type boxed struct{ i selfer }

func Interface() {
	o := &obj{a: lib.Source()} // @source(iface)
	var i selfer = o
	lib.Sink(i.self().a)  // @sink(iface)
	lib.Sink(selfOf(o).a) // @sink(iface)
}

func InterfaceField() {
	o := &obj{a: lib.Source()} // @source(ifacefield)
	x := &boxed{i: o}
	lib.Sink(x.i.self().a)  // @sink(ifacefield)
	lib.Sink(selfOf(x.i).a) // @sink(ifacefield)
}

func InterfaceValue() {
	o := &obj{a: lib.Source()} // @source(ifacevalue)
	var i selfer = o
	f := i.self
	lib.Sink(f().a) // @sink(ifacevalue)
	g := selfer.self
	lib.Sink(g(o).a) // @sink(ifacevalue)
}

func InterfaceWrite() {
	o, p := &obj{}, &obj{}
	var i selfer = o
	i.self().a = lib.Source() // @source(ifacewrite)
	lib.Sink(o.a)             // @sink(ifacewrite)
	lib.Sink(p.a)             // @sink(none)
}

// What a row carries into the result is kept.
func Carried() {
	o := &obj{}
	s := lib.Source()        // @source(carried)
	lib.Sink(tagged(o, s).b) // @sink(carried)
}

func CarriedByValue() {
	f := tagged
	o := &obj{}
	s := lib.Source()   // @source(carriedvalue)
	lib.Sink(f(o, s).b) // @sink(carriedvalue)
}

var shared = &obj{}

// A result is not said to be what a package variable points to.
func Global() {
	p := shared.self()
	p.a = lib.Source() // @source(global)
	lib.Sink(p.a)      // @sink(global)
	lib.Sink(shared.a) // @sink(none)
}

func Copy() {
	o := &obj{}
	o.clone().a = lib.Source()
	lib.Sink(o.a) // @sink(none)
}

func Other() {
	o := &obj{next: &obj{}}
	o.child().a = lib.Source()
	lib.Sink(o.a) // @sink(none)
}

func Field() {
	o := &obj{next: &obj{}}
	o.second().a = lib.Source() // @source(field)
	lib.Sink(o.next.a)          // @sink(field)
	lib.Sink(o.a)               // @sink(none)
}
