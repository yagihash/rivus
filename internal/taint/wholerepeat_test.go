package taint

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The table of when a longer part goes: only when the whole or the shorter part reads all that it reads. What reads what is
// written here, not asked of readingToo.
func TestDropRepeatedPartsByWhatTheRestReads(t *testing.T) {
	bare := func(e Elem) Elem { return e.WithBare() }
	char := func(e Elem) Elem { return e.WithChar(true) }
	plain := func(e Elem) Elem { return e }
	collected := func(e Elem) Elem { return e.WithWhole() }
	marks := []struct {
		name string
		make func(Elem) Elem
	}{{"plain", plain}, {"bare", bare}, {"char", char}, {"collected", collected}}
	longs := []struct {
		name  string
		short string
		long  Elem
		// the marks of a whole or a short part that reads it
		readBy []string
	}{
		{"bare below a named step", "/L", bare(ParamElem(0, "/L/#value")), []string{"plain", "char", "collected"}},
		{"bare below elements", "/L", bare(ParamElem(0, "/L/[]")), []string{"plain", "bare", "char", "collected"}},
		{"plain below elements", "/L", ParamElem(0, "/L/[]"), []string{"plain", "char", "collected"}},
		{"character", "/L", char(ParamElem(0, "/L/L")), []string{"char"}},
		{"collected", "/L", collected(ParamElem(0, "/L/L")), []string{"collected"}},
		{"bare through pointers, below the short part", "/*/L", bare(ParamElem(0, "/*/L/*/[]")), []string{"plain", "bare", "char", "collected"}},
		// the short part says that L repeats, and reads none of the cells of the long one: only the whole can take it
		{"bare, the short part through another pointer", "/*/L", bare(ParamElem(0, "/L/*/[]")), []string{"plain", "bare", "char", "collected"}},
		{"bare named step, the short part through another pointer", "/*/L", bare(ParamElem(0, "/L/#value")), []string{"plain", "char", "collected"}},
	}
	keep := func(e Elem) OutElem { return OutElem{E: e, KeepShape: true} }
	for _, w := range marks {
		for _, s := range marks {
			for _, l := range longs {
				name := fmt.Sprintf("%s whole, %s short, %s long", w.name, s.name, l.name)
				list := []OutElem{keep(w.make(ParamElem(0, ""))), keep(s.make(ParamElem(0, l.short))), keep(l.long)}
				list[2].CutNames = []string{"x"}
				shortReads := pathHasPrefix(l.long.Path(), l.short) && slices.Contains(l.readBy, s.name)
				want := slices.Contains(l.readBy, w.name) || shortReads
				for _, order := range []string{"whole first", "long first"} {
					got := dropRepeatedParts(list)
					if dropped := len(got) == 2; dropped != want {
						t.Errorf("%s (%s): dropped = %v, want %v", name, order, dropped, want)
					}
					// what the part's cut dropped goes to the whole, and to the short part when only that reads the part
					for _, oe := range got {
						var cut []string
						if want && (oe.E.Path() == "" || !slices.Contains(l.readBy, w.name) && len(fieldSteps(oe.E.Path())) == 1) {
							cut = []string{"x"}
						}
						if want && !slices.Equal(oe.CutNames, cut) {
							t.Errorf("%s (%s): cut names of %s = %q, want %q", name, order, oe.E, oe.CutNames, cut)
						}
					}
					slices.Reverse(list)
				}
			}
		}
	}
}

// Every element of a place is looked at, whichever comes last, and one under a condition reads a part only under the same.
func TestDropRepeatedPartsWithSeveralReaders(t *testing.T) {
	guard := []Guard{{Cond: "c"}}
	keep := func(e Elem, guards []Guard) OutElem { return OutElem{E: e, KeepShape: true, Guards: guards} }
	whole, short := ParamElem(0, ""), ParamElem(0, "/L")
	long := ParamElem(0, "/L/L")
	cases := []struct {
		name    string
		list    []OutElem
		dropped bool
	}{
		{"one of two wholes reads it", []OutElem{keep(whole, nil), keep(whole.WithBare(), nil), keep(short.WithBare(), nil), keep(long, nil)}, true},
		{"one of two short parts reads it", []OutElem{keep(whole.WithBare(), nil), keep(short, nil), keep(short.WithBare(), nil), keep(long, nil)}, true},
		{"the short part that reads it is under a condition", []OutElem{keep(whole.WithBare(), nil), keep(short, guard), keep(long, nil)}, false},
		{"under the same condition", []OutElem{keep(whole.WithBare(), nil), keep(short, guard), keep(long, guard)}, true},
		{"the whole is under a condition", []OutElem{keep(whole, guard), keep(short, nil), keep(long, nil)}, false},
		{"a longer part goes by the short one when the part between them went", []OutElem{keep(whole.WithBare(), nil), keep(short, nil), keep(long, nil), keep(ParamElem(0, "/L/L/L"), nil)}, true},
	}
	for _, c := range cases {
		for _, order := range []string{"as written", "reversed"} {
			got := dropRepeatedParts(c.list)
			hasLong := slices.ContainsFunc(got, func(oe OutElem) bool { return len(fieldSteps(oe.E.Path())) > 1 })
			if hasLong == c.dropped {
				t.Errorf("%s (%s): got %v, want dropped = %v", c.name, order, elemsOf(got), c.dropped)
			}
			slices.Reverse(c.list)
		}
	}
}

// The parts that stay may pass maxOutElems in a recursion with several children: widen then merges them into a whole that
// reads what they read, without the shape.
func TestWidenMergesThePartsThatStay(t *testing.T) {
	keep := func(e Elem) OutElem { return OutElem{E: e, KeepShape: true} }
	list := []OutElem{keep(ParamElem(0, "").WithBare())}
	children := []string{"/A", "/B", "/C"}
	for _, a := range children {
		list = append(list, keep(ParamElem(0, a).WithBare()))
		for _, b := range children {
			list = append(list, keep(ParamElem(0, a+b+"/#value").WithBare()))
			for _, c := range children {
				list = append(list, keep(ParamElem(0, a+b+c+"/#value").WithBare()))
			}
		}
	}
	got, merged, trimmed := widen(list, true, true, 0)
	if !merged || trimmed || len(got) != 1 || got[0].E != ParamElem(0, "") || got[0].KeepShape {
		t.Errorf("got %v, merged %v, trimmed %v, want one flat plain whole", elemsOf(got), merged, trimmed)
	}
}

// In a summary (testdata/go/cases/trimreads), the value of a named part stays beside a bare whole and a bare part.
func TestSummaryKeepsThePartThatTheRestDoNotRead(t *testing.T) {
	rules := testutil.Rules(t)
	l := loadIR(t, testutil.Testdata(), "./cases/trimreads/...")
	e := l.engine(l.sites(rules), rules, DefaultOptions())
	e.Run()
	found := false
	for fn, sum := range e.summaries {
		if sum == nil || e.funcID(fn) != "example.com/cases/cases/trimreads.rec" {
			continue
		}
		found = true
		got := map[string]bool{}
		for _, o := range sum.Outputs {
			if o.Kind != OutResult {
				continue
			}
			for _, oe := range o.Elems {
				if oe.E.Kind == Param && oe.KeepShape {
					got[fmt.Sprintf("%s bare=%v", oe.E.Path(), oe.E.bare)] = true
				}
			}
		}
		for _, want := range []string{" bare=true", "/[0] bare=true", "/[0]/#value bare=false"} {
			if !got[want] {
				t.Errorf("the result of rec has no %q: %v", want, got)
			}
		}
	}
	if !found {
		t.Fatal("no summary of rec")
	}
}
