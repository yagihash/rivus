package taint

import (
	"slices"
	"strings"
	"testing"
)

// A write through what a function hands back of another constructor reaches what the caller put in
// (testdata/go/cases/ctorchain). What is held too deep to be told is noted.
func TestWriteThroughAConstructorResultThatIsHandedOn(t *testing.T) {
	checkCase(t, "ctorchain")
	res, _ := runCase(t, "ctorchain")
	for _, fn := range []string{"sixDeep", "sevenDeep"} {
		id := "example.com/cases/cases/ctorchain." + fn
		if !slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool {
			return strings.HasPrefix(u.Detail, "alias_limit:") && strings.Contains(u.Detail, "steps deep") && slices.Contains(u.Candidates, id)
		}) {
			t.Errorf("no alias_limit note for %s", fn)
		}
	}
}
