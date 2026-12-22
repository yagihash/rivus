package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// ringStats analyses n functions that call each other in a ring, every one through a closure that the same wrapper runs, so
// that each call of the wrapper is narrowed to one closure and whatever a function learns from the next goes round the ring
// one function at a time.
func ringStats(t *testing.T, n int) Stats {
	t.Helper()
	var b strings.Builder
	b.WriteString(`package zz

type Ctx struct{ a, b map[int]bool }

func each(times int, body func(int)) {
	for i := 0; i < times; i++ {
		body(i)
	}
}
`)
	for i := range n {
		fmt.Fprintf(&b, `
func f%d(c *Ctx, n int) {
	for k, v := range c.a {
		c.b[k] = v
	}
	if n > 0 {
		each(1, func(int) { f%d(c, n-1) })
	}
}
`, i, (i+1)%n)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module zz\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "zz.go"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	l := loadIR(t, dir, "./...")
	rules := &model.Rules{}
	rules.Sinks = map[string][]model.Sink{}
	opts := DefaultOptions()
	opts.Workers = 1
	return New(l.sg, l.texts, sites.Enumerate(ir.MemSource(l.ir), l.texts, rules), rules, opts).Run().Stats
}

// The number of passes does not grow with the length of a ring of recursive calls: a long ring converges as a short one does.
func TestPassesDoNotGrowWithRecursionRing(t *testing.T) {
	short, long := ringStats(t, 6), ringStats(t, 73)
	if !long.Converged || long.Passes != short.Passes {
		t.Errorf("ring of 73: converged=%v after %d passes, ring of 6: %d passes", long.Converged, long.Passes, short.Passes)
	}
}
