package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// typedStates are the states of the functions of typedPathModule, by name.
func typedStates(t *testing.T) map[string]*state {
	t.Helper()
	l := loadModule(t, typedPathModule)
	e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
	states := map[string]*state{}
	for _, fn := range e.prog.Funcs {
		states[fn.ID] = e.newState(fn)
	}
	return states
}

// putAt puts an element of its own at the path below the root, and gives its origin.
func putAt(s *state, root Root, path string) string {
	el := RealElem("l", "at "+path)
	s.put(Loc{root, path}, []found{{E: el, Orig: el}}, func(found) *why { return &why{fn: s.fn} })
	return el.Origin()
}

// readsAt is whether a read of the path below the root finds the element of the origin.
func readsAt(s *state, root Root, path, origin string) bool {
	for _, f := range s.collect(Loc{root, path}) {
		if f.E.Origin() == origin {
			return true
		}
	}
	return false
}

// What is put at a part that the declared type does not have is found by the reads that found it when each such path was
// a place of its own (the same path, the value above it, the whole), and by no read of a part that the type has; what is put
// at a part that the type has is not found at one that it lacks.
func TestAPartTheTypesLackIsReadAsBefore(t *testing.T) {
	for _, c := range []struct {
		fn       string
		param    int
		lacked   string   // the path that is written
		sees     []string // reads that find it
		sees2    string   // another part that the value lacks: it is the same place
		seesNot  []string // reads of the parts that the type has, and of other values
		typedSib string   // a part that the type has: what is put there is not read at lacked
	}{
		{"zz.F", 0, "/Next/*/Nope/*", []string{"/Next/*/Nope/*", "/Next/*", "/Next", ""}, "/Next/*/[]/A",
			[]string{"/Next/*/A", "/Next/*/Next/*/A", "/Kids", "/A", "/Nope"}, "/Next/*/A"},
		{"zz.F", 0, "/Next/*/[]/A", []string{"/Next/*/[]/A", "/Next/*", ""}, "/Next/*/*",
			[]string{"/Next/*/A", "/Next/*/Kids/*/[]", "/Kids/*/[]"}, "/Next/*/Kids/*/[]"},
		{"zz.F", 0, "/Kids/*/A", []string{"/Kids/*/A", "/Kids/*", "/Kids", ""}, "/Kids/*/Nope",
			[]string{"/Kids/*/[]/*/A", "/A", "/Next"}, "/Kids/*/[]/*/A"},
		{"zz.F", 0, "/Next/*/[k]", []string{"/Next/*/[k]", "/Next/*", ""}, "/Next/*/Nope",
			[]string{"/Next/*/M/*/[k]", "/Next/*/A"}, "/Next/*/M/*/[k]"},
		{"zz.H", 0, "/NP/A", []string{"/NP/A", "/NP", ""}, "/NP/Nope", []string{"/NP/*/A", "/MS", "/Num"}, "/NP/*/A"},
		{"zz.F", 2, "/A", []string{"/A", ""}, "/Nope/*", []string{"/[]/*/A", "/[]"}, "/[]/*/A"},
		// below a basic value: the part is one place below it too
		{"zz.H", 0, "/Num/Nope", []string{"/Num/Nope", "/Num", ""}, "/Num/*", []string{"/Str", "/S", "/B/[]"}, "/Str"},
		{"zz.H", 0, "/Str/[]/Nope", []string{"/Str/[]/Nope", "/Str/[]", "/Str", ""}, "/Str/[]/*", []string{"/Num", "/B/[]"}, "/B/[]"},
	} {
		s := typedStates(t)[c.fn]
		root := own(s.fn.Params[c.param])
		// a read before the write, whose kept answer the write makes stale
		if fs := s.collect(Loc{root, c.sees2}); len(fs) != 0 {
			t.Fatalf("%s, parameter %d: %s holds %d elements before a write", c.fn, c.param, c.sees2, len(fs))
		}
		o := putAt(s, root, c.lacked)
		for _, p := range append(c.sees, c.sees2) {
			if !readsAt(s, root, p, o) {
				t.Errorf("%s, parameter %d: what is put at %s is not read at %q", c.fn, c.param, c.lacked, p)
			}
		}
		for _, p := range c.seesNot {
			if readsAt(s, root, p, o) {
				t.Errorf("%s, parameter %d: what is put at %s is read at %s", c.fn, c.param, c.lacked, p)
			}
		}
		if o := putAt(s, root, c.typedSib); readsAt(s, root, c.lacked, o) {
			t.Errorf("%s, parameter %d: what is put at %s is read at %s", c.fn, c.param, c.typedSib, c.lacked)
		}
	}
}

