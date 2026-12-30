package forwardtype

import "example.com/cases/lib"

// An interface value that a function passes on unchanged keeps the type the caller gave it: the flows through the
// implementations of other types are left out, however many functions pass it on. Where the value may be another one
// by the time it is passed (a branch, an assignment, a closure or a pointer that writes the parameter), they stay.
// Every scenario has its own interface, so that the candidates of one do not add to another's.

// --- passed on once ---

type outOne interface{ E(s string) }

type aOne struct{}

func (aOne) E(s string) {
	lib.Sink(s) // @sink(one)
}

type bOne struct{}

func (bOne) E(s string) {
	lib.Sink(s) // @sink(none)
}

func headOne(o outOne, s string) { o.E(s) }

func serveOne(o outOne, s string) { headOne(o, s) }

func One() {
	serveOne(aOne{}, lib.Source()) // @source(one)
	serveOne(bOne{}, "-")
}

// --- passed on twice ---

type outTwo interface{ E(s string) }

type aTwo struct{}

func (aTwo) E(s string) {
	lib.Sink(s) // @sink(two)
}

type bTwo struct{}

func (bTwo) E(s string) {
	lib.Sink(s) // @sink(none)
}

func headTwo(o outTwo, s string) { o.E(s) }

func serveTwo(o outTwo, s string) { headTwo(o, s) }

func topTwo(s string, o outTwo) { serveTwo(o, s) }

func Two() {
	topTwo(lib.Source(), aTwo{}) // @source(two)
	topTwo("-", bTwo{})
}

// --- each caller's value reaches its own type ---

type outBoth interface{ E(s string) }

type aBoth struct{}

func (aBoth) E(s string) {
	lib.Sink(s) // @sink(both_a)
}

type bBoth struct{}

func (bBoth) E(s string) {
	lib.Sink(s) // @sink(both_b)
}

func headBoth(o outBoth, s string) { o.E(s) }

func serveBoth(o outBoth, s string) { headBoth(o, s) }

func Both() {
	serveBoth(aBoth{}, lib.Source()) // @source(both_a)
	serveBoth(bBoth{}, lib.Source()) // @source(both_b)
}

// --- two parameters passed on keep their own types ---

type outParams interface{ E(s string) }

type aParams struct{}

func (aParams) E(s string) {
	lib.Sink(s) // @sink(params)
}

type bParams struct{}

func (bParams) E(s string) {
	lib.Sink(s) // @sink(none)
}

func headParams(o outParams, s string) { o.E(s) }

func serveParams(o, p outParams, s, t string) {
	headParams(o, s)
	headParams(p, t)
}

func Params() {
	serveParams(aParams{}, bParams{}, lib.Source(), "-") // @source(params)
}

// --- another value on one way ---

type outBranch interface{ E(s string) }

type aBranch struct{}

func (aBranch) E(s string) {
	lib.Sink(s) // @sink(branch)
}

type bBranch struct{}

func (bBranch) E(s string) {
	lib.Sink(s) // @sink(branch)
}

func headBranch(o outBranch, s string) { o.E(s) }

func serveBranch(o outBranch, s string, c bool) {
	if c {
		o = bBranch{}
	}
	headBranch(o, s)
}

func Branch(c bool) {
	serveBranch(aBranch{}, lib.Source(), c) // @source(branch)
}

// --- assigned before it is passed ---

type outAssign interface{ E(s string) }

type aAssign struct{}

func (aAssign) E(s string) {
	lib.Sink(s) // @sink(none)
}

type bAssign struct{}

func (bAssign) E(s string) {
	lib.Sink(s) // @sink(assign)
}

func headAssign(o outAssign, s string) { o.E(s) }

func serveAssign(o outAssign, s string) {
	o = wrapAssign(o)
	headAssign(o, s)
}

func wrapAssign(outAssign) outAssign { return bAssign{} }

func Assign() {
	serveAssign(aAssign{}, lib.Source()) // @source(assign)
}

// --- assigned in the function that calls the method ---

type outHead interface{ E(s string) }

type aHead struct{}

func (aHead) E(s string) {
	lib.Sink(s) // @sink(head_branch)
}

