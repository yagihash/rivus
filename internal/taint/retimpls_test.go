package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// What a method of an interface with several implementations returns (testdata/go/cases/elemifaceimpls).
func TestReturnOfSeveralImpls(t *testing.T) { checkCase(t, "elemifaceimpls") }

// A method with more implementations than are asked (testdata/go/cases/elemifaceimplslimit) is not followed, and the
// calls of it say so; one with as many as are asked is followed, with no such note.
func TestReturnImplsLimit(t *testing.T) {
	checkCase(t, "elemifaceimplslimit")
	res, _ := runCaseRules(t, "elemifaceimplslimit", testutil.Rules(t))
	notes := map[bool]int{}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Detail, "alias_impls") {
			notes[strings.HasSuffix(u.Func, ".Over")]++
		}
	}
	if notes[true] == 0 || notes[false] != 0 {
		t.Errorf("alias_impls records in Over %d, elsewhere %d; want some and none", notes[true], notes[false])
	}
}