// The place of a path depends on the type of its root: the same path below roots of other types is other places, in
// whichever order they are asked.
func TestThePlaceOfAPathIsByTheTypeOfItsRoot(t *testing.T) {
	// *N and N: below the string A there is nothing to tell apart; []*N has no A; G[int] is not told of
	want := map[int]string{0: "/A/?", 1: "/A/?", 2: "/?", 3: "/A/Nope"}
	for _, order := range [][]int{{0, 1, 2, 3}, {3, 2, 1, 0}} {
		s := typedStates(t)["zz.F"]
		for range 2 {
			for _, i := range order {
				pl := s.placeOf(Loc{own(s.fn.Params[i]), "/A/Nope"})
				// only the part that a value with parts lacks is a cut
				if pl.loc.Path != want[i] || pl.trunc != (want[i] == "/?") {
					t.Errorf("parameter %d: the place of /A/Nope is %q (cut: %v), want %q", i, pl.loc.Path, pl.trunc, want[i])
				}
			}
		}
	}
}

// The part that the types lack does not count in the depth and has nothing below it: at a value as deep as the limit it is
// still a place apart from the value. Where the depth cuts a path above that value, the cut stands as it is.
func TestThePartTheTypesLackAndTheDepth(t *testing.T) {
	s := typedStates(t)["zz.F"]
	root := own(s.fn.Params[0])
	// the deepest path of the chain that the depth keeps
	deepest := ""
	for {
		if _, cut := s.trunc(root, deepest+"/Next/*", s.k()); cut {
			break
		}
		deepest += "/Next/*"
	}
	if deepest == "" {
		t.Fatal("the depth keeps no step")
	}
	if p, cut := s.trunc(root, deepest+"/?", s.k()); p != deepest+"/?" || cut {
		t.Errorf("trunc of the part that the deepest value lacks is %q (cut: %v), want it as it is", p, cut)
	}
	if p, _ := s.trunc(root, deepest+"/Nope", s.k()); p != deepest {
		t.Fatalf("trunc of a field of the deepest value is %q, want the value", p)
	}
	// the depth cuts a part that the deepest value lacks at the value, as it cuts a field that it has
	if pl := s.placeOf(Loc{root, deepest + "/Nope/*"}); pl.loc.Path != deepest || !pl.trunc {
		t.Errorf("the place of a part that the deepest value lacks is %q (cut: %v), want the value", pl.loc.Path, pl.trunc)
	}
	less := strings.TrimSuffix(deepest, "/Next/*")
	if pl := s.placeOf(Loc{root, less + "/Nope/Nope/Nope"}); pl.loc.Path != less+"/?" || !pl.trunc {
		t.Errorf("the place of a part that a value above the limit lacks is %q (cut: %v), want %q", pl.loc.Path, pl.trunc, less+"/?")
	}
	above, _ := s.trunc(root, deepest+"/Next/*/Next/*/A", s.k())
	if pl := s.placeOf(Loc{root, deepest + "/Next/*/Next/*/Nope"}); pl.loc.Path != above || strings.Contains(pl.loc.Path, unknownPart) {
		t.Errorf("the place of a path that the depth cuts above the value is %q, want the cut of the depth %q", pl.loc.Path, above)
	}
	if p, cut := s.trunc(root, "/Next/*/?/x/y", s.k()); p != "/Next/*/?" || !cut {
		t.Errorf("trunc of a path below the part that the types lack is %q (cut: %v), want /Next/*/? cut", p, cut)
	}
	if pl := s.placeOf(Loc{root, "/Next/*/?"}); pl.loc.Path != "/Next/*/?" || pl.trunc {
		t.Errorf("the place of the part that the types lack is %q (cut: %v), want it as it is", pl.loc.Path, pl.trunc)
	}
	putAt(s, root, "/Next/*/Nope")
	if fs := s.collect(Loc{root, "/Next/*/?"}); len(fs) != 1 {
		t.Errorf("a read of the part that the types lack finds %d elements, want the one that was put there, once", len(fs))
	}
	if p, cut := s.trunc(root, "/Next/*/?", s.k()); p != "/Next/*/?" || cut {
		t.Errorf("trunc of the part that the types lack is %q (cut: %v), want it as it is", p, cut)
	}
}

