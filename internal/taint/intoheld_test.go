package taint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A decode into the address of a variable also writes what the variable holds (testdata/go/cases/intoheld).
func TestDecodeIntoWhatAVariableHolds(t *testing.T) { checkCase(t, "intoheld") }

// Which object a variable holds at a call is not told, so a sanitizer row with into_held takes none of them for clean:
// what the body of the function writes there is still followed (testdata/go/cases/intoheldclean).
func TestIntoHeldOfASanitizerHidesNoWriteOfTheBody(t *testing.T) {
	model := filepath.Join(t.TempDir(), "clean.yaml")
	if err := os.WriteFile(model, []byte(`model: t/clean
language: go
entries:
- function: example.com/cases/cases/intoheldclean.Store
  moves: [{from: arg0, to: arg1, into_held: true}]
  adds_check: [{label: checked.for_every_rule, at: arg1}]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	checkCaseRules(t, "intoheldclean", testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), model))
}
