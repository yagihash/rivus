package builtin

import (
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
)

// What a flag takes out of a use that a shipped rule names goes by the rows of its function (a user's `extend` that says
// the use too stands for it where a flag took them out), so each such function has to have a shipped row.
func TestFunctionsThatShippedRulesNameHaveRows(t *testing.T) {
	y, err := Layer(nil, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	for _, r := range y.l.Rows {
		if r.Kind == modelfile.RowFunction || r.Kind == modelfile.RowType {
			rows[r.Name] = true
		}
	}
	named := 0
	for _, r := range y.l.Rules {
		for _, p := range r.Pairs {
			for _, u := range p.UsedAs {
				if u.Function == "" {
					continue
				}
				named++
				if !rows[u.Function] {
					t.Errorf("rule %s names %s, which has no row", r.ID, u.Function)
				}
			}
		}
	}
	if named == 0 {
		t.Error("no shipped rule names a function")
	}
}
