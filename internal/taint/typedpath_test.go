package taint

import (
	"testing"
)

// Flows that are found below a type that holds itself, and below a local type named as a type of the package
// (testdata/go/cases/typedpath).
func TestTypedPathKeepsFlows(t *testing.T) { checkCase(t, "typedpath") }

const typedPathModule = `package zz

import "unsafe"

type N struct {
	Next *N
	Kids []*N
	M    map[string]*N
	Arr  [2]*N
	A    string
	I    I
	Any  any
	L    L
	G    G[int]
}

type I interface{ M() }
type L []N
type G[T any] struct{ F T }
type Raw struct{ P *N }
type Read struct{ X int }

func F(n *N, v N, list []*N, g G[int], i I, a any, l L, r *Raw, s string) {}

func Casts(p *Read, n *N) *Raw { return (*Raw)(unsafe.Pointer(p)) }

func Reads(r *Read, n *N) {}
`

// typedPlace cuts a path before the first step that the declared types rule out, and leaves it where they do not tell.
func TestTypedPlace(t *testing.T) {
	l := loadModule(t, typedPathModule)
	e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
	states := map[string]*state{}
	for _, fn := range e.prog.Funcs {
		states[fn.ID] = e.newState(fn)
	}
	for _, c := range []struct {
		fn         string
		param      int
		path, want string
	}{
		// paths that the types have
		{"zz.F", 0, "/Next/*/Next/*/A", "/Next/*/Next/*/A"},
		{"zz.F", 0, "/Kids/*/[]/*/A", "/Kids/*/[]/*/A"},
		{"zz.F", 0, "/M/*/[k:k]/*/Arr/[0]/*/A", "/M/*/[k:k]/*/Arr/[0]/*/A"},
		{"zz.F", 1, "/Next/*/A", "/Next/*/A"},
		{"zz.F", 2, "/[]/*/A", "/[]/*/A"},
		// a field that the struct does not declare, a "*" or "[]" on a struct, a field read of a pointer or a container
		{"zz.F", 0, "/Next/*/Nope/*", "/Next/*"},
		{"zz.F", 0, "/Next/*/*/Next", "/Next/*"},
		{"zz.F", 0, "/Next/*/[]/A", "/Next/*"},
		{"zz.F", 0, "/Next/Next", "/Next"},
		{"zz.F", 0, "/Kids/*/A", "/Kids/*"},
		{"zz.F", 2, "/A", ""},
		// the types do not tell: an interface, any, a named container, a generic type, a captured value
		{"zz.F", 0, "/I/*/*/A", "/I/*/*/A"},
		{"zz.F", 0, "/Any/Nope/*/*", "/Any/Nope/*/*"},
		{"zz.F", 0, "/L/Nope", "/L/Nope"},
		{"zz.F", 0, "/G/Nope/*/*", "/G/Nope/*/*"},
		{"zz.F", 0, "/cap:x:0/*/*", "/cap:x:0/*/*"},
		{"zz.F", 3, "/Nope", "/Nope"},
		{"zz.F", 4, "/*/Nope", "/*/Nope"},
		{"zz.F", 5, "/*/Nope", "/*/Nope"},
		{"zz.F", 6, "/Nope", "/Nope"},
		{"zz.F", 8, "/*/Nope", "/*/Nope"},
		// a function that converts to or from unsafe.Pointer, and the types of such a conversion elsewhere
		{"zz.Casts", 1, "/Nope", "/Nope"},
		{"zz.F", 7, "/Nope", "/Nope"},
		{"zz.Reads", 0, "/Nope", "/Nope"},
		{"zz.Reads", 1, "/Nope", ""},
	} {
		s := states[c.fn]
		if s == nil {
			t.Fatalf("no function %s", c.fn)
		}
		root := own(s.fn.Params[c.param])
		if got := s.typedPlace(Loc{root, c.path}); got != (Loc{root, c.want}) {
			t.Errorf("%s, parameter %d, %s: %s, want %s", c.fn, c.param, c.path, got.Path, c.want)
		}
	}
}

// The walk of the copies is asked about the cut place, so the places that differ below the cut are walked and kept once.
func TestHeldReachAsksAboutThePlaceTheTypesAllow(t *testing.T) {
	l := loadModule(t, typedPathModule)
	e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
	for _, fn := range e.prog.Funcs {
		if fn.ID != "zz.F" {
			continue
		}
		s := e.newState(fn)
		root := own(fn.Params[0])
		for _, p := range []string{"/Next/*/Nope", "/Next/*/*", "/Next/*/[]/A"} {
			s.heldReach(Loc{root, p})
		}
		if _, ok := s.heldReached[Loc{root, "/Next/*"}]; !ok || len(s.heldReached) != 1 {
			t.Errorf("%d places are kept, want the one cut place: %v", len(s.heldReached), s.heldReached)
		}
		return
	}
	t.Fatal("no function F")
}
