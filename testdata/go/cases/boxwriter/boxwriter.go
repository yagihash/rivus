package boxwriter

import (
	"bytes"
	"fmt"
	"io"

	"example.com/cases/lib"
)

// A writer that a function was given, put into a struct that it makes and written through the field of that struct, is
// still the writer of the caller. The sinks with no mark read a writer that nothing was written into.

type in struct{ out io.Writer }
type box struct{ w io.Writer }

func emit(p in, v string) {
	x := &box{p.out}
	fmt.Fprint(x.w, v)
}

func twice(p in, v string) {
	x := &box{p.out}
	y := &box{x.w}
	fmt.Fprint(y.w, v)
}

func other(p, q in, v string) {
	x := &box{p.out}
	y := &box{q.out}
	_ = y
	fmt.Fprint(x.w, v)
}

func Boxed() {
	var b, c bytes.Buffer
	emit(in{&b}, lib.Source()) // @source(n1)
	lib.Sink(b.String())       // @sink(n1)
	lib.Sink(c.String())
}

func BoxedTwice() {
	var b, c bytes.Buffer
	twice(in{&b}, lib.Source()) // @source(n2)
	lib.Sink(b.String())        // @sink(n2)
	lib.Sink(c.String())
}

func TheOtherBox() {
	var b, c bytes.Buffer
	other(in{&b}, in{&c}, lib.Source()) // @source(n3)
	lib.Sink(b.String())                // @sink(n3)
	lib.Sink(c.String())
}

func byValue(p in, v string) {
	x := box{p.out}
	fmt.Fprint(x.w, v)
}

func ByValue() {
	var b, c bytes.Buffer
	byValue(in{&b}, lib.Source()) // @source(n4)
	lib.Sink(b.String())          // @sink(n4)
	lib.Sink(c.String())
}
