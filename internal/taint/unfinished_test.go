package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A stop inside a round of a large recursion leaves the functions that the round skipped in Unfinished. With more than one
// worker, other components of the level are being published meanwhile: run with -race, the writes of the marks must not race.
func TestStopInARoundOfARecursionLeavesTheSkippedUnfinished(t *testing.T) {
	const rings, size = 24, 2 * parallelSCC
	var b strings.Builder
	b.WriteString("package zz\n")
	for r := range rings {
		for i := range size {
			fmt.Fprintf(&b, "\nfunc r%d_f%d(s string, n int) string {\n\tif n == 0 {\n\t\treturn s\n\t}\n\treturn r%d_f%d(s, n-1)\n}\n", r, i, r, (i+1)%size)
		}
	}
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": b.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	rules := &model.Rules{Sinks: map[string][]model.Sink{}}
	for _, workers := range []int{1, 4} {
		// the clock ends before one of the functions is computed: the calls of the hook are those of the components of the
		// level and of the functions of each round
		for _, at := range []int64{6, 100} {
			var calls atomic.Int64
			up := &atomic.Bool{}
			hook := func(int) {
				if calls.Add(1) == at {
					up.Store(true)
				}
			}
			dispatchJitter.Store(&hook)
			o := DefaultOptions()
			o.Workers, o.TimeUp = workers, up
			e := l.engine(l.sites(rules), rules, o)
			res := e.Run()
			dispatchJitter.Store(nil)
			never := map[string]bool{}
			for _, u := range res.Unfinished {
				if !u.Analyzed {
					never[u.Func] = true
				}
			}
			if !res.Stats.TimedOut || len(never) == 0 {
				t.Fatalf("workers %d, at %d: timed out %v, never analysed %d", workers, at, res.Stats.TimedOut, len(never))
			}
			for _, fn := range e.prog.Funcs {
				if e.states[fn] == nil && !never[e.funcID(fn)] {
					t.Errorf("workers %d, at %d: %s was not analysed and is not in Unfinished", workers, at, e.funcID(fn))
				}
			}
		}
	}
}
