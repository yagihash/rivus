package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// runCasesDeps is runCaseDeps over several cases together: the closure of maps.Keys is shared by them, and the flow of one
// reaches its sink by a summary that the others made too.
func runCasesDeps(t testing.TB, names ...string) *Result {
	t.Helper()
	var pats []string
	for _, n := range names {
		pats = append(pats, "./cases/"+n+"/...")
	}
	p, err := gossa.Load(testutil.Testdata(), pats, gossa.Options{NaiveForm: true, WithLifted: true, Deps: true, OnLifted: goir.LiftedTable})
	if err != nil {
		t.Fatal(err)
	}
	irp, err := goir.Extract(p, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(irp))
	if err != nil {
		t.Fatal(err)
	}
	l := &loaded{gossa: p, ir: irp, texts: goir.NewTexts(p), sg: g}
	rules := testutil.Rules(t)
	rules.Expand(p, 0)
	return l.engine(l.sites(rules), rules, DefaultOptions()).Run()
}

// stepsOfFinding is the "func | desc" lines of the first path of the finding whose source is in srcFunc and sink in sinkFunc.
func stepsOfFinding(t *testing.T, fs []*Finding, srcFunc, sinkFunc string) []string {
	t.Helper()
	for _, f := range fs {
		if strings.HasSuffix(f.Source.Func, srcFunc) && strings.HasSuffix(f.Sink.Func, sinkFunc) {
			var out []string
			for _, st := range f.Paths[0].StepList() {
				out = append(out, strings.ReplaceAll(st.Func+" | "+st.Desc, "example.com/cases/cases/", ""))
			}
			return out
		}
	}
	for _, f := range fs {
		t.Logf("finding %s -> %s", f.Source.Func, f.Sink.Func)
	}
	t.Fatalf("no finding from %s to %s", srcFunc, sinkFunc)
	return nil
}

func indexOf(steps []string, want string) int {
	for i, s := range steps {
		if strings.HasPrefix(s, want) {
			return i
		}
	}
	return -1
}

// A function that returns a function value and a caller that runs it (a range statement over maps.Keys): the call of the
// returned function has no position in the source, and the path still has it, so that it does not go from the callee that returned
// the value into the function that it made with no call between.
func TestPathHasTheCallOfAReturnedFunctionValue(t *testing.T) {
	steps := stepsOfFinding(t, runCasesDeps(t, "seqstdrange", "seqstdshared", "mapkv").Findings, "RangeKeys", "RangeKeys$1")
	call := indexOf(steps, "seqstdrange.RangeKeys | call maps.Keys[map[string]string, string, string]$1")
	rng := indexOf(steps, "maps.Keys[map[string]string, string, string]$1 | range key")
	if call < 0 || rng != call+1 {
		t.Errorf("the call of the returned function is not just before its body's first step: %q", steps)
	}
}

// A function that reads a global variable that another function wrote: the writer's steps come before the call of the reader, which
// is where the work of the reader begins.
func TestPathHasTheWriterOfAGlobalBeforeTheCall(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	steps := stepsOfFinding(t, prog.engine(st, rules, DefaultOptions()).Run().Findings, "WriteGlobal", "ReadGlobal")
	store := indexOf(steps, "inter.Store | store")
	call := indexOf(steps, "inter.ReadGlobal | call inter.Load")
	load := indexOf(steps, "inter.Load | load")
	if store < 0 || call != store+1 || load != call+1 {
		t.Errorf("want the store of the writer, the call of Load, then its load: %q", steps)
	}
}
