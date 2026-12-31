// Package overwrite: a store to a cell of the function (a variable whose address is taken, a struct that is a value) takes
// away what was written there before, where it runs before the read on every way to it. A function whose name ends in F has
// a flow, one that ends in C has none.
package overwrite

import "example.com/cases/lib"

type pair struct{ f, g string }

func keep(p *string) { _ = p }

// the second write to x runs before the read through p
func AmpC() {
	x := lib.Source()
	p := &x
	x = "k"
	lib.SinkAny(*p)
}

func AmpF() {
	x := lib.Source()
	p := &x
	lib.SinkAny(*p)
}

// the same for a field of a struct
func FieldC() {
	var a pair
	a.f = lib.Source()
	a.f = "k"
	lib.SinkAny(a.f)
}

// the other field is not overwritten
func FieldF() {
	var a pair
	a.f = lib.Source()
	a.g = "k"
	lib.SinkAny(a.f)
}

// the whole struct is written again
func WholeC() {
	var a pair
	a.f = lib.Source()
	a = pair{"x", "y"}
	lib.SinkAny(a.f)
}

// only one of the branches overwrites
func BranchF(c bool) {
	x := lib.Source()
	p := &x
	if c {
		x = "k"
	}
	lib.SinkAny(*p)
}

// both overwrite
func BothBranchesC(c bool) {
	x := lib.Source()
	p := &x
	if c {
		x = "k"
	} else {
		x = "j"
	}
	lib.SinkAny(*p)
}

// the address leaves, and the variable is written over after the call, with no code run before the read
func EscapedC() {
	x := lib.Source()
	p := &x
	keep(p)
	x = "k"
	lib.SinkAny(*p)
}

// the overwrite is after the read
func AfterF() {
	x := lib.Source()
	p := &x
	lib.SinkAny(*p)
	x = "k"
}

// the source is written in the loop, after the read: the next round reads it
func LoopF(n int) {
	x := "k"
	p := &x
	for i := 0; i < n; i++ {
		lib.SinkAny(*p)
		x = lib.Source()
	}
}

// the overwrite is before the read in every round
func LoopC(n int) {
	x := "k"
	p := &x
	for i := 0; i < n; i++ {
		x = "k"
		lib.SinkAny(*p)
		x = lib.Source()
	}
}

// the overwrite is in the loop: it may not run
func LoopBodyF(n int) {
	x := lib.Source()
	p := &x
	for i := 0; i < n; i++ {
		x = "k"
	}
	lib.SinkAny(*p)
}

// the overwrite is of a field, the source of the whole value
func PartF() {
	a := pair{lib.Source(), "y"}
	p := &a
	a.g = "k"
	lib.SinkAny(p.f)
}

// a variable that a closure captures: the closure is called where it is made, and reads the variable there
func ClosureC() {
	x := lib.Source()
	f := func() string { return x }
	x = "k"
	lib.SinkAny(f())
}

// the source is written before the closure is made and not written over
func ClosureF() {
	x := lib.Source()
	f := func() string { return x }
	lib.SinkAny(f())
}

// the write over the source is before the first call and not before the second: the second sees nothing of it, the first is
// called before it
func ClosureTwiceF() {
	x := lib.Source()
	f := func() string { return x }
	a := f()
	x = "k"
	lib.SinkAny(a)
}

// the closure writes the variable: it is read as before
func ClosureWritesF() {
	x := "k"
	f := func() string { x = lib.Source(); return "k" }
	f()
	lib.SinkAny(x)
}

// the closure goes out of the function: it may be called anywhere
func ClosureEscapesF() {
	x := lib.Source()
	f := func() { lib.SinkAny(x) }
	x = "k"
	keepFn(f)
}

func keepFn(f func()) { f() }

// the closure is called in a goroutine
func ClosureGoF() {
	x := lib.Source()
	f := func() { lib.SinkAny(x) }
	x = "k"
	go f()
}

// the write over the source is on one branch only
func ClosureBranchF(b bool) {
	x := lib.Source()
	f := func() string { return x }
	if b {
		x = "k"
	}
	lib.SinkAny(f())
}

