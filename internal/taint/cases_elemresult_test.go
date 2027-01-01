package taint

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// An element that a function of slices hands out is the object of the slice: its fields are the ones a caller filled.
func TestElementResultsHaveTheFieldsOfTheElements(t *testing.T) {
	res, _ := runCase(t, "elemresult")
	noted := 0
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Snippet, "@sink(write)") {
			continue
		}
		noted++
		if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias }) {
			t.Errorf("the write through the element that was handed out has no %s: %v", KindPointerAlias, f.Uncertainties)
		}
	}
	if noted != 1 {
		t.Errorf("findings at the write through an element = %d, want 1", noted)
	}
	checkCase(t, "elemresult")
}

// A model that names two operands hands out an element of either.
func TestElementResultsOfTwoOperands(t *testing.T) {
	checkCaseRules(t, "elempick", testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(testutil.Testdata(), "cases", "elempick", "pick.yaml")))
}

// The elements of a list that a returned struct holds keep their fields apart.
func TestElementFieldsThroughAReturnedStruct(t *testing.T) { checkCase(t, "heldlist") }
