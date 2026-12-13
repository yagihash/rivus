// Package mapkey: the value of a constant integer key of a map that the function makes and keeps to itself has a cell of its
// own (internal/frontend/goir/mapelem.go), where the key is written once, before every read of it, and not deleted. A function
// whose name ends in F has a flow that is found with no note, one that ends in U has a flow (or may have one) that is found
// with container_element_imprecision, and one that ends in C has none and is not found.
package mapkey

import "example.com/cases/lib"

var n = 1 // not a constant

func use(m map[int]string) { _ = m }

func del(m map[int]string) { delete(m, 0) }

// the other key holds the source
func OtherC() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	lib.SinkAny(m[1])
}

func KeyF() {
	m := map[int]string{0: "a", 1: lib.Source()}
	lib.SinkAny(m[1])
}

// a store after the literal, and a copy of the variable
func StoreF() {
	m := make(map[int]string)
	m[2] = lib.Source()
	c := m
	lib.SinkAny(c[2])
}

func CommaOkF() {
	m := map[int]string{0: lib.Source()}
	v, ok := m[0]
	if !ok {
		v = "x"
	}
	lib.SinkAny(v)
}

// a delete of another key does not touch the key that holds the source
func DeleteOtherF() {
	m := map[int]string{0: "a", 1: lib.Source()}
	delete(m, 0)
	lib.SinkAny(m[1])
}

// a delete of the constant key writes over its cell (DeleteC): the read of the key finds nothing, the read of another key
// finds its own
func DeleteRestF() {
	m := map[int]string{0: "a", 1: lib.Source()}
	delete(m, 0)
	lib.SinkAny(m[1])
}

func DeleteRestC() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	delete(m, 0)
	lib.SinkAny(m[1])
}

// a read before the delete finds the value, and a write after it
func DeleteAfterReadF() {
	m := map[int]string{0: lib.Source()}
	r := m[0]
	delete(m, 0)
	lib.SinkAny(r)
}

func DeleteRewriteF() {
	m := map[int]string{0: "a"}
	delete(m, 0)
	m[0] = lib.Source()
	lib.SinkAny(m[0])
}

func DeleteRewriteC() {
	m := map[int]string{0: lib.Source()}
	delete(m, 0)
	m[0] = "k"
	lib.SinkAny(m[0])
}

// a delete on one branch, or in a loop, or of a key that is not a constant: the cells cannot tell it
func DeleteBranchU(c bool) {
	m := map[int]string{0: lib.Source(), 1: "a"}
	if c {
		delete(m, 0)
	}
	lib.SinkAny(m[0])
}

func DeleteLoopU(xs []int) {
	m := map[int]string{0: lib.Source(), 1: "a"}
	for range xs {
		delete(m, 0)
	}
	lib.SinkAny(m[0])
}

func DeleteDynamicU() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	delete(m, n)
	lib.SinkAny(m[0])
}

// a key that is not a constant reads any element
func DynamicReadU() {
	m := map[int]string{0: "a", 1: lib.Source()}
	lib.SinkAny(m[n])
}

// a range reads any element
func RangeU() {
	m := map[int]string{0: "a", 1: lib.Source()}
	for _, v := range m {
		lib.SinkAny(v)
	}
}

// what the cells cannot tell keeps the note: a second write of the key (it may write over the first),
// a read before the write, a write with a key that is not a constant, a map that leaves the function
func OverwriteU() {
	m := map[int]string{}
	m[0] = lib.Source()
	m[0] = "k"
	lib.SinkAny(m[0])
}

func DeleteC() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	delete(m, 0)
	lib.SinkAny(m[0])
}

func ReadBeforeU() {
	m := map[int]string{}
	r := m[0]
	m[0] = lib.Source()
	lib.SinkAny(r)
}

// the read is before the write in the loop, and the write reaches it only by the back edge (the loop form of ReadBeforeU):
// the flow is there, from the iteration before, and the order does not take it away (the back edge is a way back)
func ReadBeforeLoopF(xs []int) {
	m := map[int]string{}
	for range xs {
		r := m[0]
		lib.SinkAny(r)
		m[0] = lib.Source()
	}
}

func DynamicWriteU() {
	m := map[int]string{0: lib.Source()}
	m[n] = "k"
	lib.SinkAny(m[0])
}

