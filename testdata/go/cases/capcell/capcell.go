// Package capcell holds closures that are called in another function than the one that made them: returned, passed as
// an argument, the body of a range over a function. The values they captured are carried by the closure value (the
// /cap cells: G18, scripts/bench/capture-unbound.md).
package capcell

import (
	"iter"
	"sync"

	"example.com/cases/lib"
)

// --- returned (B2) ---

func makeReader(s string) func() string {
	return func() string { return s }
}

func Returned() {
	x := lib.Source() // @source(returned)
	f := makeReader(x)
	lib.Sink(f()) // @sink(returned)
}

// The captured parameter is written in the closure (a cell of the maker, captured by reference).
func makeCounter(s string) func() string {
	return func() string {
		s += ""
		return s
	}
}

func ReturnedWritten() {
	x := lib.Source() // @source(returned-written)
	f := makeCounter(x)
	lib.Sink(f()) // @sink(returned-written)
}

// The same closure made with a constant: nothing reaches the sink.
func ReturnedClean() {
	x := lib.Source()
	_ = x
	f := makeReader("constant")
	lib.Sink(f()) // @sink(none)
}

// Two levels of returning.
func makeTwice(s string) func() string {
	return makeReader(s + "")
}

func ReturnedTwice() {
	x := lib.Source() // @source(returned-twice)
	f := makeTwice(x)
	lib.Sink(f()) // @sink(returned-twice)
}

// --- passed as an argument ---

func apply(f func() string) string { return f() }

func twice(f func() string) string { return apply(f) }

func Apply() {
	x := lib.Source()                           // @source(apply)
	lib.Sink(apply(func() string { return x })) // @sink(apply)
}

func Twice() {
	x := lib.Source()                           // @source(twice)
	lib.Sink(twice(func() string { return x })) // @sink(twice)
}

// The closure that is passed captures no source.
func ApplyClean() {
	x := lib.Source()
	_ = x
	y := "constant"
	lib.Sink(apply(func() string { return y })) // @sink(none)
}

// A closure that writes the value it was given to a variable that it captured, called by the function it is passed to.
func each(f func(string)) { f(lib.Source()) } // @source(written-back)

func WrittenBack() {
	var r string
	each(func(v string) { r = v })
	lib.Sink(r) // @sink(written-back)
}

// --- range over a function (B5) ---

func seq(yield func(string) bool) {
	yield(lib.Source()) // @source(range-func)
}

func RangeFunc() {
	var r string
	for v := range seq {
		r = v
	}
	lib.Sink(r) // @sink(range-func)
}

func seqOf(s string) iter.Seq[string] {
	return func(yield func(string) bool) { yield(s) }
}

func RangeFuncReturned() {
	x := lib.Source() // @source(range-returned)
	var r string
	for v := range seqOf(x) {
		r = v
	}
	lib.Sink(r) // @sink(range-returned)
}

// --- what keeps its assumed_call ---

// The closure is passed to a function that hands it on to a library function without a body: it is called where it
// is not seen, so it is applied where it is made (assumed_call), as before.
func toLib(f func() string) string { return lib.Thunk(f) }

func HandedToLib() {
	x := lib.Source()
	_ = toLib(func() string { return x })
}

// The closure goes through an interface (any): the value that comes out of the type assertion is the one that went in,
// with what it carries.
func makeAny(s string) any { return func() string { return s } }

func ThroughAny() {
	x := lib.Source() // @source(through-any)
	f := makeAny(x).(func() string)
	lib.Sink(f()) // @sink(through-any)
}

// The closure is appended to a slice that is returned, and called from it.
func makeAppended(s string) []func() string {
	var fs []func() string
	return append(fs, func() string { return s })
}

func ThroughAppend() {
	x := lib.Source() // @source(through-append)
	fs := makeAppended(x)
	lib.Sink(fs[0]()) // @sink(through-append)
}

// The closure captured a constant: the value carries it, and nothing is unbound.
func ReturnedConstant() {
	f := makeReader("constant")
	lib.Sink(f()) // @sink(none)
}

// --- closures in closures: the fields stay apart ---

// The receiver is captured (through the cell of the variable), and the closure is passed through two helpers, the second of
// which calls it in a goroutine of a closure of its own: the steps of the captured values do not count in the depth of the
// path, so what the sink reads (a field) stays apart from the field that holds the source.
type engine struct {
	opts string
	dir  string
}

func (e *engine) dump(_ int) { lib.Sink(e.dir + "x") } // @sink(nested)

func runLevel(level []int, f func(i int)) {
	runParallel(len(level), func(i int) { f(level[i]) })
}

func runParallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	for w := 0; w < n; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(w)
		}()
	}
	wg.Wait()
}

func (e *engine) run() {
	runLevel([]int{1, 2}, func(i int) { e.dump(i) })
}

func NestedOtherField() {
	e := &engine{opts: lib.Source(), dir: "constant"}
	e.run()
}

func NestedSameField() {
	e := &engine{dir: lib.Source()} // @source(nested)
	e.run()
}

// --- a value tainted as a whole is not what a closure captured ---

// The options are written as a whole by a function (every field may hold the source), and the closure that may be in
// one of their fields is set by another function only: the call of the field is given the closure as a candidate, and
// binds what it captured to the step of the closure, which holds nothing here (the whole value is not what it captured).
type options struct {
	name  string
	after func() string
}

func (o *options) runAfter() string {
	if o.after != nil {
		return o.after()
	}
	return ""
}

func Installed(path string) string {
	o := &options{}
	o.after = func() string { return path }
	return o.runAfter()
}

func WholeTainted() {
	o := &options{}
	_ = lib.FillAny(o)
	lib.Sink(o.runAfter()) // @sink(none)
}
