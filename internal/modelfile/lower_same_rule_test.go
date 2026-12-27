package modelfile

import (
	"fmt"
	"slices"
	"testing"
)

// What an `extend` of a rule adds stays with -no-builtin-sources-sinks, whether or not the bundled rule says the same.
// Without the flag, what both say is one item, and it stays the bundled one. A row of testdata/precedence.md is a row
// of a model or a rule, so P49 and P50 hold of both.
func TestExtendOfARuleThatSaysWhatIsBundled(t *testing.T) {
	const (
		byLabel = "{label: sql.statement}"
		byName  = "{function: a.F, at: arg0}"
		// the row that the uses of a rule by label are of; a rule that names the function needs none
		labelled = "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]\n"
		unused   = "entries:\n- function: b.G\n  moves: none\n"
	)
	for _, c := range []struct {
		named, key, add  string
		without, leftOut []string // "where origin category", and whether a use of the sink is a user's
	}{
		{byName, "used_as", byName, []string{"[0] builtin false"}, []string{"[0] human false"}},
		{byName, "used_as", "{function: a.F, at: arg1}", []string{"[0 1] human false"}, []string{"[1] human false"}},
		{byName, "value_from", "{label: file.content}", []string{"[0] builtin false"}, []string{"[0] human false"}},
		{byName, "value_from", "{label: acme/source.own}", []string{"[0] human false"}, []string{"[0] human false"}},
		{byLabel, "used_as", byLabel, []string{"[0] builtin false"}, []string{"[0] human false"}},
		{byLabel, "used_as", "{label: file.path}", []string{"[0 1] human false"}, []string{"[1] human false"}},
		{byLabel, "value_from", "{label: file.content}", []string{"[0] builtin false"}, []string{"[0] human false"}},
		{byLabel, "value_from", "{label: acme/source.own}", []string{"[0] human false"}, []string{"[0] human false"}},
	} {
		for _, flag := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s %s %s %t", c.named, c.key, c.add, flag), func(t *testing.T) {
				rows := unused
				if c.named == byLabel {
					rows = labelled
				}
				files := codeCase{"bundled-rules.yaml", oneRule("[{label: file.content}]", c.named, ""), "bundled.yaml", head + rows,
					"own.yaml", userHead + "labels: {value_from: [{name: acme/source.own, means: x}]}\nentries: []\n",
					"r.yaml", "rules:\n- extend: sql\n  add:\n    to_pair: {input: {" + c.key + ": [" + c.add + "]}}\n"}
				rs, err := lower(t, files, "bundled.yaml", Options{NoBundledSourcesSinks: flag})
				if err != nil {
					t.Fatal(err)
				}
				// the sinks of a function that rules name and no row is about are in the set of the file of its first use
				if c.named == byName {
					for _, file := range []string{"bundled-rules.yaml", "r.yaml"} {
						of, err := lower(t, files, file, Options{NoBundledSourcesSinks: flag})
						if err != nil {
							t.Fatal(err)
						}
						rs.Sinks = append(rs.Sinks, of.Sinks...)
					}
				}
				var got []string
				for _, s := range rs.Sinks {
					got = append(got, fmt.Sprintf("%v %s %t", s.Args, s.Origin, s.UsersUse))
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
