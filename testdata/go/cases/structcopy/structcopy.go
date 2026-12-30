package structcopy

import (
	"bytes"
	"fmt"
	"io"

	"example.com/cases/lib"
)

// A struct or an array held by value holds the pointers that were put into it: a write through one of them is a write to the
// object of the variable that was put there.

type obj struct{ v, w string }
type pair struct{ first, second *obj }
type gen[E any] struct{ first, second E }
type outer struct{ in pair }
type page struct{ out *bytes.Buffer }
type strp struct{ p *string }

func Literal() {
	a, b := &obj{}, &obj{}
	h := pair{a, b}
	h.first.v = lib.Source() // @source(n1)
	lib.Sink(a.v)            // @sink(n1)
	lib.Sink(b.v)
	lib.Sink(a.w)
}

func Generic() {
	a, b := &obj{}, &obj{}
	h := gen[*obj]{a, b}
	h.first.v = lib.Source() // @source(n2)
	lib.Sink(a.v)            // @sink(n2)
	lib.Sink(b.v)
}

func Copied() {
	a, b := &obj{}, &obj{}
	h := pair{a, b}
	g := h
	g.first.v = lib.Source() // @source(n3)
	lib.Sink(a.v)            // @sink(n3)
	lib.Sink(b.v)
}

func Nested() {
	a, b := &obj{}, &obj{}
	o := outer{pair{a, b}}
	o.in.first.v = lib.Source() // @source(n4)
	lib.Sink(a.v)               // @sink(n4)
	lib.Sink(b.v)
}

func NestedCopied() {
	a, b := &obj{}, &obj{}
	o := outer{pair{a, b}}
	in := o.in
	in.first.v = lib.Source() // @source(n5)
	lib.Sink(a.v)             // @sink(n5)
	lib.Sink(b.v)
}

func Array() {
	a, b := &obj{}, &obj{}
	h := [2]*obj{a, b}
	g := h
	g[0].v = lib.Source() // @source(n6)
	lib.Sink(a.v)         // @sink(n6)
	lib.Sink(a.w)
}

func SliceOfStructs() {
	a, b := &obj{}, &obj{}
	h := []pair{{a, b}}
	h[0].first.v = lib.Source() // @source(n7)
	lib.Sink(a.v)               // @sink(n7)
	lib.Sink(b.v)
}

func MapOfStructs() {
	a, b := &obj{}, &obj{}
	h := map[string]pair{"k": {a, b}}
	h["k"].first.v = lib.Source() // @source(n8)
	lib.Sink(a.v)                 // @sink(n8)
	lib.Sink(b.v)
}

func write(h pair, s string) { h.first.v = s }

func Passed() {
	a, b := &obj{}, &obj{}
	write(pair{a, b}, lib.Source()) // @source(n9)
	lib.Sink(a.v)                   // @sink(n9)
	lib.Sink(b.v)
}

func newPair(a, b *obj) pair { return pair{a, b} }

func newPairInVariable(a, b *obj) pair {
	h := pair{a, b}
	return h
}

func newOuter(a, b *obj) outer { return outer{pair{a, b}} }

func Constructed() {
	a, b := &obj{}, &obj{}
	h := newPair(a, b)
	h.first.v = lib.Source() // @source(n10)
	lib.Sink(a.v)            // @sink(n10)
	lib.Sink(b.v)
}

func ConstructedInVariable() {
	a, b := &obj{}, &obj{}
	h := newPairInVariable(a, b)
	h.first.v = lib.Source() // @source(n11)
	lib.Sink(a.v)            // @sink(n11)
	lib.Sink(b.v)
}

func ConstructedAndPassed() {
	a, b := &obj{}, &obj{}
	write(newPair(a, b), lib.Source()) // @source(n12)
	lib.Sink(a.v)                      // @sink(n12)
	lib.Sink(b.v)
}

func ConstructedNested() {
	a, b := &obj{}, &obj{}
	o := newOuter(a, b)
	o.in.first.v = lib.Source() // @source(n13)
	lib.Sink(a.v)               // @sink(n13)
	lib.Sink(b.v)
}

// The same with a writer in a field.

func newPage(b *bytes.Buffer) page { return page{b} }

func fill(p page, s string) { p.out.WriteString(s) }

func WriterCopied() {
	b := &bytes.Buffer{}
	p := page{b}
	fmt.Fprint(p.out, lib.Source()) // @source(n14)
	lib.Sink(b.String())            // @sink(n14)
}

func WriterConstructed() {
	b := &bytes.Buffer{}
	p := newPage(b)
	fmt.Fprint(p.out, lib.Source()) // @source(n15)
	lib.Sink(b.String())            // @sink(n15)
}

func WriterPassed() {
	b := &bytes.Buffer{}
	fill(page{b}, lib.Source()) // @source(n16)
	lib.Sink(b.String())        // @sink(n16)
}

func PointerToString() {
	v := ""
	h := strp{&v}
	*h.p = lib.Source() // @source(n17)
	lib.Sink(v)         // @sink(n17)
}

func PointerToStringInPointedStruct() {
	v := ""
	h := &strp{&v}
	*h.p = lib.Source() // @source(n18)
	lib.Sink(v)         // @sink(n18)
}

// The same with the writer held in a field of an interface type.

type sink struct{ out io.Writer }

func newSink(b *bytes.Buffer) sink { return sink{b} }

