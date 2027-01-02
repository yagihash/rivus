// What a constructor called through a function value hands back and is handed on (aliashandon.go): it is the second
// argument that the result holds. Read one off, it is the first, and what the callers of relay are told is lost.

package valuecalloperands

import "example.com/cases/lib"

type box struct{ p *N }

func newBox(a, p *N) *box { return &box{p} }

func relay(a, p *N) *box {
	f := newBox
	b := f(a, p)
	return &box{b.p}
}

func HandedOn() {
	a, p := &N{}, &N{}
	r := relay(a, p)
	r.p.s = lib.Source() // @source(handed)
	lib.Sink(a.s)        // @sink(none)
	lib.Sink(p.s)        // @sink(handed)
}
