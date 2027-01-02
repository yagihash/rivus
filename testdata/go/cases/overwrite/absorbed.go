package overwrite

import (
	"strings"

	"example.com/cases/lib"
)

// A value written over a string made from that same value is a write of the element that the cell holds: the string
// made from it holds all of it, so the value alone adds no element. The read must count the second write, or the first
// one, which it overwrites, is the only one and nothing is seen.

type absorbBox struct{ a string }

func (b *absorbBox) set(s string) { b.a = s }

func absorbFieldF(x string) {
	b := &absorbBox{}
	b.a = "zz" + x
	b.a = x
	lib.Sink(b.a)
}

func absorbSetterF(x string) {
	b := &absorbBox{}
	b.set("p" + x)
	b.set(x)
	lib.Sink(b.a)
}

func absorbFromFieldF(in absorbBox) {
	var b absorbBox
	b.a = "zz" + in.a
	b.a = in.a
	lib.Sink(b.a)
}

func absorbPartF(x string) {
	var b absorbBox
	b.a = strings.TrimSpace(x)
	b.a = x[1:]
	lib.Sink(b.a)
}

func absorbSet(p *string, x string) { *p = x }

func absorbVarAddrF(x string) {
	u := "zz" + x
	absorbSet(&u, x)
	lib.Sink(u)
}

func absorbPointerF(x string) {
	u := "zz" + x
	p := &u
	*p = x
	lib.Sink(u)
}

func absorbCopyF(x string) {
	var b absorbBox
	b.a = "zz" + x
	o := absorbBox{a: x}
	b = o
	lib.Sink(b.a)
}

func absorbConstAfterC(x string) {
	b := &absorbBox{}
	b.a = "zz" + x
	b.a = "c"
	lib.Sink(b.a)
}

func Absorbed() {
	x := lib.Source()
	absorbFieldF(x)
	absorbSetterF(x)
	absorbFromFieldF(absorbBox{a: x})
	absorbPartF(x)
	absorbVarAddrF(x)
	absorbPointerF(x)
	absorbCopyF(x)
	absorbConstAfterC(x)
}