// the source is written after the call in a loop: the next round of the loop calls the closure and sees it
func ClosureLoopF(n int) {
	x := "k"
	f := func() { lib.SinkAny(x) }
	for i := 0; i < n; i++ {
		f()
		x = lib.Source()
	}
}

func setStr(p *string, v string) { *p = v }

func readOnly(p *string) string { return *p }

func setPairF(p *pair, v string) { p.f = v }

func setIf(p *string, c bool) {
	if c {
		*p = "k"
	}
}

func twice(p, q *string) {
	*p = "k"
	_ = q
}

// the callee always overwrites what the address points to
func CallC() {
	x := lib.Source()
	setStr(&x, "k")
	lib.SinkAny(x)
}

// the callee only reads
func CallReadF() {
	x := lib.Source()
	_ = readOnly(&x)
	lib.SinkAny(x)
}

// the call runs in a goroutine: it may not have run at the read
func CallGoF() {
	x := lib.Source()
	go setStr(&x, "k")
	lib.SinkAny(x)
}

// the call runs at the exit: after the read
func CallDeferF() {
	x := lib.Source()
	defer setStr(&x, "k")
	lib.SinkAny(x)
}

// the callee overwrites on one branch only
func CallBranchF(c bool) {
	x := lib.Source()
	setIf(&x, c)
	lib.SinkAny(x)
}

// the same address is given twice
func CallTwiceF() {
	x := lib.Source()
	twice(&x, &x)
	lib.SinkAny(x)
}

// the callee overwrites the field f, the read is of f
func CallFieldC() {
	var a pair
	a.f = lib.Source()
	setPairF(&a, "k")
	lib.SinkAny(a.f)
}

// the read is of the other field
func CallOtherFieldF() {
	var a pair
	a.g = lib.Source()
	setPairF(&a, "k")
	lib.SinkAny(a.g)
}

func readThenSet(p *string, v string) string {
	old := *p
	*p = v
	return old
}

// the callee reads the old value before it writes over it: the old value is returned
func CallReadThenSetF() {
	x := lib.Source()
	lib.SinkAny(readThenSet(&x, "k"))
}

func setAndReturnOther(p *pair, v string) string {
	p.f = v
	return p.g
}

// the callee overwrites f and returns g: the source in g flows to the result
func CallSetAndReturnOtherF() {
	var a pair
	a.g = lib.Source()
	lib.SinkAny(setAndReturnOther(&a, "k"))
}

// the address has left, and the variable is written over by name with no call before the read
func GivenC() {
	x := lib.Source()
	keep(&x)
	x = "k"
	lib.SinkAny(x)
}

// the source is given before it is written over, and not read again
func GivenF() {
	x := lib.Source()
	keep(&x)
	lib.SinkAny(x)
	x = "k"
}

// a call between the store and the read may write the variable again
func GivenCallAfterF() {
	x := lib.Source()
	keep(&x)
	x = "k"
	keep(nil)
	lib.SinkAny(x)
}

// only one of the branches writes the variable over
func GivenBranchF(c bool) {
	x := lib.Source()
	keep(&x)
	if c {
		x = "k"
	}
	lib.SinkAny(x)
}

// prev holds the x of the first iteration, and the read through it is not a read of the x of this one
func LoopPrevF(n int) {
	var prev *string
	for i := 0; i < n; i++ {
		x := "a"
		if i == 0 {
			x = lib.Source()
			prev = &x
		} else {
			x = "k"
			lib.SinkAny(*prev)
		}
	}
}

// the function starts a goroutine: it may write the variable at any time
func GivenGoroutineF() {
	x := lib.Source()
	go keep(&x)
	x = "k"
	lib.SinkAny(x)
}

// A method that returns its receiver and nothing else (`return o`) is the receiver wherever its result is used, so a call on the
// result overwrites what a call on the receiver does.
type obj struct {
	a    string
	next *obj
}

func (o *obj) w(s string) *obj { o.a = s; return o }

func RetSelfC() {
	o := &obj{a: "k"}
	o.w(lib.Source())
	o.w("k")
	lib.SinkAny(o.a)
}

func RetSelfChainC() {
	o := &obj{a: "k"}
	(o.w(lib.Source())).w("k")
	lib.SinkAny(o.a)
}

