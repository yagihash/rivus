package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A row with match: implementations that loses to a bundled row is in the report of its file, and stderr has a line only
// where it lost at every implementation that the program has.
func TestOutrankedRowsAreReported(t *testing.T) {
	t.Parallel()
	// Emb has the Write of bytes.Buffer, which has a bundled row; Mine has no row of its own.
	const embeds = "package lib\n\nimport \"bytes\"\n\ntype WW interface{ Write(p []byte) (int, error) }\n\ntype Emb struct{ *bytes.Buffer }\n"
	const mine = "\ntype Mine struct{}\n\nfunc (Mine) Write(p []byte) (int, error) { return 0, nil }\n"
	const file = "model: acme/own\nlanguage: go\nentries:\n- function: (example.com/tmp/lib.WW).Write\n  match: implementations\n  moves: none\n"
	want := []model.LostFact{{Fact: model.FactMoves, To: model.ToBundled}}
	for _, c := range []struct {
		name, lib string
		told      bool
	}{
		{"everywhere", embeds, true},
		{"in part", embeds + mine, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := newWorkspace(t)
			w.write("lib/lib.go", c.lib)
			w.write("main/main.go", "package main\n\nimport _ \"example.com/tmp/lib\"\n\nfunc main() {}\n")
			w.write(".rivus/rules/p.yaml", file)
			rep, _, stderr, err := runRemovals(t, w)
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			if len(rep.ProjectRules) != 1 || len(rep.ProjectRules[0].OutrankedRows) != 1 {
				t.Fatalf("project_rules %+v", rep.ProjectRules)
			}
			row := rep.ProjectRules[0].OutrankedRows[0]
			if row.Name != "(example.com/tmp/lib.WW).Write" || len(row.Functions) != 1 || row.Functions[0].Name != "(*bytes.Buffer).Write" || !reflect.DeepEqual(row.Functions[0].Lost, want) {
				t.Errorf("outranked_rows %+v", row)
			}
			told := slices.DeleteFunc(strings.Split(stderr, "\n"), func(l string) bool { return !strings.Contains(l, "outranked_rows") })
			if (len(told) == 1) != c.told || len(told) > 1 || c.told && (!strings.Contains(told[0], "(example.com/tmp/lib.WW).Write") || !strings.Contains(told[0], "1 row(s) of your model or rule files with")) {
				t.Errorf("told %q, want a line: %v", told, c.told)
			}
		})
	}
}
