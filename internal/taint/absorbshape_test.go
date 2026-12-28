package taint

import (
	"fmt"
	"slices"
	"testing"
)

// The table of which whole takes which part: a whole takes a part only when it reads all that the part reads.
func TestAbsorbWholeByWhatItReads(t *testing.T) {
	bare := func(e Elem) Elem { return e.WithBare() }
	char := func(e Elem) Elem { return e.WithChar(true) }
	plain := func(e Elem) Elem { return e }
	collected := func(e Elem) Elem { return e.WithWhole() }
	wholes := []struct {
		name string
		make func(Elem) Elem
	}{{"plain", plain}, {"bare", bare}, {"char", char}, {"bare char", func(e Elem) Elem { return char(bare(e)) }},
		{"collected", collected}}
	parts := []struct {
		name string
		e    Elem
		// by the name of the whole
		taken map[string]bool
	}{
		{"field", ParamElem(0, "/a"), map[string]bool{"plain": true, "collected": true, "char": true}},
		{"named step", ParamElem(0, "/#value"), map[string]bool{"plain": true, "collected": true, "char": true}},
		{"elements", ParamElem(0, "/[]"), map[string]bool{"plain": true, "collected": true, "char": true}},
		{"named below elements", ParamElem(0, "/[]/#value"), map[string]bool{"plain": true, "collected": true, "char": true}},
		{"bare field", bare(ParamElem(0, "/a")), map[string]bool{"plain": true, "collected": true, "bare": true, "char": true, "bare char": true}},
		{"bare elements", bare(ParamElem(0, "/[]")), map[string]bool{"plain": true, "collected": true, "bare": true, "char": true, "bare char": true}},
		{"bare named step", bare(ParamElem(0, "/#value")), map[string]bool{"plain": true, "collected": true, "char": true}},
		{"collected field", collected(ParamElem(0, "/a")), map[string]bool{"collected": true}},
		{"character", char(ParamElem(0, "/a")), map[string]bool{"char": true}},
		{"character elements", char(ParamElem(0, "/[]")), map[string]bool{"char": true}},
		{"bare character", char(bare(ParamElem(0, "/a"))), map[string]bool{"char": true, "bare char": true}},
	}
	for _, w := range wholes {
		for _, p := range parts {
			got := absorbWhole([]OutElem{{E: w.make(ParamElem(0, ""))}, {E: p.e, CutNames: []string{"x"}}})
			taken := len(got) == 1
			if taken != p.taken[w.name] {
				t.Errorf("%s whole, %s part: taken = %v, want %v", w.name, p.name, taken, p.taken[w.name])
			}
			if taken && !slices.Equal(got[0].CutNames, []string{"x"}) {
				t.Errorf("%s whole, %s part: the whole lost what the part's cut dropped: %q", w.name, p.name, got[0].CutNames)
			}
		}
	}
}

// Wholes that differ in their marks or operations each keep their own cut names, and take those of their parts only,
// in whatever order they are.
func TestAbsorbWholeKeepsCutNamesApart(t *testing.T) {
	mods := newCheck([]mark{{from: "x"}}, nil)
	list := []OutElem{
		{E: ParamElem(0, ""), CutNames: []string{"plain"}},
		{E: ParamElem(0, "").WithBare(), CutNames: []string{"bare"}},
		{E: ParamElem(0, "").withChecks(mods), CutNames: []string{"mods"}},
		{E: ParamElem(0, "/a"), CutNames: []string{"part"}},
		{E: ParamElem(0, "/b").withChecks(mods), CutNames: []string{"modspart"}},
	}
	want := map[Elem][]string{
		list[0].E: {"part", "plain"},
		list[1].E: {"bare"},
		list[2].E: {"mods", "modspart"},
	}
	for range 2 {
		got := absorbWhole(list)
		if len(got) != len(want) {
			t.Fatalf("got %d elements, want the %d wholes", len(got), len(want))
		}
		for _, oe := range got {
			names := slices.Sorted(slices.Values(oe.CutNames))
			if !slices.Equal(names, want[oe.E]) {
				t.Errorf("%s: cut names %q, want %q", oe.E, names, want[oe.E])
			}
		}
		slices.Reverse(list)
	}
}

// What widen makes of parts reads all that any of them reads, whichever comes first.
func TestWidenReadsWhatItsPartsRead(t *testing.T) {
	cases := []struct {
		name string
		odd  Elem // one element beside many bare parts
		want Elem
	}{
		{"all bare", ParamElem(0, "/z").WithBare(), ParamElem(0, "").WithBare()},
		{"one reads named parts", ParamElem(0, "/z"), ParamElem(0, "")},
		{"one is below a named step", ParamElem(0, "/#value").WithBare(), ParamElem(0, "")},
		{"one is collected", ParamElem(0, "/z").WithBare().WithWhole(), ParamElem(0, "").WithBare().WithWhole()},
		{"one is a character", ParamElem(0, "/z").WithBare().WithChar(true), ParamElem(0, "").WithBare().WithChar(true)},
	}
	for _, c := range cases {
		var list []OutElem
		for i := range maxOutElems + 1 {
			list = append(list, OutElem{E: ParamElem(0, fmt.Sprintf("/f%d", i)).WithBare()})
		}
		list = append(list, OutElem{E: c.odd})
		for _, order := range []string{"last", "first"} {
			got, merged, _ := widen(list, false, false, 0)
			if !merged || len(got) != 1 || got[0].E != c.want {
				t.Errorf("%s (%s): got %v, merged %v, want %s", c.name, order, elemsOf(got), merged, c.want)
			}
			slices.Reverse(list)
		}
	}
}

func elemsOf(list []OutElem) []string {
	var out []string
	for _, oe := range list {
		out = append(out, oe.E.String())
	}
	return out
}

// A whole takes a part exactly when reading the value at the whole reads the part: not when a captured value's step is
// between them.
func TestAbsorbWholeByCapturedSteps(t *testing.T) {
	const x, y = "/cap:X:0", "/cap:Y:0"
	cases := []struct {
		whole, part string
		taken       bool
	}{
		{"", "/a", true},
		{"", x + "/a", false},
		{"", x + y, false},
		{"", x + y + "/a", false},
		{"", x + "/a" + y, false},
		{x, "/a", false},
		{x, x + "/a", true},
		{x, x + y, false},
		{x, x + y + "/a", false},
		{x, x + "/a" + y, false},
		{x + y, "/a", false},
		{x + y, x + "/a", false},
		{x + y, x + y + "/a", true},
		{x + y, x + "/a" + y, false},
	}
	for _, c := range cases {
		list := []OutElem{{E: ParamElem(0, c.whole)}, {E: ParamElem(0, c.part)}}
		for range 2 {
			if got := absorbWhole(list); (len(got) == 1) != c.taken {
				t.Errorf("whole %q, part %q (first %q): got %v, want taken = %v", c.whole, c.part, list[0].E.Path(), elemsOf(got), c.taken)
			}
			slices.Reverse(list)
		}
	}
}
