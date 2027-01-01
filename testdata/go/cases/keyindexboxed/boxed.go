// Package keyindexboxed gives the cells of a type up, or keeps them, by one shape each: a write of the key at a constant index
// (keyindex.go), and what a converted value lets be written (keyindex_heldaddr.go).
package keyindexboxed

import (
	"encoding/json"
	"fmt"
	"unsafe"

	"example.com/cases/lib"
)

// A type is given up for the whole program, so each case has types of its own.

func any2(v any) { _ = json.Unmarshal([]byte("x"), v) }

type ConstKeyElem struct{ k, v string }

type ConstKey struct{ s []ConstKeyElem }

func (x *ConstKey) at(k string) int {
	for i := range x.s {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, ConstKeyElem{k: k})
	return len(x.s) - 1
}

// the key is written at a constant index
func ViaConstKeyF() {
	x := &ConstKey{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(ConstKey)
	x.s[0].k = "b"
	lib.Sink(x.s[x.at("b")].v) // @sink(ConstKey)
}

type ConstHeldElem struct{ k, v string }

type ConstHeld struct{ s []ConstHeldElem }

func (x *ConstHeld) at(k string) int {
	for i := range x.s {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, ConstHeldElem{k: k})
	return len(x.s) - 1
}

// the address of an element at a constant index is held
func ViaConstHeldF() {
	x := &ConstHeld{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(ConstHeld)
	h := struct{ p *ConstHeldElem }{&x.s[0]}
	h.p.k = "b"
	lib.Sink(x.s[x.at("b")].v) // @sink(ConstHeld)
}

type ConstCalleeElem struct{ k, v string }

type ConstCallee struct{ s []ConstCalleeElem }

func (x *ConstCallee) at(k string) int {
	for i := range x.s {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, ConstCalleeElem{k: k})
	return len(x.s) - 1
}

// a callee writes the key through an address at a constant index
func ViaConstCalleeF() {
	x := &ConstCallee{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(ConstCallee)
	setConstCallee(&x.s[0])
	lib.Sink(x.s[x.at("b")].v) // @sink(ConstCallee)
}

func setConstCallee(e *ConstCalleeElem) { e.k = "b" }

type ConstValueElem struct{ k, v string }

type ConstValue struct{ s []ConstValueElem }

func (x *ConstValue) at(k string) int {
	for i := range x.s {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, ConstValueElem{k: k})
	return len(x.s) - 1
}

// another field is written at a constant index
func ViaConstValueC() {
	x := &ConstValue{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(ConstValue)
	x.s[0].v = "v"
	lib.Sink(x.s[x.at("b")].v)
}

type UntouchedElem struct{ k, v string }

type Untouched struct{ s []UntouchedElem }

func (x *Untouched) at(k string) int {
	for i := range x.s {
		if x.s[i].k == k {
			return i
		}
	}
	x.s = append(x.s, UntouchedElem{k: k})
	return len(x.s) - 1
}

// nothing writes the key
func ViaUntouchedC() {
	x := &Untouched{}
	i := x.at("a")
	x.s[i].v = lib.Source() // @source(Untouched)

	lib.Sink(x.s[x.at("b")].v)
}

type NestedElem struct {
	K int
	V string
}

// a slice of slices
func ViaNestedF() {
	es := []NestedElem{{K: 1, V: lib.Source()}} // @source(Nested)
	g := [][]NestedElem{es}
	any2(&g)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(Nested)
		}
	}
}

type StructSliceElem struct {
	K int
	V string
}

// a struct that has the slice
func ViaStructSliceF() {
	es := []StructSliceElem{{K: 1, V: lib.Source()}} // @source(StructSlice)
	b := struct{ R []StructSliceElem }{es}
	any2(&b)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(StructSlice)
		}
	}
}

type MapSliceElem struct {
	K int
	V string
}

// a map of slices
func ViaMapSliceF() {
	es := []MapSliceElem{{K: 1, V: lib.Source()}} // @source(MapSlice)
	m := map[string][]MapSliceElem{"a": es}
	any2(&m)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(MapSlice)
		}
	}
}

type ArrayElem struct {
	K int
	V string
}

// a struct that has an array
func ViaArrayF() {
	es := []ArrayElem{{K: 1, V: lib.Source()}} // @source(Array)
	a := &struct{ R [1]ArrayElem }{}
	copy(a.R[:], es)
	any2(a)
	for _, e := range a.R[:] {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(Array)
		}
	}
}

type GenericPointerElem struct {
	K int
	V string
}

type GenericPointerPointer[T any] *T

