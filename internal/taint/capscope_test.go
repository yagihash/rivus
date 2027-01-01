package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What is remembered of a path when it gets its number is what capScope says of the path: whether it goes through a step
// that holds a captured value.
func TestInternedCapturedAgreesWithCapScope(t *testing.T) {
	for _, p := range []string{
		"", "/a/b", "/cap:x:0", "/cap:x:0/a", "/a/cap:x:0/b/cap:y:1/c", "/a/cap:x:0/[k:v]", "/[a:b]/c", "/mycap:x", "cap:x", "/cap",
	} {
		if got, want := intern(p).captured(), capScope(p) != ""; got != want {
			t.Errorf("intern(%q).captured() = %v, want %v", p, got, want)
		}
	}
}

// A full cell merges what is put into it into the whole parameter, and says that it lost a captured value only for a path
// that had a captured step: the whole does not carry that part.
func TestAFullCellSaysThatItLostACapturedValue(t *testing.T) {
	loc := Loc{Root{&sg.Value{Class: ir.ClassString}, -1}, ""}
	for path, want := range map[string]bool{"/a/cap:x:0/b": true, "/a/b": false} {
		s := newChainState()
		s.paramElems = map[Loc]*int32{loc: new(int32(maxCellElems + 1))}
		got := s.targetOf(loc, Elem{Kind: Param}.WithPath(path), false)
		if !got.widened || got.capLost != want {
			t.Errorf("path %q: widened %v, capLost %v, want true and %v", path, got.widened, got.capLost, want)
		}
	}
}
