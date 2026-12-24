package taint

import (
	"fmt"
	"strings"
	"testing"
)

// heldCopies is a struct value that holds a pointer, copied n times in a row, with a write through each copy.
func heldCopies(n int) string {
	var b strings.Builder
	b.WriteString("package zz\n\ntype obj struct{ v string }\ntype box struct{ first *obj }\n\n")
	b.WriteString("func F(s string) string {\na := &obj{}\nh0 := box{a}\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "h%d := h%d\nh%d.first.v = s\n", i, i-1, i)
	}
	fmt.Fprintf(&b, "_ = h%d\nreturn a.v\n}\n", n)
	return b.String()
}

// The walk back along a chain of copies keeps what it found, so its steps grow in proportion to the chain and not to its
// square. The square shows in no other work counter, and time is no judge of it.
func TestHeldPointerWalkGrowsWithTheCopies(t *testing.T) {
	steps := func(n int) int64 {
		l := loadModule(t, heldCopies(n))
		e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
		e.Run()
		return e.heldSteps.Load()
	}
	small, large := steps(100), steps(400)
	t.Logf("steps: %d at 100 copies, %d at 400", small, large)
	if small == 0 {
		t.Fatal("the walk did not run")
	}
	if large > 5*small {
		t.Errorf("4 times the copies took %.1f times the steps (%d, %d)", float64(large)/float64(small), small, large)
	}
}
