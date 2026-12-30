package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// originUseFuncs loads a module of one package made of src and gives its functions by name.
func originUseFuncs(t *testing.T, src string) (*loaded, map[string]*sg.Func) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module m\n\ngo 1.27\n", "m.go": "package m\n\n" + src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	fns := map[string]*sg.Func{}
	for id, f := range l.sg.ByID {
		if _, name, ok := strings.Cut(id, "m."); ok {
			fns[name] = f
		}
	}
	return l, fns
}

// The functions of a cycle reach each other, so the answer of each does not depend on which of them was asked first. A
// and B call each other and only A leaves the cycle, to a function that calls what it is given: the walk that starts at
// A meets A again from B before it has seen the way out. D and E are a cycle with no way to a call. F makes a closure
// that hands what it captured back to F.
func TestDecidesCallsInCycles(t *testing.T) {
	l, fns := originUseFuncs(t, `
func A(f func(), n int) {
	if n > 0 {
		B(f, n-1)
	}
	C(f, n)
}
func B(f func(), n int) { A(f, n) }
func C(f func(), n int) { f() }
func D(f func(), n int) {
	if n > 0 {
		E(f, n-1)
	}
}
func E(f func(), n int) { D(f, n) }
func F(f func(), n int) {
	g := func() { F(f, n-1) }
	if n > 0 {
		g()
	}
}
`)
	want := map[string]bool{"A": true, "B": true, "C": true, "D": false, "E": false, "F": false}
	names := []string{"A", "B", "C", "D", "E", "F"}
	for first := range names {
		for _, step := range []int{1, len(names) - 1} { // forwards and backwards from each
			e := &Engine{prog: l.sg}
			for k := range names {
				name := names[(first+k*step)%len(names)]
				fn := fns[name]
				if fn == nil {
					t.Fatalf("no function %s", name)
				}
				if got := e.decidesCalls(fn, 0); got != want[name] {
					t.Errorf("starting at %s, step %d: decidesCalls(%s) = %v, want %v", names[first], step, name, got, want[name])
				}
			}
		}
	}
}

// Every function of a chain of calls is asked about, the head first: the instructions read grow as the length of the
// chain, whether its end calls what it is handed or not.
func TestDecidesCallsReadsAChainOnce(t *testing.T) {
	for _, c := range []struct {
		name, end string
		want      bool
	}{{"called at the end", "f()", true}, {"never called", "_ = f", false}} {
		t.Run(c.name, func(t *testing.T) {
			read := func(n int) int64 {
				var src strings.Builder
				for i := range n - 1 {
					fmt.Fprintf(&src, "func C%d(f func()) { C%d(f) }\n", i, i+1)
				}
				fmt.Fprintf(&src, "func C%d(f func()) { %s }\n", n-1, c.end)
				l, fns := originUseFuncs(t, src.String())
				e := &Engine{prog: l.sg}
				for i := range n {
					if got := e.decidesCalls(fns[fmt.Sprintf("C%d", i)], 0); got != c.want {
						t.Fatalf("decidesCalls(C%d) = %v, want %v", i, got, c.want)
					}
				}
				return e.originUse.scanned.Load()
			}
			short, long := read(100), read(200)
			if short == 0 || long > short*5/2 {
				t.Errorf("instructions read: %d for 100 functions, %d for 200: want about twice", short, long)
			}
		})
	}
}