func CalleeU() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	del(m)
	lib.SinkAny(m[0])
}

// a map that is given to a call keeps its cells apart: key 1 does not hold what key 0 does
func GivenC() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	use(m)
	lib.SinkAny(m[1])
}

// the key is written on one branch only: the read may see it
func BranchF(c bool) {
	m := map[int]string{1: "a"}
	if c {
		m[0] = lib.Source()
	}
	lib.SinkAny(m[0])
}

// a second write on one branch only does not always write over the first
func OverwriteBranchF(c bool) {
	m := map[int]string{0: lib.Source()}
	if c {
		m[0] = "k"
	}
	lib.SinkAny(m[0])
}

// the key is a variable that holds one constant
func VariableKeyF() {
	k := 20 & 1
	m := map[int]string{0: lib.Source(), 1: "a"}
	lib.SinkAny(m[k])
}

// the two branches together write over the first: the cells cannot tell it
func BothBranchesU(c bool) {
	m := map[int]string{0: lib.Source()}
	if c {
		m[0] = "a"
	} else {
		m[0] = "b"
	}
	lib.SinkAny(m[0])
}

// a new map in each run of the loop: what the last run wrote is not in the map that is read
func FreshMapU(xs []int) {
	r := ""
	for i := range xs {
		m := map[int]string{}
		if i == 1 {
			r = m[0]
		}
		m[0] = lib.Source()
	}
	lib.SinkAny(r)
}

// the delete runs before the read in a function that has a defer: the read of the deleted key finds nothing
func DeleteInDeferFuncC() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	defer func() {}()
	delete(m, 0)
	lib.SinkAny(m[0])
}

// the delete is in the deferred call: the read runs before it and finds the value
func DeferredDeleteU() {
	m := map[int]string{0: lib.Source(), 1: "a"}
	defer delete(m, 0)
	lib.SinkAny(m[0])
}

// the delete is in every branch of a switch: it is on all the ways to the read, so it takes the value away
func DeleteAllBranchesC(c int) {
	m := map[int]string{0: lib.Source(), 1: "a"}
	switch c {
	case 0:
		delete(m, 0)
	case 1:
		delete(m, 0)
	default:
		delete(m, 0)
	}
	lib.SinkAny(m[0])
}

// `m[k]++` writes back what the key held (internal/frontend/goir/mapelem.go: carriesLookup): with -numeric-taint the
// number the source gives is in the key still after it (TestCaseMapKeyIncrement)

func IncF() {
	m := map[int]int{0: len(lib.Source())}
	m[0]++
	lib.SinkAny(m[0])
}

func IncTwiceF() {
	m := map[int]int{0: len(lib.Source())}
	m[0]++
	m[0] -= 2
	lib.SinkAny(m[0])
}

// the other key holds the source
func IncOtherC() {
	m := map[int]int{0: len(lib.Source()), 1: 0}
	m[0]++
	lib.SinkAny(m[1])
}

// a write of another value between the read and the write back is not carried: the key may not hold what was read
func IncAfterWriteU() {
	m := map[int]int{0: 0}
	t := m[0]
	m[0] = len(lib.Source())
	m[0] = t + 1
	lib.SinkAny(m[0])
}

// a sum with a variable adds what the lookup does not see: the key is any element
func IncByVariableU() {
	m := map[int]int{0: 0}
	y := len(lib.Source())
	m[0] += y
	lib.SinkAny(m[0])
}

// a function that has a map with a delete and one with none (the order is not looked at in it: TestCaseMapKeyUntouchedMapWithoutOrder):
// a read of the map with no delete keeps its cells, so the key that holds the source is found with no note and the other key is not
func UntouchedKeyF() {
	m := map[int]string{0: "a", 1: lib.Source()}
	d := map[int]string{0: "x", 1: "y"}
	delete(d, 0)
	lib.SinkAny(d[1])
	lib.SinkAny(m[1])
}

func UntouchedOtherKeyC() {
	m := map[int]string{0: "a", 1: lib.Source()}
	d := map[int]string{0: "x", 1: "y"}
	delete(d, 0)
	lib.SinkAny(d[1])
	lib.SinkAny(m[0])
}
