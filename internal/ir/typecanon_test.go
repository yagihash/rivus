package ir

import (
	"fmt"
	"sync"
	"testing"
)

func TestTypeCanonFollowsAChainOfAnyLength(t *testing.T) {
	aliases := map[string]string{}
	for i := range 20 {
		aliases[fmt.Sprintf("p.A%d", i)] = fmt.Sprintf("[]p.A%d", i+1)
	}
	m := NewTypeCanon(aliases)
	if got, want := m.Canon("p.A0"), "[][][][][][][][][][][][][][][][][][][][]p.A20"; got != want {
		t.Errorf("Canon = %q, want %q", got, want)
	}
}

func TestTypeCanonEndsACycle(t *testing.T) {
	m := NewTypeCanon(map[string]string{"p.A": "[]p.B", "p.B": "*p.A"})
	if got, want := m.Canon("p.A"), "[]*p.A"; got != want {
		t.Errorf("Canon = %q, want %q", got, want)
	}
}

// A string that was asked about before gets the same answer, and the answers of one set of aliases are not those of
// another: With leaves what it is made of as it was.
func TestTypeCanonKeepsAnswersPerAliases(t *testing.T) {
	base := NewTypeCanon(map[string]string{"p.A": "p.B"})
	want := func(m TypeCanon, s, want string) {
		t.Helper()
		for range 2 {
			if got := m.Canon(s); got != want {
				t.Errorf("Canon(%q) = %q, want %q", s, got, want)
			}
		}
	}
	want(base, "[]p.A", "[]p.B")
	want(base, "p.P", "p.P")
	more := base.With([]TypeAlias{{Name: "p.P", Target: "*p.A"}})
	want(more, "p.P", "*p.B")
	want(more, "[]p.A", "[]p.B")
	want(base, "p.P", "p.P")
	want(TypeCanon{}, "p.P", "p.P")
	want(TypeCanon{}.With([]TypeAlias{{Name: "p.P", Target: "*p.T"}}), "p.P", "*p.T")
}

// The workers of the analysis share one TypeCanon (run with -race).
func TestTypeCanonFromSeveralGoroutines(t *testing.T) {
	m := NewTypeCanon(map[string]string{"p.A": "p.B"})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for i := range 200 {
				if got, want := m.Canon(fmt.Sprintf("map[p.A]p.T%d", i)), fmt.Sprintf("map[p.B]p.T%d", i); got != want {
					t.Errorf("Canon = %q, want %q", got, want)
				}
			}
		})
	}
	wg.Wait()
}
