package seqorder

import (
	"sync"

	"example.com/cases/lib"
)

// A `go` statement whose argument is copied when the statement runs (a string, or the one element a channel carries): the
// order cannot change whether the value reaches the sink in the goroutine, so the path has no note of the `go` statement.
// What is shared across the goroutine boundary (a pointer, a captured variable, a slice, a struct that holds a pointer) keeps
// it. Each case's sink is in the function whose name starts with the case's letter.

// A: a named function gets a string and a `&wg`
func copyA(s string, wg *sync.WaitGroup) {
	defer wg.Done()
	lib.Sink(s)
}

func GoCopyA() {
	var wg sync.WaitGroup
	wg.Add(1)
	go copyA(lib.Source(), &wg)
	wg.Wait()
}

// C: the same in a loop
func copyC(s string, wg *sync.WaitGroup) {
	defer wg.Done()
	lib.Sink(s)
}

func GoCopyC() {
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go copyC(lib.Source(), &wg)
	}
	wg.Wait()
}

// L: a channel with one send
func copyL(ch chan string) { lib.Sink(<-ch) }

func GoCopyL() {
	ch := make(chan string, 1)
	ch <- lib.Source()
	go copyL(ch)
}

// B: a closure captures the value
func GoKeepB() {
	v := lib.Source()
	go func() { lib.Sink(v) }()
}

// D: the result comes back through a pointer and is read after Wait
func keepD(s string, out *string, wg *sync.WaitGroup) {
	defer wg.Done()
	*out = s
}

func GoKeepD() {
	var wg sync.WaitGroup
	var r string
	wg.Add(1)
	go keepD(lib.Source(), &r, &wg)
	wg.Wait()
	lib.Sink(r)
}

// E: the callee writes a global and the caller reads it
var keepEGlobal string

func keepE(s string) { keepEGlobal = s }

func GoKeepE() {
	go keepE(lib.Source())
	lib.Sink(keepEGlobal)
}

// F: the callee writes through a pointer argument
func keepF(p *string, s string) { *p = s }

func GoKeepF() {
	var x string
	go keepF(&x, lib.Source())
	lib.Sink(x)
}

// G: the pointer argument is written by the caller after the `go`
func keepG(p *string) { lib.Sink(*p) }

func GoKeepG() {
	var x string
	go keepG(&x)
	x = lib.Source()
}

// H: the slice argument is written after the `go`
func keepH(s []string) { lib.Sink(s[0]) }

func GoKeepH() {
	s := make([]string, 1)
	go keepH(s)
	s[0] = lib.Source()
}

// I: a struct that holds a pointer is passed by value
type ptrHolder struct{ p *string }

func keepI(h ptrHolder) { lib.Sink(*h.p) }

func GoKeepI() {
	x := lib.Source()
	go keepI(ptrHolder{&x})
}

// K: a channel with two sends (the note of the channel stays)
func keepK(ch chan string) { lib.Sink(<-ch) }

func GoKeepK() {
	ch := make(chan string, 2)
	ch <- lib.Source()
	ch <- "k"
	go keepK(ch)
}

// J: the source is written to the variable after the `go`; the goroutine got the old value
func copyJ(s string) { lib.Sink(s) }

func GoCopyJ() {
	x := "k"
	go copyJ(x)
	x = lib.Source()
	_ = x
}
