package ir

import (
	"fmt"
	"testing"
)

func TestTypeCanonFollowsAChainOfAnyLength(t *testing.T) {
	m := TypeCanon{}
	for i := range 20 {
		m[fmt.Sprintf("p.A%d", i)] = fmt.Sprintf("[]p.A%d", i+1)
	}
	if got, want := m.Canon("p.A0"), "[][][][][][][][][][][][][][][][][][][][]p.A20"; got != want {
		t.Errorf("Canon = %q, want %q", got, want)
	}
}

func TestTypeCanonEndsACycle(t *testing.T) {
	m := TypeCanon{"p.A": "[]p.B", "p.B": "*p.A"}
	if got, want := m.Canon("p.A"), "[]*p.A"; got != want {
		t.Errorf("Canon = %q, want %q", got, want)
	}
}
