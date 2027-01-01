package keyedelem

import (
	"encoding/json"
	"unsafe"

	"example.com/cases/lib"
)

// Each function breaks one condition of the cells of keyed elements and keeps the others (keyedelem.go). Each case has a type of
// its own.

type m1 struct{ k, v string }

// the arm reads an element of another slice than the one whose key was compared
func OtherSlice() {
	es := []m1{{"a", "x"}}
	other := []m1{{"b", lib.Source()}} // @source(otherslice)
	out := "none"
	for _, e := range es {
		for _, o := range other {
			if e.k == "a" {
				out = o.v
			}
		}
	}
	lib.Sink(out) // @sink(otherslice)
}

type m2 struct{ k, v string }

var heldM2 *m2

func makeM2() *m2 {
	heldM2 = &m2{v: lib.Source()} // @source(notfresh)
	return heldM2
}

func rekeyM2() { heldM2.k = "b" }

// the element is copied from an object that something else holds: its key may be written before the copy
func NotFreshLiteral() {
	var es [1]m2
	p := makeM2()
	p.k = "a"
	rekeyM2()
	es[0] = *p
	out := "none"
	for _, e := range es {
		if e.k == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(notfresh)
}

type m3 struct{ k, v string }

// the key is stored after the element was copied
func KeyStoredAfter() {
	var es [1]m3
	var e m3
	e.v = lib.Source() // @source(after)
	es[0] = e
	e.k = "a"
	out := "none"
	for _, x := range es {
		if x.k == "" {
			out = x.v
		}
	}
	lib.Sink(out) // @sink(after)
}

type m4 struct{ k, v string }

func rekeyM4(p *m4) { p.k = "b" }

// the variable the element is made in is handed to a call, which writes the key
func KeyWrittenBeforeStore() {
	var es [1]m4
	var e m4
	e.k = "a"
	e.v = lib.Source() // @source(handed)
	rekeyM4(&e)
	es[0] = e
	out := "none"
	for _, x := range es {
		if x.k == "b" {
			out = x.v
		}
	}
	lib.Sink(out) // @sink(handed)
}

type m5 struct{ k, v string }

// a literal with no key has the zero value, which is no constant of the cells: any key
func NoKeyInLiteral() {
	es := []m5{{v: lib.Source()}, {k: "b"}} // @source(nokey)
	out := "none"
	for _, e := range es {
		if e.k == "" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(nokey)
}

type m6 struct{ k, n, v string }

func idxM6(es []m6, k string) int {
	for i := 0; i < len(es); i++ {
		if es[i].k == k {
			return i
		}
	}
	return -1
}

// a search by one field and a branch on another: the two would name one element by two cells
func SearchOtherField() {
	es := []m6{{"a", "b", "x"}}
	if i := idxM6(es, "a"); i >= 0 {
		es[i].v = lib.Source() // @source(search)
	}
	out := "none"
	for _, e := range es {
		if e.n == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(search)
}

type m7 struct {
	k int
	v string
}

// the address of the key field is taken and written through
func KeyAddressWritten() {
	es := []m7{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(keyaddr)
	for i := range es {
		p := &es[i].k
		*p = 2
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(keyaddr)
}

type m8 struct {
	k int
	v string
}

func setKey(p *int) { *p = 2 }

// the address of the key field is given to a call
func KeyAddressGiven() {
	es := []m8{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(keygiven)
	for i := range es {
		setKey(&es[i].k)
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(keygiven)
}

type m9 struct {
	k int
	v string
}

type holdM9 struct{ p *m9 }

// the address of the key field is taken through a held address of the element
func KeyAddressThroughHeld() {
	es := []m9{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(keyheld)
	for i := range es {
		h := holdM9{&es[i]}
		p := &h.p.k
		*p = 2
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(keyheld)
}

type m10 struct {
	k int
	v string
}

// the address of the key field is only read through: the cells stay
func KeyAddressRead() {
	es := []m10{{k: 1, v: lib.Source()}, {k: 2, v: "x"}}
	n := 0
	for i := range es {
		p := &es[i].k
		n += *p
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
	_ = n
}

type n1 struct{ k, v string }

// the variable that holds the element is written in the arm: it is no copy of the element any more
func CopyWritten() {
	es := []n1{{"a", "x"}}
	for _, e := range es {
		if e.k == "a" {
			e.v = lib.Source() // @source(copywritten)
			lib.Sink(e.v)      // @sink(copywritten)
		}
	}
}

type n2 struct{ k, v string }

// the variable is assigned another value than the element
func CopyAssigned(b bool) {
	es := []n2{{"a", "x"}}
	for _, e := range es {
		if b {
			e = n2{"a", lib.Source()} // @source(copyassigned)
		}
		if e.k == "a" {
			lib.Sink(e.v) // @sink(copyassigned)
		}
	}
}

type n3 struct {
	k int
	v string
}

// a function value that is not known is given the element: it may write the key
func KeyWrittenByUnknown(write func(*n3)) {
	es := []n3{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(unknown)
	for i := range es {
		write(&es[i])
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(unknown)
}

type n4 struct {
	k int
	v string
}

func passN4(p *n4, write func(*n4)) { write(p) }

// the function that is given the element hands it to one that is not known
func KeyWrittenByUnknownDeeper(write func(*n4)) {
	es := []n4{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(deeper)
	for i := range es {
		passN4(&es[i], write)
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(deeper)
}

type n5 struct {
	k int
	v string
}

// a function with no body (assembly) is given the element
func writeN5(p *n5)

func KeyWrittenByAssembly() {
	es := []n5{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(asm)
	for i := range es {
		writeN5(&es[i])
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(asm)
}

type n6 struct {
	k int
	v string
}

type n6Ptr *n6

type holdN6 struct{ p n6Ptr }

// the held address is converted to another pointer type first
func KeyWrittenThroughConverted() {
	es := []n6{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(converted)
	for i := range es {
		h := holdN6{n6Ptr(&es[i])}
		h.p.k = 2
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(converted)
}

type n7 struct {
	k int
	v string
}

// the address of another field is taken and kept: the cells stay
func OtherFieldAddressWritten() {
	es := []n7{{k: 1, v: lib.Source()}, {k: 2, v: "x"}}
	for i := range es {
		p := &es[i].v
		*p = "y"
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
}

type n8 struct {
	k int
	v string
}

// the address of the key field of a copy is written through: the element keeps its key
func CopyKeyAddressWritten() {
	es := []n8{{k: 1, v: lib.Source()}, {k: 2, v: "x"}}
	for _, c := range es {
		p := &c.k
		*p = 2
	}
	out := "none"
	for _, e := range es {
		if e.k == 2 {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(none)
}

type n9 struct {
	k int
	v string
}

type n9Ptr *n9

func writeN9(p n9Ptr) { p.k = 2 }

// the callee takes the element as a named pointer type
func KeyWrittenThroughNamedParam() {
	es := []n9{{k: 1, v: lib.Source()}, {k: 3, v: "x"}} // @source(namedparam)
	for i := range es {
		writeN9(&es[i])
	}
	for _, e := range es {
		if e.k == 2 {
			lib.Sink(e.v) // @sink(namedparam): the key is written by the callee
		}
	}
}

type n10 struct {
	K int
	V string
}

// a library writes the element through an interface, with no store of the key in sight
func KeyWrittenByUnmarshal() {
	var a n10
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenByUnmarshal)
	var es []n10
	es = append(es, a)
	for i := range es {
		_ = json.Unmarshal([]byte(`{"K":2}`), &es[i])
	}
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenByUnmarshal)
		}
	}
}

type n11 struct {
	K int
	V string
}

// the library is given the slice
func KeyWrittenByUnmarshalOfSlice() {
	var a n11
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenByUnmarshalOfSlice)
	var es []n11
	es = append(es, a)
	_ = json.Unmarshal([]byte(`[{"K":2}]`), &es)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenByUnmarshalOfSlice)
		}
	}
}

type n12 struct {
	K int
	V string
}

func decodeN12(p *n12) { _ = json.Unmarshal([]byte(`{"K":2}`), p) }

// the element reaches the library through a callee
func KeyWrittenByUnmarshalInCallee() {
	var a n12
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenByUnmarshalInCallee)
	var es []n12
	es = append(es, a)
	for i := range es {
		decodeN12(&es[i])
	}
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenByUnmarshalInCallee)
		}
	}
}

type n13 struct {
	K int
	V string
}

// the key is written through unsafe.Pointer, the key being the first field
func KeyWrittenThroughUnsafe() {
	var a n13
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenThroughUnsafe)
	var es []n13
	es = append(es, a)
	for i := range es {
		*(*int)(unsafe.Pointer(&es[i])) = 2
	}
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenThroughUnsafe)
		}
	}
}

type n14 struct {
	K int
	V string
}

// another variable of the function is given through an interface: it is its own object
func OtherVariableBoxed() {
	var a, other n14
	a.K = 1
	a.V = lib.Source() // @source(OtherVariableBoxed)
	var es []n14
	es = append(es, a)
	_ = json.Unmarshal([]byte(`{"K":2}`), &other)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(none)
		}
	}
}

type n15 struct {
	K int
	V string
}

// the slice itself is given through an interface, not a pointer to it
func SliceBoxed() {
	var a n15
	a.K = 1
	a.V = lib.Source() // @source(SliceBoxed)
	var es []n15
	es = append(es, a)
	_, _ = json.Marshal(es)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(none)
		}
	}
}

type n16 struct {
	K int
	V string
}

type n16Slice []n16

// the slice that the library is given has a declared type
func KeyWrittenByUnmarshalOfNamedSlice() {
	var a n16
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenByUnmarshalOfNamedSlice)
	var es n16Slice
	es = append(es, a)
	_ = json.Unmarshal([]byte(`[{"K":2}]`), &es)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenByUnmarshalOfNamedSlice)
		}
	}
}

type n17 struct {
	K int
	V string
}

type n17Ptr *n17

// the element is converted to a named pointer type that no field is reached through
func KeyWrittenByUnmarshalOfNamedPointer() {
	var a n17
	a.K = 1
	a.V = lib.Source() // @source(KeyWrittenByUnmarshalOfNamedPointer)
	var es []n17
	es = append(es, a)
	for i := range es {
		_ = json.Unmarshal([]byte(`{"K":2}`), n17Ptr(&es[i]))
	}
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(KeyWrittenByUnmarshalOfNamedPointer)
		}
	}
}
