// A deferred closure also runs where the function panics, so a value that is overwritten is still seen where the function
// can be left in between: at a return, or at an instruction that may panic.
package deferread

import "example.com/cases/lib"

type box struct{ v string }

func OverwrittenC() {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(none)
	s = lib.Source()
	s = "k"
}

func HeldBeforeC() {
	s := lib.Source()
	defer func() { lib.Sink(s) }() // @sink(none)
	s = "k"
}

func PanicAfterC() {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(none)
	s = lib.Source()
	s = "k"
	panic("stop")
}

func LoopC() {
	for i := 0; i < 2; i++ {
		s := "x"
		defer func() { lib.Sink(s) }() // @sink(none)
		s = lib.Source()
		s = "k"
	}
}

func BothBranchesC(c bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(none)
	s = lib.Source()
	if c {
		s = "a"
	} else {
		s = "b"
	}
}

func FieldC() {
	var b box
	defer func() { lib.Sink(b.v) }() // @sink(none)
	b.v = lib.Source()
	b.v = "k"
}

// no overwrite
func NoOverwriteF() {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitNoOverwrite)
	s = lib.Source()               // @source(exitNoOverwrite)
}

func ReturnF(c bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitReturn)
	s = lib.Source()               // @source(exitReturn)
	if c {
		return
	}
	s = "k"
}

func OneBranchF(c bool) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitOneBranch)
	s = lib.Source()               // @source(exitOneBranch)
	if c {
		s = "k"
	}
}

func CallF(f func()) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitCall)
	s = lib.Source()               // @source(exitCall)
	f()
	s = "k"
}

func IndexF(a []int, i int) int {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitIndex)
	s = lib.Source()               // @source(exitIndex)
	n := a[i]
	s = "k"
	return n
}

func NilPointerF(p *box) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitNilPointer)
	s = lib.Source()               // @source(exitNilPointer)
	p.v = "y"
	s = "k"
}

func DivideF(n int) int {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitDivide)
	s = lib.Source()               // @source(exitDivide)
	n = 10 / n
	s = "k"
	return n
}

func AssertF(v any) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitAssert)
	s = lib.Source()               // @source(exitAssert)
	_ = v.(int)
	s = "k"
}

func ReceiveF(c chan int) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitReceive)
	s = lib.Source()               // @source(exitReceive)
	<-c
	s = "k"
}

func CompareF(a, b any) bool {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitCompare)
	s = lib.Source()               // @source(exitCompare)
	eq := a == b
	s = "k"
	return eq
}

func SliceF(a []int, i int) []int {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitSlice)
	s = lib.Source()               // @source(exitSlice)
	a = a[i:]
	s = "k"
	return a
}

// the write that overwrites is made through a pointer that may be nil: it panics, and the closure sees the value
func NilStoreF(c bool) {
	s := "x"
	var p *string
	if c {
		p = &s
	}
	defer func() { lib.Sink(s) }() // @sink(exitNilStore)
	s = lib.Source()               // @source(exitNilStore)
	*p = "k"
}

// the value is written before the defer statement and a call may panic after it
func HeldThenCallF(f func()) {
	s := lib.Source()              // @source(exitHeldThenCall)
	defer func() { lib.Sink(s) }() // @sink(exitHeldThenCall)
	f()
	s = "k"
}

// the callee overwrites the variable, but it may panic before it does
func CalleeF(n int) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitCallee)
	s = lib.Source()               // @source(exitCallee)
	clear2(&s, n)
}

func clear2(p *string, n int) {
	_ = 10 / n
	*p = "k"
}

// the loop comes back to a call that may panic, with the value of the round before
func LoopCallF(f func()) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitLoopCall)
	for i := 0; i < 2; i++ {
		f()
		s = lib.Source() // @source(exitLoopCall)
	}
	s = "k"
}

// a second closure writes the variable: it is not ordered
func OtherWriterF() {
	s := "x"
	defer func() { lib.Sink(s) }()      // @sink(exitOtherWriter)
	defer func() { s = lib.Source() }() // @source(exitOtherWriter)
	s = "k"
}

// another goroutine writes it
func GoroutineF() {
	s := "x"
	defer func() { lib.Sink(s) }()   // @sink(exitGoroutine)
	go func() { s = lib.Source() }() // @source(exitGoroutine)
	s = "k"
}

var keep *string

// the address is kept elsewhere
func AddressF() {
	s := "x"
	keep = &s
	defer func() { lib.Sink(s) }() // @sink(exitAddress)
	s = lib.Source()               // @source(exitAddress)
	s = "k"
}

// the write is made by a call that may panic after it
func CalleeWritesF(n int) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitCalleeWrites)
	set(&s, n)
	s = "k"
}

func set(p *string, n int) {
	*p = lib.Source() // @source(exitCalleeWrites)
	_ = 10 / n
}

// a later defer runs first, when the function is left: no store of the function overwrites what it writes
func LaterDeferF(q, r *box) {
	p := q
	defer func() { lib.Sink(p.v) }()      // @sink(exitLaterDefer)
	defer func() { p.v = lib.Source() }() // @source(exitLaterDefer)
	p = r
}

// two variables that one closure reads are asked apart: what is known of one says nothing of the other
func TwoHeldF() {
	a := lib.Source()
	b := lib.Source() // @source(exitTwoHeld)
	defer func() {
		lib.Sink(b) // @sink(exitTwoHeld)
		lib.Sink(a) // @sink(none)
	}()
	a = "k"
}

func TwoHeldMirrorF() {
	a := lib.Source() // @source(exitTwoHeldMirror)
	b := lib.Source()
	defer func() {
		lib.Sink(b) // @sink(none)
		lib.Sink(a) // @sink(exitTwoHeldMirror)
	}()
	b = "k"
}

// one call writes both
func TwoWrittenF() {
	var a, b string
	defer func() {
		lib.Sink(b) // @sink(exitTwoWritten)
		lib.Sink(a) // @sink(none)
	}()
	a, b = two()
	a = "k"
}

func two() (string, string) {
	s := lib.Source() // @source(exitTwoWritten)
	return s, s
}

// one call writes both before the statement: one is overwritten on every way to it, the other on one
func OneCallBothF(c bool) {
	var a, b string
	fill(&a, &b)
	a = "k"
	if c {
		b = "k"
	}
	defer func() {
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(exitOneCallBoth)
	}()
}

func fill(p, q *string) {
	*p = lib.Source()
	*q = lib.Source() // @source(exitOneCallBoth)
}
