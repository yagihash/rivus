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
