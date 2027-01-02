package taint

import (
	"strings"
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
	s.uncutKeys = map[Loc]*uncutElems{l: {few: []Elem{e}}}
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
			eng:      &Engine{prog: &sg.Program{}},
			cells:    map[Root]map[string]Set{holder: {"": {fn: nil}}},
			capAlias: map[string]map[Loc]struct{}{capBase("package:p/f.dart#f") + ":0": {Loc{Root: roots[0]}: {}}},
			capMade:  map[string]map[Loc]struct{}{capBase("package:p/f.dart#f") + ":0": {Loc{Root: roots[0]}: {}}},
			ptrAlias: map[Loc]map[Loc]struct{}{},
		}
		s.traits = s.eng.aliasTraitsOf(s.fn)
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

func TestCutNameIsTiedToTheClosureThatWasCrossed(t *testing.T) {
	for _, tc := range []struct{ full, kept, want string }{
		{"/t/*/[]/h/cap:abc:0/tag/*/name", "/t/*/[]", "cap:abc"},             // the dropped part crosses one closure
		{"/t/*/[]/h/cap:abc:0/tag/*/name", "/t/*/[]/h/cap:abc:0", "cap:abc"}, // the cut fell below the step of the closure
		{"/t/*/[]/h/cap:abc:0/next/cap:def:1/st/*/last", "/t/*/[]", ""},      // a closure in a closure: not told
		{"/t/*/[]/st/*/last", "/t/*/[]", ""},                                 // no closure
		{"/t/*/[]", "/t/*/[]", ""},
	} {
		if got := closureOfCut(tc.full, tc.kept); got != tc.want {
			t.Errorf("closureOfCut(%q, %q) = %q; want %q", tc.full, tc.kept, got, tc.want)
		}
	}
}

func TestNamesOfClosureKeepsTheNamesOfThatClosureAndOfNone(t *testing.T) {
	names := []string{qualifyName("last", "cap:a"), qualifyName("name", "cap:b"), "st"}
	if f, ok := namesOfClosure(names, "cap:a"); !ok || len(f) != 2 || f[0] != "last" || f[1] != "st" {
		t.Errorf("cap:a: %q %v", f, ok)
	}
	if f, ok := namesOfClosure(names, "cap:c"); !ok || len(f) != 1 || f[0] != "st" {
		t.Errorf("cap:c: %q %v", f, ok)
	}
	only := []string{qualifyName("name", "cap:b")}
	if _, ok := namesOfClosure(only, "cap:a"); ok {
		t.Error("a write that went only through another closure says nothing of this one's objects")
	}
	if _, ok := namesOfClosure(nil, "cap:a"); !ok {
		t.Error("a write that was not cut is for every closure")
	}
}

// A cut of an element that a callee had cut already keeps the names of that cut, whatever the second cut drops (`*`, `[]` or a
// field); with no name before it, the cut is named by what it drops itself (a field of its own, or "" for `*` or `[]` alone).
// The names are recorded only for Dart functions (the cut is of the Dart extractor's closures), so this is checked on that.
func TestNoteCutKeepsTheNamesOfTheCalleesCut(t *testing.T) {
	root := Root{V: &sg.Value{}}
	var e Elem
	for _, tc := range []struct {
		name       string
		in         []string
		full, kept string
		want       []string
	}{
		{"own field", nil, "/a/b/last", "/a/b", []string{"last"}},
		{"drops only an element", []string{"last"}, "/a/b/*", "/a/b", []string{"last"}},
		{"drops only a list element", []string{"last"}, "/a/b/[]", "/a/b", []string{"last"}},
		{"drops a field after a callee's cut", []string{"last"}, "/a/b/st/*", "/a/b", []string{"last"}},
		{"drops only an element, no name before", nil, "/a/b/*", "/a/b", []string{""}},
	} {
		s := &state{fn: &sg.Func{ID: "package:p/g.dart#g"}, inCutNames: tc.in}
		s.noteCut(tc.full, tc.kept, root, e)
		got := s.cutNamesOf(Loc{root, tc.kept}, e)
		if len(got) != len(tc.want) || (len(got) > 0 && got[0] != tc.want[0]) {
			t.Errorf("%s: names = %q; want %q", tc.name, got, tc.want)
		}
	}
	// not Dart: nothing is recorded
	s := &state{fn: &sg.Func{ID: "pkg.G"}, inCutNames: []string{"last"}}
	s.noteCut("/a/b/*", "/a/b", root, e)
	if s.cutNames != nil {
		t.Error("a function that is not Dart records no cut names")
	}
}

// A cell keeps its whole writes in a slice and, past uncutFew of them, in a set: an element written before the change is still
// known to be written whole after it, so the names of its cut writes stay widened to "".
func TestCutNamesOfKeepsWholeWritesWhenACellHoldsMany(t *testing.T) {
	s := &state{fn: &sg.Func{ID: "package:p/g.dart#g"}, eng: &Engine{opts: DefaultOptions()}}
	l := Loc{Root{V: &sg.Value{}}, strings.Repeat("/f", DefaultOptions().K)}
	elems := make([]Elem, uncutFew+3)
	s.cutNames = map[cutKey]map[string]bool{}
	s.cutCells = map[Loc]bool{l: true}
	for i := range elems {
		elems[i] = ParamElem(i, "")
		s.cutNames[cutKey{l, elems[i]}] = map[string]bool{"last": true}
	}
	for n := range elems {
		s.noteUncut(l, elems[n])
		for i, e := range elems {
			want := "last"
			if i <= n {
				want = ""
			}
			if got := s.cutNamesOf(l, e); len(got) != 1 || got[0] != want {
				t.Fatalf("after %d whole writes, element %d: names = %q; want %q", n+1, i, got, want)
			}
		}
	}
}