func InterfaceCopied() {
	b := &bytes.Buffer{}
	p := sink{b}
	q := p
	fmt.Fprint(q.out, lib.Source()) // @source(n19)
	lib.Sink(b.String())            // @sink(n19)
}

func InterfaceConstructed() {
	b := &bytes.Buffer{}
	p := newSink(b)
	fmt.Fprint(p.out, lib.Source()) // @source(n20)
	lib.Sink(b.String())            // @sink(n20)
}

func put(p sink, s string) { fmt.Fprint(p.out, s) }

func InterfacePassed() {
	b := &bytes.Buffer{}
	put(sink{b}, lib.Source()) // @source(n21)
	lib.Sink(b.String())       // @sink(n21)
}

// Copies that go round in a loop hold what each of them holds.
func CopiedRound(n int) {
	a, b, c := &obj{}, &obj{}, &obj{}
	h := pair{first: a}
	g := pair{first: b}
	for i := 0; i < n; i++ {
		t := h
		h = g
		g = t
		h.first.v = lib.Source() // @source(n22)
		g.first.w = lib.Source() // @source(n23)
	}
	lib.Sink(a.v) // @sink(n22)
	lib.Sink(b.v) // @sink(n22)
	lib.Sink(a.w) // @sink(n23)
	lib.Sink(b.w) // @sink(n23)
	lib.Sink(c.v)
}

// The same when the struct is copied out of one that is held by pointer: the pointers inside the copy are those of the
// original, and a field of the copy of its own is not.

type record struct {
	first, second *obj
	name          string
}

func newRecord() *record { return &record{first: &obj{}, second: &obj{}} }

func StarCopied() {
	q := newRecord()
	a := new(record)
	*a = *q
	a.first.v = lib.Source() // @source(n24)
	lib.Sink(q.first.v)      // @sink(n24)
	lib.Sink(q.second.v)
}

func StarCopiedOwnField() {
	q := newRecord()
	a := new(record)
	*a = *q
	a.name = lib.Source()
	lib.Sink(q.name)
}

func StarCopiedToVariable() {
	q := newRecord()
	b := *q
	b.first.v = lib.Source() // @source(n25)
	lib.Sink(q.first.v)      // @sink(n25)
	b.name = lib.Source()
	lib.Sink(q.name)
}

func storeInto(r record, s string) {
	a := new(record)
	*a = r
	a.first.v = s
}

func StarCopiedParameterByValue() {
	q := newRecord()
	storeInto(*q, lib.Source()) // @source(n26)
	lib.Sink(q.first.v)         // @sink(n26)
}

func shallow(q *record) *record {
	a := new(record)
	*a = *q
	return a
}

func StarCopiedByFunction() {
	q := newRecord()
	a := shallow(q)
	a.first.v = lib.Source() // @source(n27)
	lib.Sink(q.first.v)      // @sink(n27)
	lib.Sink(q.second.v)
}

func StarCopiedByFunctionOwnField() {
	q := newRecord()
	a := shallow(q)
	a.name = lib.Source()
	lib.Sink(q.name)
}

func shallowAgain(q *record) *record { return shallow(q) }

func StarCopiedByTwoFunctions() {
	q := newRecord()
	a := shallowAgain(q)
	a.first.v = lib.Source() // @source(n28)
	lib.Sink(q.first.v)      // @sink(n28)
}

func copyOfValue(r record) *record {
	a := r
	return &a
}

func StarCopiedByFunctionOfValue() {
	q := newRecord()
	a := copyOfValue(*q)
	a.first.v = lib.Source() // @source(n29)
	lib.Sink(q.first.v)      // @sink(n29)
}

type holder struct{ in record }

func embedCopy(q *record) *holder { return &holder{in: *q} }

func StarCopiedIntoField() {
	q := newRecord()
	h := embedCopy(q)
	h.in.first.v = lib.Source() // @source(n30)
	lib.Sink(q.first.v)         // @sink(n30)
	h.in.name = lib.Source()
	lib.Sink(q.name)
}

// Into an object that a call made: the store is through a pointer that is not the variable the function made.
func StarCopiedIntoAResult() {
	q := newRecord()
	a := newRecord()
	*a = *q
	a.first.v = lib.Source() // @source(n31)
	lib.Sink(q.first.v)      // @sink(n31)
}

// The original is held by pointer in the parameter: the copy is of what the caller put there.
type wrapping struct{ in *record }

func fieldOf(h *wrapping) *record {
	a := *h.in
	return &a
}

func StarCopiedThroughAParameter() {
	q := newRecord()
	h := &wrapping{in: q}
	a := fieldOf(h)
	a.first.v = lib.Source() // @source(n32)
	lib.Sink(q.first.v)      // @sink(n32)
	lib.Sink(h.in.first.v)   // @sink(n32)
	lib.Sink(q.second.v)
	a.name = lib.Source()
	lib.Sink(q.name)
}

type nesting struct{ wrap *wrapping }

func fieldOfField(n *nesting) *record {
	a := new(record)
	*a = *n.wrap.in
	return a
}

func StarCopiedThroughTwoPointers() {
	q := newRecord()
	a := fieldOfField(&nesting{wrap: &wrapping{in: q}})
	a.first.v = lib.Source() // @source(n33)
	lib.Sink(q.first.v)      // @sink(n33)
}
