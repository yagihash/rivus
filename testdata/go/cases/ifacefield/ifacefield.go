package ifacefield

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"example.com/cases/lib"
)

// A model writes to a writer held in a field, or through a pointer in one: what it points to is written.

type page struct{ out io.Writer }
type H struct{ d any }

func A() {
	b := &bytes.Buffer{}
	p := &page{b}
	fmt.Fprint(p.out, lib.Source()) // @source(n1)
	lib.Sink(b.String())            // @sink(n1)
}
func B() {
	b := &bytes.Buffer{}
	p := &page{b}
	io.WriteString(p.out, lib.Source()) // @source(n2)
	lib.Sink(b.String())                // @sink(n2)
}
func C() {
	b := &bytes.Buffer{}
	p := &page{b}
	p.out.Write([]byte(lib.Source())) // @source(n3)
	lib.Sink(b.String())              // @sink(n3)
}
func (p *page) put(s string) { fmt.Fprint(p.out, s) }
func D() {
	b := &bytes.Buffer{}
	p := &page{b}
	p.put(lib.Source())
	lib.Sink(b.String()) // not reached: noted at the write in put
}
func (p *page) head() { fmt.Fprint(p.out, "const") } // no note: nothing tainted is written

// a pointer in a field of the type any, which a model writes through

func fieldPtr(s string, h *H) { json.Unmarshal([]byte(s), h.d) }
func G() {
	var v string
	fieldPtr(lib.Source(), &H{&v}) // @source(n7)
	lib.Sink(v)                    // @sink(n7)
}
func scanf(s string, h *H) { fmt.Sscanf(s, "%s", h.d) }
func I() {
	var v string
	scanf(lib.Source(), &H{&v}) // @source(n8)
	lib.Sink(v)                 // @sink(n8)
}

type mine struct{ s string }

func (m *mine) Write(b []byte) (int, error) { m.s = string(b); return len(b), nil }
func K() {
	m := &mine{}
	p := &page{m}
	p.out.Write([]byte(lib.Source())) // @source(n10)
	lib.Sink(m.s)                     // @sink(n10)
}

type bufp struct{ out *bytes.Buffer }

func L() {
	b := &bytes.Buffer{}
	p := &bufp{b}
	fmt.Fprint(p.out, lib.Source()) // @source(n11)
	lib.Sink(b.String())            // @sink(n11)
}
func M() {
	b := &bytes.Buffer{}
	ws := []io.Writer{b}
	fmt.Fprint(ws[0], lib.Source()) // @source(n12)
	lib.Sink(b.String())            // @sink(n12)
}
func N() {
	b := &bytes.Buffer{}
	ws := map[string]io.Writer{"a": b}
	fmt.Fprint(ws["a"], lib.Source()) // @source(n13)
	lib.Sink(b.String())              // @sink(n13)
}

// a writer of a wider interface type, which is converted to the io.Writer that the model takes

type rw struct{ out io.ReadWriter }

func (p *rw) put(s string) { fmt.Fprint(p.out, s) }
func O() {
	b := &bytes.Buffer{}
	p := &rw{b}
	fmt.Fprint(p.out, lib.Source()) // @source(n14)
	lib.Sink(b.String())            // @sink(n14)
}
func P() {
	b := &bytes.Buffer{}
	p := &rw{b}
	p.put(lib.Source())
	lib.Sink(b.String()) // not reached: noted at the write in put
}

// controls: another field, another variable

type two struct{ a, b io.Writer }

func Q() {
	b, c := &bytes.Buffer{}, &bytes.Buffer{}
	p := &two{b, c}
	fmt.Fprint(p.a, lib.Source())
	lib.Sink(c.String())
}
func R() {
	b, c := &bytes.Buffer{}, &bytes.Buffer{}
	p, q := &page{b}, &page{c}
	fmt.Fprint(p.out, lib.Source())
	fmt.Fprint(q.out, "const")
	lib.Sink(c.String())
}

func T() {
	var v, other string
	fieldPtr(lib.Source(), &H{&v})
	lib.Sink(other)
}
