package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A string constant that decides a branch is followed through the functions that only pass it on
// (testdata/go/cases/branchpass): the side that it rules out has no flow, and one that is not decided by it keeps both.
func TestABranchConstantThatIsPassedOn(t *testing.T) {
	checkSides(t, "branchpass", "OtherArmC", "TwoCallsAwayC", "BothC",
		"SameSideF", "OtherConstF", "TwoConstantsF", "RuntimeF", "ChangedF", "SometimesChangedF", "ChangedByClosureF", "BothF", "FuncValueF")
}

// The analyses made for the constants that are passed on grow with the length of the chain of calls, not with its square: an
// analysis passes them on to maxSpecDepth functions. Every link is also called with a constant of its own, and the last two
// call each other.
func TestBranchConstantAnalysesGrowWithTheChain(t *testing.T) {
	runs := func(n int) int {
		var src strings.Builder
		src.WriteString("package main\n\nfunc f0(s string) {\n\tif s == \"a\" {\n\t\tprintln(1)\n\t} else {\n\t\tprintln(2)\n\t}\n}\n\n")
		for i := 1; i < n; i++ {
			fmt.Fprintf(&src, "func f%d(s string) { f%d(s) }\n", i, i-1)
		}
		fmt.Fprintf(&src, "func even(s string) { odd(s); f%d(s) }\nfunc odd(s string) { even(s) }\n\nfunc main() {\n\teven(\"a\")\n", n-1)
		for i := range n {
			fmt.Fprintf(&src, "\tf%d(\"a\")\n\tf%d(\"b\")\n", i, i)
		}
		src.WriteString("}\n")
		dir := t.TempDir()
		for name, text := range map[string]string{"go.mod": "module chain\n\ngo 1.24\n", "main.go": src.String()} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		prog := loadIR(t, dir, "./...")
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
		return res.Stats.Reanalyses
	}
	short, long, longer := runs(8), runs(16), runs(32)
	t.Logf("analyses with constants: %d of 8 links, %d of 16, %d of 32", short, long, longer)
	if short == 0 {
		t.Fatal("no analysis with a constant was made")
	}
	if long-short <= 0 || longer-long > 2*(long-short) {
		t.Errorf("analyses: %d of 8 links, %d of 16, %d of 32: more than linear", short, long, longer)
	}
}
