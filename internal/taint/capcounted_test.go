package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The case holds: the flows through a closure made in a recursion stay when its steps of captured values count.
func TestCountedCapsCase(t *testing.T) { checkCase(t, "caprec") }

// The steps of the closure made in the recursion of walk, a recursion through an interface, and of the closure given
// to the recursion of run count in the depth of a path; those of the closure made and called outside a recursion stay
// free.
func TestCountedCapsAreThoseOfARecursion(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/caprec/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	const sym = "example.com/cases/cases/caprec."
	counted := e.countedCaps()
	for _, tc := range []struct {
		closure string
		counts  bool
	}{
		{"(example.com/cases/cases/caprec.impl).walk$1", true},
		{sym + "Given$1", true},
		{sym + "Once$1", false},
	} {
		seg := capSeg(closureName(e.root.Relative(tc.closure)), 0)
		if got := counted.counts(seg); got != tc.counts {
			t.Errorf("counts(%s) = %v, want %v (counted %v)", tc.closure, got, tc.counts, counted)
		}
	}
}

func TestPathTruncOfCountedCaps(t *testing.T) {
	c := countedCaps{"cap:r": {}}
	for _, tc := range []struct {
		p, want string
		cut     bool
	}{
		{"/cap:r:0/a/b", "/cap:r:0/a/b", false},
		{"/cap:r:0/a/b/c", "/cap:r:0/a/b", true},
		{"/cap:h:0/a/b/c", "/cap:h:0/a/b/c", false},
		{"/cap:h:0/cap:r:1/a/b/c", "/cap:h:0/cap:r:1/a/b", true},
		{"/cap:r:0/*/a/b/c", "/cap:r:0/*/a/b", true},
	} {
		got, cut := c.pathTrunc(tc.p, 3, maxElemSegs)
		if got != tc.want || cut != tc.cut {
			t.Errorf("pathTrunc(%q) = %q, %v, want %q, %v", tc.p, got, cut, tc.want, tc.cut)
		}
	}
}
