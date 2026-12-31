package taint

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/testutil"
)

// A move to `throw` or `throw.name` puts the value in what the function panics with: recover() receives it, the whole of
// it or the one field (testdata/go/cases/thrownmoves).
func TestModelPutsAValueInAGoPanic(t *testing.T) {
	td := testutil.Testdata()
	rules := func() *model.Rules {
		return testutil.Layered(t, nil, filepath.Join(td, "rules.yaml"), filepath.Join(td, "rules.rules.yaml"),
			filepath.Join(td, "cases", "thrownmoves", "moves.yaml"))
	}
	checkCaseRules(t, "thrownmoves", rules())

	// a move to throw says nothing of the number that a call returns: the input stops there as it does without the move
	res, _ := runCaseRules(t, "thrownmoves", rules())
	var stopped []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindNumericStop {
			// one note for each kind of source: Func is the first of its functions only, Candidates has every one
			for _, fn := range u.Candidates {
				stopped = append(stopped, fn[strings.LastIndex(fn, ".")+1:])
			}
		}
	}
	slices.Sort(stopped)
	if want := []string{"Number"}; !slices.Equal(stopped, want) {
		t.Errorf("numeric_stop in %v, want %v", stopped, want)
	}
}
