package modelfile

import (
	"fmt"
	"slices"
	"testing"
)

// What an `extend` adds stays with -no-builtin-sources-sinks, whether or not the bundled row says the same. Without the
// flag, what both say is one item, and it stays the bundled one.
func TestExtendThatSaysWhatIsBundled(t *testing.T) {
	const row = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n  used_as: [{label: sql.statement, at: arg0}]\n"
	for _, c := range []struct {
		key, add         string
		without, leftOut []string // the rules of the key, "where origin", and "users" for a sink with a use of the user's
	}{
		{"used_as", "{label: sql.statement, at: arg0}", []string{"[0] builtin false"}, []string{"[0] builtin true"}},
		{"used_as", "{label: sql.statement, at: arg1}", []string{"[0 1] builtin true"}, []string{"[1] builtin true"}},
		{"value_from", "{label: http.request, at: result0}", []string{"[] builtin"}, []string{"[] human"}},
		{"value_from", "{label: http.request, at: arg1}", nil, []string{"[1] human"}},
	} {
		for _, flag := range []bool{false, true} {
			if c.without == nil && !flag {
				continue // a function cannot give values both at a result and at an argument
			}
			t.Run(fmt.Sprintf("%s %s %t", c.key, c.add, flag), func(t *testing.T) {
				files := codeCase{"bundled-rules.yaml", oneRule(everySource, sqlUse, ""), "bundled.yaml", row,
					"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {" + c.key + ": [" + c.add + "]}\n"}
				rs, err := lower(t, files, "bundled.yaml", Options{NoBundledSourcesSinks: flag})
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				if c.key == "used_as" {
					for _, s := range rs.Sinks {
						got = append(got, fmt.Sprintf("%v %s %t", s.Args, s.Origin, s.UsersUse))
					}
				} else {
					for _, s := range rs.Sources {
						got = append(got, fmt.Sprint(s.Out, " ", s.Origin))
					}
				}
				want := c.without
				if flag {
					want = c.leftOut
				}
				if !slices.Equal(got, want) {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}
