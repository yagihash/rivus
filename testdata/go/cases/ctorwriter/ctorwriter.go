package ctorwriter

import (
	"bytes"
	"io"
	"net/http"

	"example.com/cases/lib"
)

// A function that makes an object holding the interface it was given: a write through the object is a write to what the
// caller put in.

type W struct{ w io.Writer }

func NewW(w io.Writer) *W { return &W{w} }

func (x *W) WriteString(s string) { x.w.Write([]byte(s)) } // noted

func method() {
	var b bytes.Buffer
	x := NewW(&b)
	x.WriteString(lib.Source()) // @source(method)
	lib.Sink(b.String())        // @sink(method)
}

func field() {
	var b bytes.Buffer
	x := NewW(&b)
	x.w.Write([]byte(lib.Source())) // @source(field)
	lib.Sink(b.String())            // @sink(field)
}

type outer struct{ in *W }

func newOuter(w io.Writer) *outer { return &outer{NewW(w)} }

func nested() {
	var b bytes.Buffer
	o := newOuter(&b)
	o.in.WriteString(lib.Source()) // @source(nested)
	lib.Sink(b.String())           // @sink(nested)
}

func value(w io.Writer) W { return W{w} }

func byValue() {
	var b bytes.Buffer
	x := value(&b)
	x.WriteString(lib.Source()) // @source(value)
	lib.Sink(b.String())        // @sink(value)
}

func passOn(w io.Writer, s string) { NewW(w).WriteString(s) }

func throughParameter() {
	var b bytes.Buffer
	passOn(&b, lib.Source()) // @source(passed)
	lib.Sink(b.String())     // @sink(passed)
}

func either(one bool, a, b io.Writer) *W {
	if one {
		a = b
	}
	return &W{a}
}

func merged() {
	var a, b bytes.Buffer
	either(true, &a, &b).WriteString(lib.Source()) // @source(merged)
	lib.Sink(a.String())                           // @sink(merged)
	lib.Sink(b.String())                           // @sink(merged)
}

// controls

func otherBuffer() {
	var b, other bytes.Buffer
	NewW(&b).WriteString(lib.Source())
	lib.Sink(other.String())
}

func constant() {
	var b bytes.Buffer
	x := NewW(&b)
	x.WriteString("const")
	lib.Sink(b.String())
	_ = lib.Source()
}

func discard() {
	var b bytes.Buffer
	NewW(io.Discard).WriteString(lib.Source())
	lib.Sink(b.String())
}

// A response is not told to be one through the field, so no xss is found; the note on the write in WriteString stays.
func response(rw http.ResponseWriter, r *http.Request) {
	NewW(rw).WriteString(r.FormValue("a"))
}

// A setter says that the field refers to what it was given: the write reaches it.
func (x *W) set(w io.Writer) { x.w = w }

func setter() {
	var b bytes.Buffer
	x := &W{}
	x.set(&b)
	x.WriteString(lib.Source()) // @source(setter)
	lib.Sink(b.String())        // @sink(setter)
}
