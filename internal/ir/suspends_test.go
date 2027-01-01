package ir

import (
	"strings"
	"testing"
)

// A block suspends before what follows it runs: a terminator with nothing to follow cannot say so.
func TestSuspendsOnJumpOnly(t *testing.T) {
	check := func(kind TermKind, succs []Edge) error {
		f := &Func{Blocks: []Block{{}, {}}}
		b := Block{Succs: succs, Term: Term{Kind: kind, Suspends: true}}
		return validateTerm(f, b, "f", func(LocalID, string) error { return nil }, nil)
	}
	if err := check(TermJump, []Edge{{To: 1, Kind: EdgeNormal}}); err != nil {
		t.Errorf("a jump: %v", err)
	}
	for _, kind := range []TermKind{TermReturn, TermUnreachable} {
		if err := check(kind, nil); err == nil || !strings.Contains(err.Error(), "suspends") {
			t.Errorf("%s: %v", kind, err)
		}
	}
}
