package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Where one element of a summary stands for others, its mark is what they have in common.
func TestFlowMarksOfMergedElements(t *testing.T) {
	const w, g, d = markWidened, markGuessed, markWidenedThenGuessed
	elem := func(path string, m flowMark) OutElem { return OutElem{E: ParamElem(0, path), mark: m} }
	only := func(t *testing.T, list []OutElem, path string, want flowMark) {
		t.Helper()
		for _, oe := range list {
			if oe.E.Path() == path {
				if oe.mark != want {
					t.Errorf("the element at %q: mark %q, want %q", path, oe.mark, want)
				}
				return
			}
		}
		t.Errorf("no element at %q in %v", path, list)
	}
	parts := func(m flowMark, whole ...OutElem) []OutElem {
		list := whole
		for i := range maxOutElems + 1 {
			list = append(list, elem("/f"+itoa(i), m))
		}
		return list
	}

	t.Run("widen marks the parts it merges", func(t *testing.T) {
		out, _, _ := widen(parts(0), false, false, w)
		only(t, out, "", w)
		out, _, _ = widen(parts(g), false, false, w)
		only(t, out, "", g|w)
		out, _, _ = widen(parts(0), false, false, 0) // a run without marks
		only(t, out, "", 0)
	})
	t.Run("an element that was at the whole already is not widened", func(t *testing.T) {
		out, _, _ := widen(parts(d, elem("", 0)), false, false, w)
		only(t, out, "", 0)
		out, _, _ = widen(parts(0, elem("", d)), false, false, w)
		only(t, out, "", w)
	})
	t.Run("a whole that takes a part", func(t *testing.T) {
		only(t, absorbWhole([]OutElem{elem("", d), elem("/a", 0)}), "", 0)
		only(t, absorbWhole([]OutElem{elem("", d), elem("/a", d)}), "", d)
		only(t, absorbWhole([]OutElem{elem("", 0), elem("/a", d)}), "", 0)
	})
	t.Run("a part that takes a repeated one", func(t *testing.T) {
		keep := func(path string, m flowMark) OutElem {
			oe := elem(path, m)
			oe.KeepShape = true
			return oe
		}
		out := dropRepeatedParts([]OutElem{keep("", d), keep("/L", d), keep("/L/L", 0)})
		if len(out) != 2 {
			t.Fatalf("the repeated part was not dropped: %v", out)
		}
		only(t, out, "", 0)
		only(t, out, "/L", d) // the whole reads what was dropped: it is what took the flow
	})
	t.Run("a join of two summaries", func(t *testing.T) {
		sum := func(m flowMark) *Summary {
			return &Summary{Func: "f", mergeMark: w,
				Outputs: []Output{{Kind: OutResult, Elems: []OutElem{elem("", m)}}},
				Sinks:   []*SinkReach{{Elem: ParamElem(0, ""), Site: "s", mark: m}}}
		}
		for _, c := range []struct{ old, cur, want flowMark }{{d, 0, 0}, {0, d, 0}, {d, d, d}, {w | g, g, g}, {d, g, g}} {
			j := joinSummaries(sum(c.old), sum(c.cur))
			only(t, j.Outputs[0].Elems, "", c.want)
			if got := j.Sinks[0].mark; got != c.want {
				t.Errorf("sink of %q and %q: %q, want %q", c.old, c.cur, got, c.want)
			}
		}
		for name, part := range map[string]func(*Summary){
			"an output": func(s *Summary) { s.Sinks = nil },
			"a sink":    func(s *Summary) { s.Outputs = nil },
		} {
			marked, plain := sum(d), sum(0)
			part(marked)
			part(plain)
			if marked.signature() == plain.signature() {
				t.Errorf("a lower mark of %s does not change the signature: a caller is not told", name)
			}
		}
	})
}

// One element that is found in several cells, and the copies of one that is applied once, have what their marks have in
// common.
func TestFlowMarksOfExpandedElements(t *testing.T) {
	const d = markWidenedThenGuessed
	real := RealElem("user_input", "site-1")
	got := dropRepeated([]expanded{{E: real, mark: d}, {E: real, mark: 0}})
	if len(got) != 1 || got[0].mark != 0 {
		t.Errorf("a copy without a mark: %+v, want one entry without a mark", got)
	}

	for name, e := range map[string]Elem{"a label": real, "a parameter": ParamElem(1, "")} {
		v := &sg.Value{Kind: sg.KParam, Class: ir.ClassOther}
		s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
		s.add(Loc{own(v), "/a"}, e, &why{mark: d})
		s.add(Loc{own(v), "/b"}, e, &why{})
		out := s.expandParam(ParamElem(0, ""), []*sg.Value{v}, false)
		if len(out) != 1 || out[0].mark != 0 {
			t.Errorf("%s of the caller in two cells: %+v, want one entry without a mark", name, out)
		}
	}

	s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, panicBind: panicFrame}
	whole, inner := Loc{excRoot(), ""}, Loc{excRoot(), "/*"}
	s.add(whole, real, &why{mark: d})
	s.add(inner, real, &why{})
	out := s.expandPanic(ParamElem(panicParam, ""))
	if len(out) != 1 || out[0].mark != 0 {
		t.Errorf("a thrown value in two cells: %+v, want one entry without a mark", out)
	}
}

// A cell keeps one entry for an element, and a way with fewer marks takes marks away from it: by add, by the shortcuts
// that skip add, and by an element that the whole one in the cell stands for. That is a change of the function.
func TestFlowMarkOfACellIsLowered(t *testing.T) {
	const w, d = markWidened, markWidenedThenGuessed
	e := ParamElem(0, "/a")
	for name, again := range map[string]func(s *state, l Loc){
		"add": func(s *state, l Loc) { s.add(l, e, &why{fn: s.fn}) },
		"plainExists": func(s *state, l Loc) {
			if !s.plainExists(l, e, ref{}, false, 0) {
				t.Error("plainExists: the element is not there")
			}
		},
		"addsNothing": func(s *state, l Loc) {
			if !s.addsNothing(s.placeAll([]Loc{l}), e, ref{}, false, true, 0) {
				t.Error("addsNothing: the element is not there")
			}
		},
		"a part of the whole": func(s *state, l Loc) { s.add(l, ParamElem(0, "/b"), &why{fn: s.fn}) },
	} {
		first := e
		if name == "a part of the whole" {
			first = ParamElem(0, "/b").WithWhole()
		}
		l := Loc{Root{&sg.Value{Class: ir.ClassString}, -1}, "/x"}
		s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
		s.add(l, first, &why{fn: s.fn, mark: d})
		entry := ref{l, first}
		if s.marks.get(entry) != d {
			t.Fatalf("%s: mark %q after the first way, want %q", name, s.marks.get(entry), d)
		}
		s.lowered = false
		again(s, l)
		if s.marks.get(entry) != 0 || !s.lowered {
			t.Errorf("%s: mark %q, lowered %t, want no mark, lowered", name, s.marks.get(entry), s.lowered)
		}
		// and a way with more marks does not give them back
		s.lowered, s.changed = false, false
		s.add(l, first, &why{fn: s.fn, mark: w})
		if s.marks.get(entry) != 0 || s.lowered || s.changed {
			t.Errorf("%s: mark %q, lowered %t, changed %t after a marked way, want none", name, s.marks.get(entry), s.lowered, s.changed)
		}
	}
}
