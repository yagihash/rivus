package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The sinks that the uses of a function make, whether the row or a rule says their places.
func TestRuleSetOfAPlace(t *testing.T) {
	for _, c := range []struct {
		name string
		at   []string
	}{
		{"a part", []string{"arg0.pushConfig.pushEndpoint"}},
		{"two parts of one argument", []string{"arg0.view.query", "arg0.materializedView.query"}},
		{"a part of an element", []string{"arg1[].SQL"}},
		{"an element", []string{"arg1[]"}},
		{"a part of the receiver", []string{"recv.QueryConfig.Q"}},
		{"a field that is quoted", []string{`arg0."value"`}},
		{"a whole argument and a part of another", []string{"arg0", "arg1.SQL"}},
		{"a named argument", []string{"named.body"}},
		{"named arguments and one by place", []string{"named.path", "arg1", "named.branch"}},
		{"a part of a named argument", []string{"named.request.url"}},
		{"every argument, over the others", []string{"named.body", "args", "arg1.SQL", "varargs"}},
		{"the variadic arguments", []string{"arg0", "varargs"}},
		{"some variadic arguments", []string{"vararg2", "vararg0"}},
		{"all and one of the variadic arguments", []string{"vararg1", "varargs"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			// the places are said by the row, by its label, or by the rule, by the function
			var byLabel, byName []string
			for _, at := range c.at {
				byLabel = append(byLabel, fmt.Sprintf("{label: sql.statement, at: '%s'}", at))
				byName = append(byName, fmt.Sprintf("{function: a.F, at: '%s'}", at))
			}
			for who, files := range map[string]codeCase{
				"row": ruled(oneRule(everySource, sqlUse, ""), "used_as: ["+strings.Join(byLabel, ", ")+"]\n"),
				// the row is there for another use, which no rule is about
				"rule": ruled(oneRule(everySource, strings.Join(byName, ", "), ""), "used_as: [{label: file.path, at: arg9}]\n"),
			} {
				rs, err := lower(t, files, "m.yaml", Options{})
				if err != nil {
					t.Fatal(err)
				}
				t.Log("said by the " + who)
				sameAsGolden(t, positions(rs.Sinks))
			}
		})
	}
}

// positions drops what does not come from the uses, and makes an empty list of arguments the same as none.
func positions(sinks []model.Sink) []model.Sink {
	out := slices.Clone(sinks)
	for i := range out {
		out[i].Provenance = model.Provenance{}
		out[i].UsersUse = false
		if len(out[i].Args) == 0 {
			out[i].Args = nil
		}
	}
	return out
}
