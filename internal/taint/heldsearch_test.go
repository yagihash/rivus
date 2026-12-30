package taint

import (
	"strings"
	"testing"
)

// heldPlaces is how many places the searches behind held values visit on a function that copies a recursive struct out of
// itself through a slice, twice per step, and writes through it after each step.
func heldPlaces(t *testing.T, steps int) int64 {
	t.Helper()
	var b strings.Builder
	b.WriteString(`package zz

type O struct{ v string }

type T struct {
	x    any
	kids []T
}

func set(t T, s string) { t.x.(*O).v = s }

func F(s string) {
	t := T{x: &O{}}
`)
	for range steps {
		b.WriteString("\tt.kids = []T{t}\n\tt = t.kids[0]\n\tt.kids = []T{t}\n\tt = t.kids[0]\n\tset(t, s)\n")
	}
	b.WriteString("}\n")
	l := loadModule(t, b.String())
	rules := emptyRules()
	opts := DefaultOptions()
	opts.Workers = 1
	e := l.engine(l.sites(rules), rules, opts)
	e.Run()
	return e.heldPlaces.Load()
}

// The places that are searched grow with the square of the steps at most (the copies of each step are those of every step
// before), not with their cube: a place that was searched is not searched again for the next write.
func TestHeldSearchDoesNotGrowCubically(t *testing.T) {
	t.Parallel()
	small, mid, big := heldPlaces(t, 15), heldPlaces(t, 30), heldPlaces(t, 60)
	t.Log(small, mid, big)
	if small == 0 {
		t.Fatal("nothing was searched")
	}
	// twice the steps: 4 times for a square, 8 times for a cube
	if mid > 5*small || big > 5*mid {
		t.Errorf("places searched at 15, 30 and 60 steps: %d, %d, %d: more than 5 times as many for twice the steps", small, mid, big)
	}
}
