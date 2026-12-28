// Package cellwide: one place that collects more parts of a parameter than a cell holds apart (maxCellElems) takes the
// whole parameter, so a field that dial never reads reaches the sink. The hop says so (cell_widened). Under the limit the
// parts stay apart and there is no note.
package cellwide

import "example.com/cases/lib"

type part struct{ f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 string }

func (p *part) all() string {
	return p.f0 + p.f1 + p.f2 + p.f3 + p.f4 + p.f5 + p.f6 + p.f7 + p.f8 + p.f9
}

// over reads 100 parts and addr, never q: the finding is there only because of the merge.
type over struct {
	addr, q                                string
	a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 part
}

func (c *over) dial() {
	s := c.a0.all() + c.a1.all() + c.a2.all() + c.a3.all() + c.a4.all() +
		c.a5.all() + c.a6.all() + c.a7.all() + c.a8.all() + c.a9.all()
	lib.Sink(c.addr + s) // @sink(over)
}

func runOver() {
	c := &over{addr: "db:5432"}
	c.q = lib.Source() // @source(over)
	c.dial()
}

// under reads 90 parts, addr and q: the flow of q is real.
type under struct {
	addr, q                            string
	a0, a1, a2, a3, a4, a5, a6, a7, a8 part
}

func (c *under) dial() {
	s := c.a0.all() + c.a1.all() + c.a2.all() + c.a3.all() + c.a4.all() +
		c.a5.all() + c.a6.all() + c.a7.all() + c.a8.all()
	lib.Sink(c.addr + s + c.q) // @sink(under)
}

func runUnder() {
	c := &under{addr: "db:5432"}
	c.q = lib.Source() // @source(under)
	c.dial()
}
