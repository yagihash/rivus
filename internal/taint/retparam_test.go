package taint

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A parameter or a receiver that a callee returns as it is, is the same object in the caller (testdata/go/cases/retparam).
func TestReturnedParam(t *testing.T) { checkCase(t, "retparam") }

// The result of a call that only hands back its receiver has no object of its own: a chain of such calls is one object, whatever
// its length (each result would otherwise hold one more object than the last, and the work would grow with the cube of the length
// without the counters of the work saying it). A function that may hand back something else keeps the result's own object, and so
// does the call of a function value that the caller does not decide itself (what else the value holds may write to it) and a call
// through an interface (there the result also holds the places the value is at).
func TestReturnedParamHasNoObjectOfItsOwn(t *testing.T) {
	l := loadModule(t, "package zz\n\ntype O struct{ A string }\n\n"+
		"func (o *O) W(s string) *O { o.A = s; return o }\n\n"+
		"func (o *O) orNil(c bool) *O {\n\tif c {\n\t\treturn nil\n\t}\n\treturn o\n}\n\n"+
		"func (o *O) orNew(c bool) *O {\n\tif c {\n\t\treturn o\n\t}\n\treturn &O{}\n}\n\n"+
		"func F(o *O, s string) {\n\to.W(s).W(s).W(s).orNil(s == \"\")\n}\n\n"+
		"func G(o *O, s string) {\n\to.orNew(s == \"\")\n}\n\n"+
		"func H(o *O) {\n\tf := func(p *O) *O { return p }\n\tf(o)\n}\n\n"+
		"var hook = func(p *O) *O { return p }\n\nfunc I(o *O) {\n\thook(o)\n}\n\n"+
		"type w interface{ W(string) *O }\n\nfunc J(o *O) {\n\tvar i w = o\n\ti.W(\"\")\n}\n")
	e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
	e.Run()
	want := map[string]int{"zz.F": 1, "zz.G": 2, "zz.H": 1, "zz.I": 2, "zz.J": 3} // the locations of the result of each call
	checked := 0
	for fn := range e.summaries {
		n, ok := want[fn.ID]
		if !ok {
			continue
		}
		st := e.newState(fn)
		st.analyze()
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || len(in.Dsts) == 0 || in.Callee.Kind != ir.CalleeValue && !strings.Contains(in.Callee.Symbol, "zz.") {
					continue
				}
				checked++
				if ls := st.locs(in.Dsts[0]); len(ls) != n {
					t.Errorf("%s: the result of %s has %d locations, want %d", fn.ID, in.Callee.Symbol, len(ls), n)
				}
			}
		}
	}
	if checked != 8 {
		t.Errorf("%d calls checked, want 8", checked)
	}
}

// Setters that hand back their receiver, one after another: the work grows with their number, not with its square (what the
// summary says of the result is not written to an object that nothing reads).
func TestReturnedParamSettersStayLinear(t *testing.T) {
	adds := func(n int) int64 {
		var b strings.Builder
		b.WriteString("package zz\n\ntype O struct {\n")
		for i := range n {
			fmt.Fprintf(&b, "\tF%d string\n", i)
		}
		b.WriteString("}\n\n")
		for i := range n {
			fmt.Fprintf(&b, "func set%d(o *O, v string) *O { o.F%d = v; return o }\n", i, i)
		}
		b.WriteString("\nfunc F(s string) string {\n\to := &O{}\n")
		for i := range n {
			fmt.Fprintf(&b, "\to = set%d(o, s)\n", i)
		}
		b.WriteString("\treturn o.F0\n}\n")
		return int64(runGo(t, b.String(), emptyRules(), nil, 1).Stats.AddsTotal)
	}
	short, long := adds(10), adds(40)
	t.Log(short, long)
	if long > 6*short {
		t.Errorf("adds_total of 40 setters is %d, of 10 setters %d: more than 6 times, so it grows faster than the setters", long, short)
	}
}

// A pointer parameter that a callee returns as an interface value, or keeps in one it makes, is the same object in the caller
// (testdata/go/cases/retiface).
func TestReturnedParamInInterface(t *testing.T) { checkCase(t, "retiface") }

// A method that returns its receiver as an interface, chained: the write is to the object of the first receiver
// (testdata/go/cases/selfchain).
func TestChainedReceiverAsInterface(t *testing.T) { checkCase(t, "selfchain") }

// Each call of such a chain holds the object of the first receiver and not what every earlier call handed back: a long chain
// would otherwise hold one more place at each step, until a path is cut.
func TestChainedReceiverAsInterfaceStaysShort(t *testing.T) {
	var b strings.Builder
	b.WriteString("package p\n\ntype S interface{ Set(string) S }\ntype O struct{ a string }\ntype B struct{ o *O }\n\n")
	b.WriteString("func (b *B) Set(v string) S { b.o.a = v; return b }\n\nfunc F(s string) {\n\tvar q S = &B{&O{}}\n")
	b.WriteString(strings.Repeat("\tq = q.Set(s)\n", 100))
	b.WriteString("}\n")
	for _, u := range runGo(t, b.String(), emptyRules(), nil, 1).Uncertainties {
		if u.Kind == KindDepthLimit {
			t.Errorf("a chain of 100 setters: %s at %v: %s", u.Kind, u.Position, u.Detail)
		}
	}
}
