package fold

import (
	"os"
	"os/exec"
)

// Rec has every field copied by Copy.
type Rec struct {
	A string
	B string
	C string
}

// Copy writes every field of its argument to the same field of the result: foldable.
func Copy(r Rec) Rec {
	var o Rec
	o.A = r.A
	o.B = r.B
	o.C = r.C
	return o
}

// Chain calls Copy twice.
func Chain(r Rec) Rec { return Copy(Copy(r)) }

// Partial copies two of three fields: not foldable.
func Partial(r Rec) Rec {
	var o Rec
	o.A = r.A
	o.B = r.B
	return o
}

// Moved writes a field to another: not foldable.
func Moved(r Rec) Rec {
	var o Rec
	o.A = r.B
	o.B = r.A
	o.C = r.C
	return o
}

// Generic has no fixed field list: not foldable.
type Generic[T any] struct {
	A T
	B T
}

func CopyG[T any](g Generic[T]) Generic[T] {
	var o Generic[T]
	o.A = g.A
	o.B = g.B
	return o
}

func src() Rec {
	var r Rec
	r.A = os.Getenv("X")
	return r
}

// Each function below reaches the sink with one field of what a function returned; the name says whether it is found.
func ChainA_found()   { c := Chain(src()); exec.Command(c.A) }
func ChainB_clean()   { c := Chain(src()); exec.Command(c.B) }
func CopyA_found()    { c := Copy(src()); exec.Command(c.A) }
func CopyC_clean()    { c := Copy(src()); exec.Command(c.C) }
func PartialA_found() { c := Partial(src()); exec.Command(c.A) }
func PartialC_clean() { c := Partial(src()); exec.Command(c.C) }
func MovedB_found()   { c := Moved(src()); exec.Command(c.B) }
func MovedA_clean()   { c := Moved(src()); exec.Command(c.A) }
func GenericB_clean() {
	var g Generic[string]
	g.A = os.Getenv("X")
	c := CopyG(g)
	exec.Command(c.B)
}
func GenericA_found() {
	var g Generic[string]
	g.A = os.Getenv("X")
	c := CopyG(g)
	exec.Command(c.A)
}
