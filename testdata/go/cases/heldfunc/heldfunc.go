// Package heldfunc calls a function value read from a field, and a method value that binds the value of a field or of
// a parameter. Each scenario function passes a source of its own to such a call. One whose name ends in C can only run
// A there. One that ends in F may run B too, and must keep the flow to it.
package heldfunc

import "example.com/cases/lib"

type Out interface{ Put(s string) }

type A struct{}

func (A) Put(s string) { lib.Sink(s) }

type B struct{}

func (B) Put(s string) { lib.Sink(s) }

type Fx struct{ f func(string) }

func (x *Fx) Add(s string) { x.f(s) }

type Ix struct{ out Out }

func (x *Ix) Flush(s string) { dump(s, x.out.Put) }

func (x *Ix) Direct(s string) {
	f := x.out.Put
	f(s)
}

func (x *Ix) Relayed(s string) { relay(s, x.out.Put) }

func dump(s string, w func(string))  { w(s) }
func relay(s string, w func(string)) { dump(s, w) }

// other holds B in every way, so that B is a candidate of every call.
func other() {
	(&Fx{f: B{}.Put}).Add("k")
	b := &Ix{out: B{}}
	b.Flush("k")
	b.Direct("k")
	b.Relayed("k")
	dump("k", B{}.Put)
	flushTo(B{}, "k")
}

func funcFieldC() {
	a := &Fx{f: A{}.Put}
	a.Add(lib.Source())
}

func newFx(f func(string)) *Fx { return &Fx{f: f} }

func funcFieldConstructorC() {
	newFx(B{}.Put).Add("k")
	newFx(A{}.Put).Add(lib.Source())
}

func search(x *Fx, s string) { x.Add(s) }
func outer(x *Fx, s string)  { search(x, s) }

func funcFieldPassedOnC() {
	a := &Fx{f: A{}.Put}
	outer(a, lib.Source())
}

func funcFieldTwiceF() {
	a := &Fx{f: A{}.Put}
	a.f = B{}.Put
	a.Add(lib.Source())
}

var global *Fx

func funcFieldGlobalF() {
	a := &Fx{f: A{}.Put}
	global = a
	global.f = B{}.Put
	a.Add(lib.Source())
}

// A function converted to a type with a name is told by its type only.
type handler func(string)

func funcFieldNamedF() {
	a := &Fx{f: A{}.Put}
	a.f = handler(B{}.Put)
	a.Add(lib.Source())
}

func pick() func(string) {
	if lib.Source() == "" {
		return A{}.Put
	}
	return B{}.Put
}

func funcFieldNotToldF() {
	a := &Fx{f: pick()}
	a.Add(lib.Source())
}

func funcFieldNothingStoredF() {
	a := &Fx{}
	a.Add(lib.Source())
}

func methodValueC() {
	a := &Ix{out: A{}}
	a.Flush(lib.Source())
}

func methodValueMadeC() {
	a := &Ix{out: A{}}
	dump(lib.Source(), a.out.Put)
}

func methodValueDirectC() {
	a := &Ix{out: A{}}
	a.Direct(lib.Source())
}

func methodValueRelayedC() {
	a := &Ix{out: A{}}
	a.Relayed(lib.Source())
}

func flushTo(o Out, s string) { dump(s, o.Put) }

func methodValueParamC() {
	flushTo(A{}, lib.Source())
}

func methodValueKnownC() {
	var o Out = A{}
	dump(lib.Source(), o.Put)
}

func methodValueTwiceF() {
	a := &Ix{out: A{}}
	a.out = B{}
	a.Flush(lib.Source())
}

func methodValueMadeTwiceF() {
	a := &Ix{out: A{}}
	a.out = B{}
	dump(lib.Source(), a.out.Put)
}

func pickOut() Out {
	if lib.Source() == "" {
		return A{}
	}
	return B{}
}

func methodValueNotToldF() {
	flushTo(pickOut(), lib.Source())
}

// A value that is one of two method values.
func methodValueMergedF() {
	a := &Ix{out: A{}}
	b := &Ix{out: B{}}
	w := a.out.Put
	if lib.Source() == "" {
		w = b.out.Put
	}
	dump(lib.Source(), w)
}

// Keeper has one place that makes a method value of it, so that the call below is bound to what that place binds.
type Keeper interface{ Keep(s string) }

type KA struct{}

func (KA) Keep(s string) { A{}.Put(s) }

type KB struct{}

func (KB) Keep(s string) { B{}.Put(s) }

var kept func(string)

// keep calls the method value that the call before made, not the one it makes.
func keep(x Keeper, s string) {
	w := x.Keep
	old := kept
	kept = w
	if old != nil {
		old(s)
	}
}

func methodValueKeptF() {
	keep(KB{}, "k")
	keep(KA{}, lib.Source())
}

// Run calls every scenario.
func Run() {
	other()
	funcFieldC()
	funcFieldConstructorC()
	funcFieldPassedOnC()
	funcFieldTwiceF()
	funcFieldGlobalF()
	funcFieldNamedF()
	funcFieldNotToldF()
	funcFieldNothingStoredF()
	methodValueC()
	methodValueMadeC()
	methodValueDirectC()
	methodValueRelayedC()
	methodValueParamC()
	methodValueKnownC()
	methodValueTwiceF()
	methodValueMadeTwiceF()
	methodValueNotToldF()
	methodValueMergedF()
	methodValueKeptF()
}
