package taint

import (
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A move to `throw` or `throw.name` puts the value in what the function panics with: recover() receives it, the whole of
// it or the one field (testdata/go/cases/thrownmoves).
func TestModelPutsAValueInAGoPanic(t *testing.T) {
	td := testutil.Testdata()
	checkCaseRules(t, "thrownmoves", testutil.Layered(t, nil, filepath.Join(td, "rules.yaml"), filepath.Join(td, "rules.rules.yaml"),
		filepath.Join(td, "cases", "thrownmoves", "moves.yaml")))
}
