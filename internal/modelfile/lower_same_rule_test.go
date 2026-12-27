package modelfile

import (
	"fmt"
	"slices"
	"testing"
)

// What an `extend` of a rule adds stays with -no-builtin-sources-sinks, whether or not the bundled rule says the same.
// Without the flag, what both say is one item, and it stays the bundled one. A row of the table of which file wins
// (skills/rivus-usage/references/precedence.md) is a row of
// a model or a rule, so P49 and P50 hold of both.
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

// The same where a flag takes out the bundled rows of the function (-no-builtin-rules, -rules-exclude): without them a
// bundled use of a rule asks for nothing, so a use by function that the user says too has to be the user's. A use by
// label asks for a sink of the rows that have the label, so there is one only where the user has such a row.
func TestExtendOfARuleWhereTheRowsAreOut(t *testing.T) {
	const (
		byLabel = "{label: sql.statement}"
		byName  = "{function: a.F, at: arg0}"
		row     = "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n"
		ownRow  = "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg1}]\n"
	)
	for _, c := range []struct {
		named, key, add string
		own             string   // the user's model file
		want            []string // "where, what it accepts"
		unused          bool     // the rows are out because the program does not use the library, with no flag
	}{
		{byName, "used_as", byName, "", []string{"[0] [file_content]"}, false},
		{byName, "used_as", "{function: a.F, at: arg1}", "", []string{"[1] [file_content]"}, false},
		// a source alone does not bring back a use that is out, whether or not the rule has the source
		{byName, "value_from", "{label: file.content}", "", nil, false},
		{byName, "value_from", "{label: acme/source.own}", "", nil, false},
		{byLabel, "used_as", byLabel, "", nil, false},
		{byLabel, "value_from", "{label: file.content}", "", nil, false},
		{byLabel, "used_as", byLabel, ownRow, []string{"[1] [file_content]"}, false},
		{byLabel, "value_from", "{label: file.content}", ownRow, []string{"[1] [file_content]"}, false},
		{byLabel, "value_from", "{label: acme/source.own}", ownRow, []string{"[1] [acme/source.own file_content]"}, false},
		// what no flag took out stays as it is: the use is the bundled one, and asks for nothing
		{byName, "used_as", byName, "", nil, true},
	} {
		t.Run(fmt.Sprintf("%s %s %s %t", c.named, c.key, c.add, c.own != "" || c.unused), func(t *testing.T) {
			own := c.own
			if own == "" {
				own = "entries: []\n"
			}
			files := codeCase{"bundled-rules.yaml", oneRule("[{label: file.content}]", c.named, ""), "bundled.yaml", head + row,
				"own.yaml", userHead + "labels: {value_from: [{name: acme/source.own, means: x}]}\n" + own,
				"r.yaml", "rules:\n- extend: sql\n  add:\n    to_pair: {input: {" + c.key + ": [" + c.add + "]}}\n"}
			o := Options{Excluded: []FileID{{Name: "bundled.yaml", Bundled: true}}}
			if c.unused {
				o = Options{NotLoaded: []string{"bundled.yaml"}}
			}
			var got []string
			for _, file := range []string{"own.yaml", "r.yaml", "bundled-rules.yaml"} {
				rs, err := lower(t, files, file, o)
				if err != nil {
					t.Fatal(err)
				}
				for _, s := range rs.Sinks {
					got = append(got, fmt.Sprint(s.Args, " ", s.Accepts))
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
