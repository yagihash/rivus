package callgraph

import (
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// asUpstream says whether got is the callees that are wanted from x/tools. They are the same ones, but for the call
// of a value that was received with ok: the copy of VTA finds callees that x/tools does not (vta/README.md).
func asUpstream[T comparable](ci ssa.CallInstruction, got, want []T) bool {
	e, ok := ci.Common().Value.(*ssa.Extract)
	if ok && e.Index == 0 {
		if u, ok := e.Tuple.(*ssa.UnOp); ok && u.Op == token.ARROW {
			return !slices.ContainsFunc(want, func(f T) bool { return !slices.Contains(got, f) })
		}
	}
	return slices.Equal(got, want)
}

// The call of a value received from a channel has the functions that were sent as its callees, however it is
// received, and not one sent on a channel of another type.
func TestCalleesOfReceivedValue(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/recv\n\ngo 1.27\n", "recv.go": `package recv

type job interface{ run() }
type sent struct{}

func (sent) run() {}

type other struct{}

func (other) run() {}

func fn()       {}
func unsent(int) {}

func put(c chan func(), d chan job, e chan func(int)) {
	c <- fn
	d <- sent{}
	e <- unsent
	var _ job = other{}
}

func plain(c chan func(), d chan job)  { f := <-c; f(); j := <-d; j.run() }
func ranged(c chan func(), d chan job) { for f := range c { f() }; for j := range d { j.run() } }
func withOK(c chan func(), d chan job) {
	if f, ok := <-c; ok {
		f()
	}
	if j, ok := <-d; ok {
		j.run()
	}
}
func selected(c chan func(), d chan job) {
	select {
	case f, ok := <-c:
		if ok {
			f()
		}
	case j := <-d:
		j.run()
	}
}
`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := map[string][]string{}
	p, err := gossa.Load(dir, []string{"./..."}, gossa.Options{WithLifted: true, OnLifted: func(prog *ssa.Program) any {
		graph := BuildGoOn(prog)
		for fn := range ssautil.AllFunctions(prog) {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					ci, ok := in.(ssa.CallInstruction)
					if !ok || ci.Common().StaticCallee() != nil {
						continue
					}
					if _, builtin := ci.Common().Value.(*ssa.Builtin); builtin {
						continue
					}
					var callees []string
					for _, c := range graph.Callees(ci) {
						callees = append(callees, c.String())
					}
					slices.Sort(callees)
					kind := "func"
					if ci.Common().IsInvoke() {
						kind = "method"
					}
					got[fn.Name()+" "+kind] = callees
				}
			}
		}
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", p.LoadErrors)
	}
	for _, fn := range []string{"plain", "ranged", "withOK", "selected"} {
		for kind, want := range map[string]string{"func": "example.com/recv.fn", "method": "(example.com/recv.sent).run"} {
			if g := got[fn+" "+kind]; !slices.Equal(g, []string{want}) {
				t.Errorf("%s: callees of the %s call %v, want %s", fn, kind, g, want)
			}
		}
	}
}
