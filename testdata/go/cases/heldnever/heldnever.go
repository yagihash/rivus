// Package heldnever has the source and the sink of a call through a field below one function, so the flow is a finding
// of that function, which no caller judges. A scenario is a function with a source of its own, and what calls it. One
// whose name ends in C can only run A. One that ends in F may run B too, or has a caller that is not all seen, and
// must keep the flow to B. The package has no main; the program that uses it (app) has one.
package heldnever

import "example.com/cases/lib"

type Out interface{ Put(s string) }

type A struct{}

func (A) Put(s string) { lib.Sink(s) }

type B struct{}

func (B) Put(s string) { lib.Sink(s) }

type Ix struct{ out Out }

type Fn struct{ fn func(string) }

func sinkOfA(s string) { A{}.Put(s) }
func sinkOfB(s string) { B{}.Put(s) }

// others hold B, so that B is a candidate of every call.
func others() {
	b := &Ix{out: B{}}
	b.out.Put("k")
	g := &Fn{fn: sinkOfB}
	g.fn("k")
}

// Run calls every scenario.
func Run() {
	others()
	runLiteral()
	runConstructor()
	runTwoCalls()
	runClimb()
	runFuncField()
	runMethodValue()
	runGiven()
	runOneOfTwo()
	runReplaced()
	runRecursionSwap()
	runRecursion()
	runRecursionNew()
	runLibrary()
	runFuncValue(func(f func(*Ix)) { f(&Ix{out: B{}}) })
	runGo()
	runDefer()
	runMethod(loader{})
	runClosureCapture()()
	runForward()
	runHolderCopied()
	runConditionalMethodValue(true)
	runBothWays()
}

// --- decided: every call passes an object that holds A

func literalC(x *Ix) { x.out.Put(lib.Source()) }
func runLiteral()    { literalC(&Ix{out: A{}}) }

func newIx(o Out) *Ix       { return &Ix{out: o} }
func constructorC(x *Ix)    { x.out.Put(lib.Source()) }
func runConstructor()       { constructorC(newIx(A{})) }
func twoCallsC(x *Ix)       { x.out.Put(lib.Source()) }
func runTwoCalls()          { twoCallsC(&Ix{out: A{}}); twoCallsC(newIx(A{})) }
func climbC(x *Ix)          { x.out.Put(lib.Source()) }
func climbMid(x *Ix)        { climbC(x); climbC(x) }
func runClimb()             { climbMid(&Ix{out: A{}}) }
func funcFieldC(x *Fn)      { x.fn(lib.Source()) }
func runFuncField()         { funcFieldC(&Fn{fn: sinkOfA}) }
func methodValueC(x *Ix)    { emit(x.out.Put) }
func emit(w func(string))   { w(lib.Source()) }
func runMethodValue()       { methodValueC(&Ix{out: A{}}) }
func givenC(w func(string)) { w(lib.Source()) }
func runGiven()             { a := &Ix{out: A{}}; givenC(a.out.Put) }

// --- kept: one call passes B

func oneOfTwoF(x *Ix) { x.out.Put(lib.Source()) }
func runOneOfTwo()    { oneOfTwoF(&Ix{out: A{}}); oneOfTwoF(&Ix{out: B{}}) }

func replacedF(x *Ix) { x.out.Put(lib.Source()) }
func runReplaced() {
	a := &Ix{out: A{}}
	a.out = B{}
	replacedF(a)
}

func recursionSwapF(x, y *Ix, n int) {
	x.out.Put(lib.Source())
	if n > 0 {
		recursionSwapF(y, x, n-1)
	}
}
func runRecursionSwap() { recursionSwapF(&Ix{out: A{}}, &Ix{out: B{}}, 1) }

// (the walk of the object's uses stops in a recursion that passes the object on: nothing is decided)
func recursionF(x *Ix, n int) {
	x.out.Put(lib.Source())
	if n > 0 {
		recursionF(x, n-1)
	}
}
func runRecursion() { recursionF(&Ix{out: A{}}, 2) }

func recursionNewF(x *Ix, n int) {
	x.out.Put(lib.Source())
	if n > 0 {
		recursionNewF(&Ix{out: B{}}, n-1)
	}
}
func runRecursionNew() { recursionNewF(&Ix{out: A{}}, 1) }

// --- kept: not every call is seen

// LibraryF is called by the user of the package too.
func LibraryF(x *Ix) { x.out.Put(lib.Source()) }
func runLibrary()    { LibraryF(&Ix{out: A{}}) }

func funcValueF(x *Ix) { x.out.Put(lib.Source()) }
func runFuncValue(each func(func(*Ix))) {
	funcValueF(&Ix{out: A{}})
	each(funcValueF)
}

func goF(x *Ix) { x.out.Put(lib.Source()) }
func runGo()    { go goF(&Ix{out: A{}}) }

func deferF(x *Ix) { x.out.Put(lib.Source()) }
func runDefer()    { defer deferF(&Ix{out: A{}}) }

type loader struct{}

func (loader) methodF(x *Ix) { x.out.Put(lib.Source()) }

type loads interface{ methodF(*Ix) }

// a method is not decided: it may be called through an interface (here even a call with an object that holds A only)
func runMethod(l loads) { l.methodF(&Ix{out: A{}}) }

func deadRecursionF(x *Ix, n int) {
	x.out.Put(lib.Source())
	if n > 0 {
		deadRecursionF(x, n-1)
	}
}

func closureCaptureF(x *Ix) { x.out.Put(lib.Source()) }
func runClosureCapture() func() {
	a := &Ix{out: A{}}
	f := func() { closureCaptureF(a) }
	a.out = B{}
	return f
}

func forwardedF(x *Ix) { x.out.Put(lib.Source()) }

// Forward hands on what the user of the package gives.
func Forward(x *Ix) { forwardedF(x) }
func runForward()   { Forward(&Ix{out: A{}}) }

type holder struct{ ix *Ix }

func holderCopiedF(x *Ix) { x.out.Put(lib.Source()) }
func runHolderCopied() {
	a := &Ix{out: A{}}
	h := holder{a}
	p := h
	p.ix.out = B{}
	holderCopiedF(a)
}

func conditionalMethodValueF(w func(string)) { w(lib.Source()) }
func runConditionalMethodValue(c bool) {
	a, b := &Ix{out: A{}}, &Ix{out: B{}}
	w := a.out.Put
	if c {
		w = b.out.Put
	}
	conditionalMethodValueF(w)
}

// --- two ways to one place: the one through the field, and one that does not go through it

func bothWaysF(x *Ix, c bool) {
	v := lib.Source()
	x.out.Put(v)
	B{}.Put(v)
}
func runBothWays() { bothWaysF(&Ix{out: A{}}, true) }
