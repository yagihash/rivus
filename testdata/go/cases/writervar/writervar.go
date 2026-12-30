package writervar

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"example.com/cases/lib"
)

// A model writes to a writer that is read through a pointer or from a captured variable: where the function does not know
// what is there, the write does not reach the caller's object and is noted.

func ptr(s string, w *io.Writer) { fmt.Fprint(*w, s) }
func A() {
	var b strings.Builder
	var w io.Writer = &b
	ptr(lib.Source(), &w)
	lib.Sink(b.String())
}

func clos(s string, w io.Writer) { func() { fmt.Fprint(w, s) }() }
func B() {
	var b strings.Builder
	clos(lib.Source(), &b)
	lib.Sink(b.String())
}

func invoke(s string, w *io.Writer) { (*w).Write([]byte(s)) }

func localVar(s string) {
	var b strings.Builder
	var w io.Writer = &b
	func() { io.WriteString(w, s) }()
	lib.Sink(b.String())
}

// what is written is followed: no note

func direct(s string, w io.Writer) { fmt.Fprint(w, s) }
func C() {
	var b strings.Builder
	direct(lib.Source(), &b) // @source(direct)
	lib.Sink(b.String())     // @sink(direct)
}

func D() {
	var b strings.Builder
	s := lib.Source() // @source(captured)
	func() { fmt.Fprint(&b, s) }()
	lib.Sink(b.String()) // @sink(captured)
}

func E() {
	var b strings.Builder
	var w io.Writer = &b
	p := &w
	fmt.Fprint(*p, lib.Source()) // @source(known)
	lib.Sink(b.String())         // @sink(known)
}

// a response is where the data leaves: no note
func response(rw http.ResponseWriter, s string) { func() { fmt.Fprint(rw, s) }() }

// the function knows what the caller's variable holds, since it put it there: no note
type box struct{ w io.Writer }

func known(s string, x *box) {
	var b strings.Builder
	x.w = &b
	p := &x.w
	fmt.Fprint(*p, s)
	lib.Sink(b.String()) // @sink(put)
}
func F() { known(lib.Source(), &box{}) } // @source(put)

// a variable of the function is not one that the caller gave: no note
func mk() io.Writer { return &strings.Builder{} }

func own(s string) {
	w := mk()
	p := &w
	fmt.Fprint(*p, s)
}
