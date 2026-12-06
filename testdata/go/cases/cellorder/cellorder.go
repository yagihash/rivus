// Package cellorder: a read of a cell of the function (a variable whose address is taken, an array or a struct that is a
// value) does not see a write that runs only after it. A function whose name ends in F has a flow, one that ends in C
// has none.
package cellorder

import "example.com/cases/lib"

type acc struct{ base string }

func (a acc) get() string { return a.base }

func fill(p *[2]string) { p[0] = lib.Source() }

// the copy is made before the write: the write does not reach it
func ArrayCopyC() {
	a := [2]string{"x", "y"}
	b := a
	a[0] = lib.Source()
	lib.SinkAny(b[0])
}

// the write is before the copy
func ArrayCopyF() {
	a := [2]string{"x", "y"}
	a[0] = lib.Source()
	b := a
	lib.SinkAny(b[0])
}

// a value receiver binds a copy when the method value is made
func MethodValueC() {
	a := acc{base: "x"}
	f := a.get
	a.base = lib.Source()
	lib.SinkAny(f())
}

func MethodValueF() {
	a := acc{base: "x"}
	a.base = lib.Source()
	f := a.get
	lib.SinkAny(f())
}

// ranging over an array ranges over a copy made before the loop; the write is in the loop
func RangeC() {
	a := [2]string{"x", "y"}
	c := lib.Source()
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	lib.SinkAny(r)
}

// the same write, and the array is copied in the loop: the write of one round is seen by the copy of the next
func LoopCopyF(n int) {
	a := [2]string{"x", "y"}
	r := ""
	for i := 0; i < n; i++ {
		b := a
		r += b[0]
		a[0] = lib.Source()
	}
	lib.SinkAny(r)
}

// a write in a branch, the copy after the branch
func BranchF(ok bool) {
	a := [2]string{"x", "y"}
	if ok {
		a[0] = lib.Source()
	}
	b := a
	lib.SinkAny(b[0])
}

// a write in a branch that does not reach the copy: the branches of an if are two ways
func BranchC(ok bool) {
	a := [2]string{"x", "y"}
	var b [2]string
	if ok {
		b = a
	} else {
		a[0] = lib.Source()
	}
	lib.SinkAny(b[0])
}

// the address of the array is given to a function: it may write at any time, so the order is not looked at
func EscapedF() {
	a := [2]string{"x", "y"}
	b := a
	fill(&a)
	lib.SinkAny(b[0])
}

// the address is kept in a pointer that is given to a goroutine
func GoroutineF() {
	a := [2]string{"x", "y"}
	done := make(chan bool)
	go func() {
		a[0] = lib.Source()
		done <- true
	}()
	b := a
	<-done
	lib.SinkAny(b[0])
}

// a variable that a closure captured
func CapturedF() {
	x := "x"
	f := func() { x = lib.Source() }
	y := x
	f()
	lib.SinkAny(y)
}

// the write goes through an address taken of the array (addr_of): it is the write of a, made where it runs
func AddrWriteC() {
	var a [2]string
	b := a
	p := &a
	p[0] = lib.Source()
	lib.SinkAny(b[0])
}

func AddrWriteF() {
	var a [2]string
	p := &a
	p[0] = lib.Source()
	b := a
	lib.SinkAny(b[0])
}