// a named pointer type with a type parameter
func ViaGenericPointerF() {
	es := []GenericPointerElem{{K: 1, V: lib.Source()}} // @source(GenericPointer)
	any2(GenericPointerPointer[[]GenericPointerElem](&es))
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(GenericPointer)
		}
	}
}

type GenericElemPointerElem struct {
	K int
	V string
}

type GenericElemPointerPointer[T any] *T

// a named pointer type with a type parameter, of an element of a slice that append builds
func ViaGenericElemPointerF() {
	var es []GenericElemPointerElem
	var a GenericElemPointerElem
	a.K = 1
	a.V = lib.Source() // @source(GenericElemPointer)
	es = append(es, a)
	any2(GenericElemPointerPointer[GenericElemPointerElem](&es[len(es)-1]))
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(GenericElemPointer)
		}
	}
}

type GenericStructElem struct {
	K int
	V string
}

type GenericStructWrap[T any] struct{ R []T }

// a generic struct
func ViaGenericStructF() {
	es := []GenericStructElem{{K: 1, V: lib.Source()}} // @source(GenericStruct)
	w := GenericStructWrap[GenericStructElem]{es}
	any2(&w)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(GenericStruct)
		}
	}
}

type HeldFieldElem struct {
	K int
	V string
}

// a pointer to an element behind a pointer field
func ViaHeldFieldF() {
	es := []HeldFieldElem{{K: 1, V: lib.Source()}} // @source(HeldField)
	b := struct{ P *HeldFieldElem }{&es[len(es)-1]}
	any2(&b)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(HeldField)
		}
	}
}

type OwnPointerFieldElem struct {
	K int
	V string
}

// a pointer field where no address of an element is held
func ViaOwnPointerFieldC() {
	es := []OwnPointerFieldElem{{K: 1, V: lib.Source()}} // @source(OwnPointerField)
	b := struct{ P *OwnPointerFieldElem }{&OwnPointerFieldElem{}}
	any2(&b)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type LocalCopyElem struct {
	K int
	V string
}

// a variable of the function
func ViaLocalCopyC() {
	es := []LocalCopyElem{{K: 1, V: lib.Source()}} // @source(LocalCopy)
	var x LocalCopyElem
	any2(&x)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type ByValueElem struct {
	K int
	V string
}

// a slice that append builds and a struct that has it, by value, which are only read
func ViaByValueC() {
	var es []ByValueElem
	var a ByValueElem
	a.K = 1
	a.V = lib.Source() // @source(ByValue)
	es = append(es, a)
	_, _ = json.Marshal(es)
	_, _ = json.Marshal(struct{ R []ByValueElem }{es})
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type GenericLocalElem struct {
	K int
	V string
}

type GenericLocalPointer[T any] *T

// a named pointer type to a variable of the function
func ViaGenericLocalC() {
	es := []GenericLocalElem{{K: 1, V: lib.Source()}} // @source(GenericLocal)
	var x GenericLocalElem
	any2(GenericLocalPointer[GenericLocalElem](&x))
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type OtherSliceElem struct {
	K int
	V string
}

// the slices of another type
func ViaOtherSliceC() {
	es := []OtherSliceElem{{K: 1, V: lib.Source()}} // @source(OtherSlice)
	g := [][]string{{"a"}}
	any2(&g)
	for _, e := range es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type UnexportedElem struct {
	K int
	V string
}

type store interface{ get() string }

type Unexported struct{ es []UnexportedElem }

func (u *Unexported) get() string {
	for _, e := range u.es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
	return ""
}

// a struct with the slice in an unexported field, used through an interface: reflection cannot write it
func ViaUnexportedC() {
	x := &Unexported{}
	var a UnexportedElem
	a.K = 1
	a.V = lib.Source() // @source(Unexported)
	x.es = append(x.es, a)
	var s store = x
	_ = s.get()
}

type PrintedElem struct {
	K int
	V string
}

type Printed struct{ es []PrintedElem }

// the same, printed
func ViaPrintedC() {
	x := &Printed{}
	var a PrintedElem
	a.K = 1
	a.V = lib.Source() // @source(Printed)
	x.es = append(x.es, a)
	fmt.Println(x)
	for _, e := range x.es {
		if e.K == 2 {
			lib.Sink(e.V)
		}
	}
}

type UnsafeElem struct {
	K int
	V string
}

// unsafe.Pointer reaches an unexported field
func ViaUnsafeF() {
	var es []UnsafeElem
	var a UnsafeElem
	a.K = 1
	a.V = lib.Source() // @source(Unsafe)
	es = append(es, a)
	b := struct{ es []UnsafeElem }{es}
	_ = unsafe.Pointer(&b)
	for _, e := range b.es {
		if e.K == 2 {
			lib.Sink(e.V) // @sink(Unsafe)
		}
	}
}