type bHead struct{}

func (bHead) E(s string) {
	lib.Sink(s) // @sink(head_branch)
}

func headHead(o outHead, s string) { o.E(s) }

func swapHead(o outHead, s string, c bool) {
	if c {
		o = bHead{}
	}
	o.E(s)
}

func serveHead(o outHead, s string, c bool) { swapHead(o, s, c) }

func Head(c bool) {
	serveHead(aHead{}, lib.Source(), c) // @source(head_branch)
	headHead(aHead{}, "-")
}

// --- written by a closure ---

type outClosure interface{ E(s string) }

type aClosure struct{}

func (aClosure) E(s string) {
	lib.Sink(s) // @sink(closure)
}

type bClosure struct{}

func (bClosure) E(s string) {
	lib.Sink(s) // @sink(closure)
}

func headClosure(o outClosure, s string) { o.E(s) }

func serveClosure(o outClosure, s string) {
	func() { o = bClosure{} }()
	headClosure(o, s)
}

func Closure() {
	serveClosure(aClosure{}, lib.Source()) // @source(closure)
}

// --- written through a pointer ---

type outPointer interface{ E(s string) }

type aPointer struct{}

func (aPointer) E(s string) {
	lib.Sink(s) // @sink(pointer)
}

type bPointer struct{}

func (bPointer) E(s string) {
	lib.Sink(s) // @sink(pointer)
}

func headPointer(o outPointer, s string) { o.E(s) }

func servePointer(o outPointer, s string) {
	setPointer(&o)
	headPointer(o, s)
}

func setPointer(p *outPointer) { *p = bPointer{} }

func Pointer() {
	servePointer(aPointer{}, lib.Source()) // @source(pointer)
}

// --- handed to a function that is not read: what its callback gets may be another value ---

type outUnread interface{ E(s string) }

type aUnread struct{}

func (aUnread) E(s string) {
	lib.Sink(s) // @sink(unread)
}

type bUnread struct{}

func (bUnread) E(s string) {
	lib.Sink(s) // @sink(unread)
}

func useUnread(o outUnread, s string) { o.E(s) }

func serveUnread(o outUnread, s string) {
	lib.With(o, func(x outUnread) { useUnread(x, s) })
}

func Unread() {
	serveUnread(bUnread{}, lib.Source()) // @source(unread)
	useUnread(aUnread{}, "-")
	useUnread(bUnread{}, "-")
}

// --- one flow through two parameters that are passed on: each keeps its own condition ---

type outChain interface {
	Get(s string) string
	E(s string)
}

type aChain struct{}

func (aChain) Get(s string) string { return s }
func (aChain) E(s string) {
	lib.Sink(s) // @sink(none)
}

type bChain struct{}

func (bChain) Get(s string) string { return "" }
func (bChain) E(s string) {
	lib.Sink(s) // @sink(chain)
}

func getChain(o outChain, s string) string { return o.Get(s) }
func putChain(o outChain, s string)        { o.E(s) }

func serveChain(o, p outChain, s string) { putChain(p, getChain(o, s)) }

// the same with the parameters the other way round in the signature
func serveSwapped(p, o outChain, s string) { putChain(p, getChain(o, s)) }

func Chain() {
	serveChain(aChain{}, bChain{}, lib.Source())   // @source(chain)
	serveChain(bChain{}, aChain{}, lib.Source())   // @source(none)
	serveSwapped(aChain{}, bChain{}, lib.Source()) // @source(none)
}

// --- the value handed to the function that is not read is made at that call: its type says nothing of what the callback gets ---

type outMade interface{ E(s string) }

type aMade struct{}

func (aMade) E(s string) {
	lib.Sink(s) // @sink(unread_made)
}

type bMade struct{}

func (bMade) E(s string) {
	lib.Sink(s) // @sink(unread_made)
}

func useMade(o outMade, s string) { o.E(s) }

func UnreadMade() {
	s := lib.Source() // @source(unread_made)
	lib.With(outMade(bMade{}), func(x outMade) { useMade(x, s) })
	useMade(aMade{}, "-")
	useMade(bMade{}, "-")
}
