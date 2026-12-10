package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

func TestCutNameIsTheLastFieldThatTheCutDropped(t *testing.T) {
	for _, tc := range []struct{ full, kept, want string }{
		{"/a/b/c/last", "/a/b/c", "last"},
		{"/a/b/c/st/*/last", "/a/b/c", "last"},
		{"/a/b/c/st/*", "/a/b/c", "st"},
		{"/a/b/c/[]", "/a/b/c", ""},
		{"/a/b/c/cap:x:0/*", "/a/b/c", ""},
		{"/a/b/c", "/a/b/c", ""},
	} {
		if got := cutName(tc.full, tc.kept); got != tc.want {
			t.Errorf("cutName(%q, %q) = %q; want %q", tc.full, tc.kept, got, tc.want)
		}
	}
}

func TestUnionNamesIsSortedAndKeepsBoth(t *testing.T) {
	got := unionNames([]string{"b", "d"}, []string{"a", "d"})
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "d" {
		t.Errorf("unionNames = %q", got)
	}
	if unionNames(nil, nil) != nil {
		t.Error("the union of nothing is nothing")
	}
}

func TestCutNamesOfKeepsAWholeWriteOfTheSameElement(t *testing.T) {
	s := &state{}
	l := Loc{Path: "/a/b"}
	var e Elem
	s.cutNames = map[cutKey]map[string]bool{{l, e}: {"last": true}}
	s.cutCells = map[Loc]bool{l: true}
	if got := s.cutNamesOf(l, e); len(got) != 1 || got[0] != "last" {
		t.Fatalf("cut only: %q", got)
	}
	s.uncutKeys = map[cutKey]bool{{l, e}: true}
	if got := s.cutNamesOf(l, e); len(got) != 1 || got[0] != "" {
		t.Errorf("a whole write of the same element must widen the names to \"\": %q", got)
	}
}

// The expansion of capCutMirror along ptrAlias stops at 64 cells. An object beyond it may have the field, so a write that was cut
// to a name is then written to every object that was reached, not only the ones that have the field.
func TestCapCutMirrorDoesNotNarrowByNameWhenTheExpansionIsCutShort(t *testing.T) {
	const ty = "T"
	run := func(chain int) int {
		fn := RealElem(funcLabel, funcOrigin+"package:p/f.dart#f")
		holder := Root{V: &sg.Value{Type: ty}}
		roots := make([]Root, chain)
		for i := range roots {
			roots[i] = Root{V: &sg.Value{Type: ty}}
		}
		s := &state{
			fn:       &sg.Func{ID: "package:p/g.dart#g"},
			eng:      &Engine{},
			cells:    map[Root]map[string]Set{holder: {"": {fn: nil}}},
			capAlias: map[string]map[Loc]struct{}{capBase("package:p/f.dart#f") + ":0": {Loc{Root: roots[0]}: {}}},
			ptrAlias: map[Loc]map[Loc]struct{}{},
		}
		for i := 0; i+1 < chain; i++ {
			s.ptrAlias[Loc{Root: roots[i], Path: "/next"}] = map[Loc]struct{}{{Root: roots[i+1]}: {}}
		}
		// the only type of the program that has a field is T, and it has "x": a write cut at "y" is not to a T
		s.eng.fields.once.Do(func() {})
		s.eng.fields.byType = map[ir.TypeID]map[string]bool{ty: {"x": true}}
		n := 0
		s.capCutMirror(Loc{Root: holder}, []string{"y"}, func(Loc) { n++ })
		return n
	}
	if n := run(10); n != 0 {
		t.Errorf("a chain that is expanded whole: %d cells written to, want none (no object has the field)", n)
	}
	if n := run(70); n < 64 {
		t.Errorf("a chain cut short at 64: %d cells written to, want all that were reached (an object beyond may have the field)", n)
	}
}
