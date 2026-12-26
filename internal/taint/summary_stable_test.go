package taint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// Every summary that the fixed cases keep is a fixed point of the join.
func TestSummariesOfTheCasesAreFixedPointsOfTheJoin(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	eng.Run()
	if len(eng.summaries) == 0 {
		t.Fatal("no summary was checked")
	}
	for _, u := range eng.UnstableSummaries() {
		t.Error(u)
	}
	t.Logf("%d summaries and %d of analyses with arguments checked", len(eng.summaries), len(eng.specs))
}

// The same for the summary of an analysis with a function given as an argument: pick returns both b and its field L, formatted,
// so a first analysis has the part beside the flat whole until the join takes it.
func TestASummaryOfAnAnalysisWithArgumentsIsAFixedPointOfTheJoin(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module spec\n\ngo 1.27\n",
		"a.go": `package spec

import "fmt"

type Box struct{ L, M string }

func pick(f func(), b Box) string {
	f()
	return fmt.Sprint(b) + fmt.Sprint(b.L)
}

func nothing() {}

func Use(b Box) string { return pick(nothing, b) }
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prog := loadIR(t, dir, "./...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	eng.Run()
	if len(eng.specs) == 0 {
		t.Fatal("pick was not analysed with its argument")
	}
	for _, u := range eng.UnstableSummaries() {
		t.Error(u)
	}
}
