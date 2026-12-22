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
