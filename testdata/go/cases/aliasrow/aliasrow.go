package aliasrow

import (
	"bufio"
	"bytes"
	"io"

	"example.com/cases/lib"
)

// The writers of rows.yaml: the result of bufio.NewWriter and io.MultiWriter is by its row the same storage as the
// interface they are given, so a write through it is a write to what that refers to. A line ending in "noted" is a write
// whose target cannot be told.

func direct() {
	var b bytes.Buffer
	x := bufio.NewWriter(&b)
	x.WriteString(lib.Source()) // @source(direct)
	lib.Sink(b.String())        // @sink(direct)
}

func multi() {
	var b, c bytes.Buffer
	x := io.MultiWriter(&b, &c)
	io.WriteString(x, lib.Source()) // @source(multi)
	lib.Sink(c.String())            // @sink(multi)
}

func nested() {
	var b bytes.Buffer
	x := bufio.NewWriter(io.MultiWriter(&b))
	x.WriteString(lib.Source()) // @source(nested)
	lib.Sink(b.String())        // @sink(nested)
}

func send(o io.Writer, v string) {
	x := bufio.NewWriter(o)
	x.WriteString(v)
}

func passed() {
	var b bytes.Buffer
	send(&b, lib.Source()) // @source(passed)
	lib.Sink(b.String())   // @sink(passed)
}

func wrap(o io.Writer) *bufio.Writer { return bufio.NewWriter(o) } // kept

func wrapped() {
	var b bytes.Buffer
	x := wrap(&b)
	x.WriteString(lib.Source()) // @source(wrapped)
	lib.Sink(b.String())        // @sink(wrapped)
}

type S struct {
	b *bufio.Writer
	w io.Writer
}

func newS(o io.Writer) *S { return &S{b: bufio.NewWriter(o)} } // kept

func constructed() {
	var b bytes.Buffer
	s := newS(&b)
	s.b.WriteString(lib.Source()) // @source(constructed)
	lib.Sink(b.String())          // @sink(constructed)
}

func (s *S) set(o io.Writer) { s.b = bufio.NewWriter(o) } // kept

func setter() {
	var b bytes.Buffer
	s := &S{}
	s.set(&b)
	s.b.WriteString(lib.Source()) // @source(setter)
	lib.Sink(b.String())          // @sink(setter)
}

func otherBuffer() {
	var b, c bytes.Buffer
	x := bufio.NewWriter(&b)
	x.WriteString(lib.Source())
	lib.Sink(c.String())
}

func constant() {
	var b bytes.Buffer
	x := bufio.NewWriter(&b)
	x.WriteString("v")
	lib.Sink(b.String())
}

var shared bytes.Buffer

var sharedWriter io.Writer = &shared

var kept *bufio.Writer

func get() io.Writer { return &shared }

func fromCall() {
	x := bufio.NewWriter(get())
	x.WriteString(lib.Source()) // noted
}

func fromVariable() {
	x := bufio.NewWriter(sharedWriter)
	x.WriteString(lib.Source()) // noted
}

func fromField(s *S) {
	x := bufio.NewWriter(s.w)
	x.WriteString(lib.Source()) // noted
}

func fromElement(ws []io.Writer) {
	x := bufio.NewWriter(ws[0])
	x.WriteString(lib.Source()) // noted
}

func fromAssertion(a any) {
	var b any = shared
	x := bufio.NewWriter(b.(io.Writer))
	x.WriteString(lib.Source()) // noted
}

func fromCapture() {
	var b bytes.Buffer
	var o io.Writer = &b
	func() {
		x := bufio.NewWriter(o)
		x.WriteString(lib.Source()) // noted
	}()
}

func madeByACall() {
	o := fresh()
	x := bufio.NewWriter(o)
	x.WriteString(lib.Source())          // @source(madeByACall) noted
	lib.Sink(o.(*bytes.Buffer).String()) // @sink(madeByACall)
}

func fresh() io.Writer { return &bytes.Buffer{} }

// what a row makes, converted to an interface, is what the row makes
func converted(o io.Writer) io.Writer { return bufio.NewWriter(o) } // kept

type T struct{ w io.Writer }

func newT(o io.Writer) *T { return &T{w: bufio.NewWriter(o)} } // kept

func constructedInterface() {
	var b bytes.Buffer
	t := newT(&b)
	io.WriteString(t.w, lib.Source()) // @source(constructedInterface)
	lib.Sink(b.String())              // @sink(constructedInterface)
}

// a packed variadic argument is passed to the call, not kept
func packed(o io.Writer) {
	x := io.MultiWriter(bufio.NewWriter(o), io.Discard)
	io.WriteString(x, "v")
}

// a kept writer that a branch chose: each call that made one has the note
func branchConstructed(o io.Writer, c bool) *S {
	x := bufio.NewWriter(o) // kept
	if c {
		x = bufio.NewWriter(io.MultiWriter(o)) // kept
	}
	return &S{b: x}
}

func (s *S) branchSet(o io.Writer, c bool) {
	x := bufio.NewWriter(o) // kept
	if c {
		x = bufio.NewWriter(io.MultiWriter(o)) // kept
	}
	s.b = x
}

func branchReturned(o io.Writer, c bool) io.Writer {
	x := bufio.NewWriter(o) // kept
	if c {
		x = bufio.NewWriter(io.MultiWriter(o)) // kept
	}
	return x
}

func fromSlice(ws []io.Writer) {
	x := io.MultiWriter(ws...)
	io.WriteString(x, lib.Source()) // noted
}

func wrapUnknown() *bufio.Writer { return bufio.NewWriter(get()) } // kept

func throughAWrapper() {
	x := wrapUnknown()
	x.WriteString(lib.Source())
}

func inField() {
	s := &S{b: bufio.NewWriter(get())} // kept
	s.b.WriteString(lib.Source())
}

func inVariable() {
	kept = bufio.NewWriter(get()) // kept
	kept.WriteString(lib.Source())
}

func constructedUnknown() {
	s := newS(get())              // noted
	s.b.WriteString(lib.Source()) // noted
}
