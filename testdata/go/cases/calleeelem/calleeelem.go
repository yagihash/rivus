// Package calleeelem holds calls of function values whose candidates the call graph of the extractor (VTA) over-approximates:
// a function read from an element of an array (VTA has one node for all the elements), and the yield of a range-over-func
// iterator (the closure of the body of another range statement of the same type). The comment @calls(...) on a call lists
// the functions it must have as candidates, and no other.
package calleeelem

func first()  {}
func second() {}
func third()  {}

// The element 0 of the copy g was written after the copy: only second is called. An index that is not a constant reads any
// element: the candidates stay those of the call graph (every function put in an array of this type, third included).
func ConstantIndexAfterCopy(c bool) {
	fs := [2]func(){first, second}
	g := fs
	g[0] = second
	i := 0
	if c {
		i = 1
	}
	fs[i]() // @calls(first,second,third)
	g[0]()  // @calls(second)
	fs[0]() // @calls(first)
}

// An element written on one path only: what was there before is still on the other.
func ConstantIndexOnOnePath(c bool) {
	fs := [2]func(){first, second}
	if c {
		fs[0] = third
	}
	fs[0]() // @calls(first,third)
}

// An index that is not a constant writes any element: the candidates stay those of the call graph.
func DynamicWrite(i int) {
	fs := [2]func(){first, second}
	fs[i] = third
	fs[0]() // @calls(first,second,third)
}

// The address of the array goes to a call, which may write any element: the candidates stay those of the call graph.
func AddressEscapes() {
	fs := [2]func(){first, second}
	overwrite(&fs)
	fs[1]() // @calls(first,second,third)
}

func overwrite(p *[2]func()) { p[0] = third }

func count(yield func(int) bool) {
	for i := 0; i < 2; i++ {
		if !yield(i) { // @calls(Count$1)
			return
		}
	}
}

func Count() {
	for v := range count {
		_ = v
	}
}

func seq(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		yield(n) // @calls(Seq$1)
	}
}

func Seq() {
	for v := range seq(1) {
		_ = v
	}
}

// The address of the array goes through a φ (p is &fs or &gs): the write through p may be to either array, so the
// candidates stay those of the call graph.
func AddressThroughPhi(c bool) {
	fs := [2]func(){first, second}
	gs := [2]func(){second, first}
	p := &fs
	if c {
		p = &gs
	}
	p[0] = third
	fs[0]() // @calls(first,second,third)
}

// The element is written after the read, in the same loop: the read sees, through the back edge, the write of the
// iteration before.
func WriteAfterReadInLoop(n int) {
	fs := [2]func(){first, second}
	for i := 0; i < n; i++ {
		fs[0]() // @calls(first,third)
		fs[0] = third
	}
}

// The array is declared in the loop: each iteration has a new one (the zero value), so the write of the iteration before
// is not seen.
func FreshInLoop(n int, c bool) {
	for i := 0; i < n; i++ {
		var fs [2]func()
		if c {
			fs[0] = first
		}
		fs[0]() // @calls(first)
		fs[0] = third
	}
}

// The array is written through one pointer to it and read through a copy of another: both are the one variable, so the
// write is never missed (the candidates stay those of the call graph; a narrowing to the elements that this walk saw
// before the write through the other pointer would lose third).
func WriteThroughAnotherPointer() {
	fs := [2]func(){first, second}
	p := &fs
	p[0] = third
	q := &fs
	v := *q
	v[0]() // @calls(first,second,third)
}