// A value of a type parameter that is converted to the pointer type of its constraint has no elements: what the conversion
// carries is put at the part that the pointer lacks as it is, and no path is said to be cut.
func TestConversionToAPointerCutsNoPath(t *testing.T) {
	rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": aliasHeavyModel, "rules.yaml": outSinkRules})...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	res := runGo(t, `package zz

func src(id string) string { return "<" + id + ">" }

func sink(n int, s string) { println(n, s) }

type N struct{ v, w string }

func put[T interface{ *N }](t T, s string) { (*N)(t).v = s }

func main() {
	n := &N{}
	put(n, src("1"))
	sink(1, n.v)
}

func bytes() { sink(2, string([]byte(src("2"))[1:])) }
`, rules, nil, 1)
	if len(res.Findings) != 2 {
		t.Errorf("%d findings, want the one through the type parameter and the one through the bytes", len(res.Findings))
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit || u.Kind == KindAccessPathTruncated {
			t.Errorf("a path is said to be cut: %+v", u)
		}
	}
	for _, f := range res.Findings {
		for _, u := range f.Uncertainties {
			if u.Kind == KindAccessPathTruncated {
				t.Errorf("a path of the finding at line %d is said to be cut: %+v", f.Sink.Position.Line, u)
			}
		}
	}
}

// The cell of a constant key below a struct, which a model writes, is a place of its own: a read of the same key finds what
// was put there and a read of another key does not. What was put at the elements of the struct without a key is found by
// a read of either key, and a read of the elements finds what was put at a key.
func TestACellOfAKeyBelowAStructIsKept(t *testing.T) {
	s := typedStates(t)["zz.F"]
	root := own(s.fn.Params[0])
	keyed := putAt(s, root, "/Next/*/[=s:a]")
	for p, want := range map[string]bool{
		"/Next/*/[=s:a]": true, "/Next/*/[]": true, "/Next/*": true, "": true,
		"/Next/*/[=s:b]": false, "/Next/*/A": false, "/Next/*/Nope": false,
	} {
		if got := readsAt(s, root, p, keyed); got != want {
			t.Errorf("what is put at the key a is read at %q: %v, want %v", p, got, want)
		}
	}
	any := putAt(s, root, "/Next/*/[]")
	for p, want := range map[string]bool{"/Next/*/[=s:a]": true, "/Next/*/[=s:b]": true, "/Next/*/[]": true, "/Next/*/A": false} {
		if got := readsAt(s, root, p, any); got != want {
			t.Errorf("what is put at the elements is read at %q: %v, want %v", p, got, want)
		}
	}
}

// A read that met the other name of a part is not kept past a write of that name, and an element that the types tell of
// does not meet a part that they lack.
func TestAReadOfBothNamesSeesALaterWrite(t *testing.T) {
	for _, c := range []struct {
		name        string
		read, write string
	}{
		{"an element where the type is not told, and the part", "/v/[]", "/v/?"},
		{"a key where the type is not told, and the part", "/v/[=s:a]", "/v/?"},
		{"an index where the type is not told, and the part", "/v/[k]", "/v/?"},
		{"the part, and an element below it", "/v/?", "/v/[]"},
		{"the part, and a key below it", "/v/?", "/v/[=s:a]"},
	} {
		s := typedStates(t)["zz.F"]
		root := own(s.fn.Params[5]) // any: nothing below it is told
		if fs := s.collect(Loc{root, c.read}); len(fs) != 0 {
			t.Fatalf("%s: %s holds %d elements before a write", c.name, c.read, len(fs))
		}
		if o := putAt(s, root, c.write); !readsAt(s, root, c.read, o) {
			t.Errorf("%s: what is put at %s is not read at %s", c.name, c.write, c.read)
		}
		if o := putAt(s, root, "/v/Field"); readsAt(s, root, c.read, o) {
			t.Errorf("%s: what is put at a field is read at %s", c.name, c.read)
		}
	}
	s := typedStates(t)["zz.F"]
	root := own(s.fn.Params[0])
	o := putAt(s, root, "/Next/*/Kids/*/Nope")
	if p := "/Next/*/Kids/*/[]/*/Any/[]"; readsAt(s, root, p, o) {
		t.Errorf("a part that the slice lacks is read at %s", p)
	}
}

// A part that a slice lacks is none of its elements.
func TestAPartOfASliceIsNotAnElement(t *testing.T) {
	s := typedStates(t)["zz.F"]
	root := own(s.fn.Params[0])
	o := putAt(s, root, "/Next/*/Kids/*/[]")
	if p := "/Next/*/Kids/*/?"; readsAt(s, root, p, o) {
		t.Errorf("what is put at the elements of a slice is read at %s", p)
	}
}
