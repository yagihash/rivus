// Package fielddepth: a value written to a field deeper than the access path depth, and read by a function that is given
// an address in the middle of the path. The place of the address is cut at the depth before the steps of the slice and its
// element are added, so the cell lacks the steps in between, and the read has to be cut as the write was. A function whose
// name ends in F has a flow; one that ends in C has none (the object that is read is another one).
package fielddepth

import "example.com/cases/lib"

type Elem struct{ A string }

type Tail struct {
	S     []*Elem
	Other string
}

type L3 struct{ V Tail }

type L2 struct{ V L3 }

type L1 struct{ V L2 }

// D6 and the types below it have one level more than L1: the read of the callee is deeper by itself.
type D6 struct{ S []*Elem }
type D5 struct{ V D6 }
type D4 struct{ V D5 }
type D3 struct{ V D4 }
type D2 struct{ V D3 }
type D1 struct{ V D2 }

func read(a *L3) { lib.Sink(a.V.S[0].A) } // @sink(deep)

func readShallow(a *L3) { lib.Sink(a.V.S[0].A) } // @sink(shallow)

func readReturn(a *L3) string { return a.V.S[0].A }

func readInto(a *L3, out *string) { *out = a.V.S[0].A }

func readLong(a *D3) { lib.Sink(a.V.V.V.S[0].A) } // @sink(long)

func DeepF() {
	v := &L1{}
	v.V.V.V.S[0].A = lib.Source() // @source(deep)
	read(&v.V.V)
}

func LongF() {
	v := &D1{}
	v.V.V.V.V.V.S[0].A = lib.Source() // @source(long)
	readLong(&v.V.V)
}

func ReturnF() {
	v := &L1{}
	v.V.V.V.S[0].A = lib.Source() // @source(return)
	lib.Sink(readReturn(&v.V.V))  // @sink(return)
}

func OutF() {
	v := &L1{}
	v.V.V.V.S[0].A = lib.Source() // @source(out)
	var s string
	readInto(&v.V.V, &s)
	lib.Sink(s) // @sink(out)
}

// ShallowF is one level less: found without cutting the read.
func ShallowF() {
	v := &L2{}
	v.V.V.S[0].A = lib.Source() // @source(shallow)
	readShallow(&v.V)
}

// SameF reads in the function that writes.
func SameF() {
	v := &L1{}
	v.V.V.V.S[0].A = lib.Source() // @source(same)
	lib.Sink(v.V.V.V.S[0].A)      // @sink(same)
}

// OtherC gives the callee another object than the one written.
func OtherC() {
	v, w := &L1{}, &L1{}
	v.V.V.V.S[0].A = lib.Source() // @source(none)
	read(&w.V.V)
	lib.Sink(readReturn(&w.V.V)) // @sink(none)
}

func put(p *L1, q L3) {
	p.V.V = q
	read2(&p.V.V)
}

func read2(a *L3) { lib.Sink(a.V.S[0].A) } // @sink(put)

// PutF copies a value into the place that the callee is then given: found by the read of the whole path.
func PutF() {
	var q L3
	q.V.S = []*Elem{{}}
	q.V.S[0].A = lib.Source() // @source(put)
	put(&L1{}, q)
}

var rec int

func mutual(a string) {
	if rec < 3 {
		rec++
		mutualBack(a)
	}
}

func mutualBack(a string) {
	if rec < 3 {
		rec++
		mutual(a)
	}
}

func readEach(a *L1) {
	for _, r := range a.V.V.V.S {
		lib.Sink(r.A) // @sink(depths)
	}
}

// DepthsF: the caller is in a cycle of calls with another function, the callee is not: the two may cut at different
// depths.
func DepthsF() {
	v := &L1{}
	v.V.V.V.S = []*Elem{{}}
	v.V.V.V.S[0].A = lib.Source() // @source(depths)
	readEach(v)
	mutual("")
}
