package ir

import "testing"

// CanonType is asked for at every store and load of the analysis, so it must not make its table again for each call.
func TestCanonTypeIsMadeOnce(t *testing.T) {
	for name, p := range map[string]*Program{
		"aliases":    {TypeAliases: []TypeAlias{{Name: "p.A", Target: "p.B"}}},
		"no aliases": {},
	} {
		p.CanonType()
		if n := testing.AllocsPerRun(100, func() { p.CanonType() }); n != 0 {
			t.Errorf("%s: CanonType allocates %v times a call after the first", name, n)
		}
	}
}

// The table is that of the aliases the program has now.
func TestCanonTypeFollowsTheAliases(t *testing.T) {
	p := &Program{}
	want := func(name, target string) {
		t.Helper()
		if got := p.CanonType().Canon(name); got != target {
			t.Errorf("Canon(%q) = %q, want %q", name, got, target)
		}
	}
	want("p.A", "p.A")
	p.TypeAliases = append(p.TypeAliases, TypeAlias{Name: "p.A", Target: "p.B"})
	want("p.A", "p.B")
	p.TypeAliases = []TypeAlias{{Name: "p.A", Target: "p.C"}}
	want("p.A", "p.C")
}
