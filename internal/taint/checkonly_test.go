package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A function that only checks the characters it is given (validRune: it gives nothing back, writes nothing, and what it
// calls gives a number or a bool) does not take a character out, so the function that hands it characters does not carry
// one out either. One that hands a character to a sink does (testdata/go/cases/numrune).
func TestPassesCharOnLeavesOutChecks(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/numrune/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	got := map[string]bool{}
	for _, fn := range eng.prog.Funcs {
		for _, name := range []string{"numrune.Validate", "numrune.Leak"} {
			if strings.HasSuffix(fn.ID, name) {
				got[name] = (&state{fn: fn}).passesCharOn()
			}
		}
	}
	if len(got) != 2 {
		t.Fatalf("functions not found: %v", got)
	}
	if got["numrune.Validate"] {
		t.Errorf("Validate hands characters to a check only, but passesCharOn says it takes one out")
	}
	if !got["numrune.Leak"] {
		t.Errorf("Leak hands a character to a function that sinks it, but passesCharOn says it does not")
	}
}