func RetSelfAssignC() {
	o := &obj{a: "k"}
	o = o.w(lib.Source()).w("k").w("k")
	lib.SinkAny(o.a)
}

func RetSelfResultC() {
	o := &obj{a: "k"}
	p := o.w(lib.Source())
	p.w("k")
	lib.SinkAny(o.a)
}

// the last write is the source
func RetSelfLastF() {
	o := &obj{a: "k"}
	o.w("k").w(lib.Source())
	lib.SinkAny(o.a)
}

// a write through the result, after the overwrite
func RetSelfWrittenAfterF() {
	o := &obj{a: "k"}
	p := o.w("k")
	p.a = lib.Source()
	lib.SinkAny(o.a)
}

func (o *obj) wOrNew(s string, c bool) *obj {
	o.a = s
	if c {
		return &obj{}
	}
	return o
}

// the result may be another object
func RetSelfOrOtherF(c bool) {
	o := &obj{a: "k"}
	o.w(lib.Source()).wOrNew("k", c).w("k")
	o2 := &obj{a: "k"}
	o2.w(lib.Source())
	o2.wOrNew("k", c)
	p := &obj{a: "k"}
	p.a = lib.Source()
	p.wOrNew(p.a, c).w("k")
	q := &obj{a: "k"}
	q.a = lib.Source()
	r := q.wOrNil(c)
	r.w("k")
	lib.SinkAny(o.a)
}

func (o *obj) wOrNil(c bool) *obj {
	if c {
		return nil
	}
	return o
}

// the call that would overwrite is on a result that may not be the receiver
func RetSelfMaybeF(c bool) {
	o := &obj{a: "k"}
	o.a = lib.Source()
	o.wOrNew(o.a, c).w("k")
	lib.SinkAny(o.a)
}

func (o *obj) wPart(s string) *obj { o.a = s; return o.next }

// the result is a part of the receiver
func RetSelfPartF() {
	o := &obj{a: "k", next: &obj{}}
	o.a = lib.Source()
	o.wPart(o.a).w("k")
	lib.SinkAny(o.a)
}

func fill(o *obj) { o.a = lib.Source() }

// the result is handed to a goroutine, which may write after the overwrite
func RetSelfGoF() {
	o := &obj{a: "k"}
	p := o.w("k")
	go fill(p)
	o.w("k")
	lib.SinkAny(o.a)
}

var later []func()

func (o *obj) wLater() *obj {
	later = append(later, func() { o.a = lib.Source() })
	return o
}

// the method also keeps the receiver, in a closure
func RetSelfKeptF() {
	o := &obj{a: "k"}
	o.wLater().w("k")
	for _, f := range later {
		f()
	}
	lib.SinkAny(o.a)
}

func (o *obj) wIf(s string, c bool) *obj {
	if c {
		o.a = s
	}
	return o
}

// the second write is on one branch only
func RetSelfBranchF(c bool) {
	o := &obj{a: "k"}
	o.w(lib.Source()).wIf("k", c)
	lib.SinkAny(o.a)
}

type writer interface{ put(string) writer }

type one struct{ a string }

func (o *one) put(s string) writer { o.a = s; return o }

type two struct{ a string }

func (o *two) put(s string) writer { return o }

// two implementations: which one is called is not known
func RetSelfTwoImplF(c bool) {
	o := &one{a: "k"}
	var w writer = o
	if c {
		w = &two{}
	}
	o.a = lib.Source()
	w.put("k")
	lib.SinkAny(o.a)
}

// a model (testdata/go/rules.yaml) says what the call does: the result is then not known to be the receiver
func (o *obj) modeled(s string) *obj { o.a = s; return o }

func RetSelfModeledF() {
	o := &obj{a: "k"}
	o.a = lib.Source()
	o.modeled(o.a).w("k")
	lib.SinkAny(o.a)
}

func either(a, b *obj, c bool) *obj {
	a.a = "k"
	b.a = "k"
	if c {
		return a
	}
	return b
}

// the result is one of two arguments
func RetSelfEitherF(c bool) {
	o := &obj{a: "k"}
	p := &obj{a: "k"}
	r := either(o, p, c)
	o.a = lib.Source()
	r.w("k")
	lib.SinkAny(o.a)
}
