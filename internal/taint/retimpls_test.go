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
	notes := map[string]int{}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Detail, "alias_impls") {
			notes[u.Func[strings.LastIndex(u.Func, ".")+1:]]++
		}
	}
	// one function past the limit for each way of returning a reference: into an operand, to a package variable, out of an element
	past := []string{"Over", "OverGlobal", "OverElem"}
	for _, fn := range past {
		if notes[fn] == 0 {
			t.Errorf("no alias_impls record in %s", fn)
		}
		delete(notes, fn)
	}
	if len(notes) != 0 {
		t.Errorf("alias_impls records in other functions: %v", notes)
	}
}
