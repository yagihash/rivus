package main

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A file of the analysed project also says in the report what it adds to built-in rows and rules that can hide a
// finding, and the places it says are no source, with a line on stderr. What takes nothing from what rivus ships is not
// listed.
func TestProjectAdditionsThatHideAreReported(t *testing.T) {
	t.Parallel()
	const (
		ginQuery = "(*github.com/gin-gonic/gin.Context).Query"
		every    = "checked.for_every_rule"
		check    = "- extend: path/filepath.Clean\n  add: {adds_check: [{label: " + every + ", at: result}]}\n"
	)
	extendRow := func(name, add string) string { return removalsModel + "- extend: " + name + "\n  add: {" + add + "}\n" }
	extendedRow := func(name string, moves bool, checks ...string) model.Removals {
		return model.Removals{ExtendedRows: []model.ExtendedRow{{RowName: row(name), Checks: checks, Moves: moves}}}
	}
	none := func(names ...string) model.Removals {
		var out model.Removals
		for _, n := range names {
			out.RemovedSources = append(out.RemovedSources, row(n))
		}
		return out
	}
	cases := []struct {
		name string
		pack bool // the program uses gin
		file string
		want model.Removals
		told string // "" is no line
	}{
		{name: "a check added to a rule", file: "rules:\n- extend: command_injection\n  add: {not_reported_when_checked: [" + every + "]}\n",
			want: model.Removals{ExtendedRules: []model.RuleCheck{{Rule: "command_injection", Check: every}}},
			told: "checks added to rules: 1,"},
		{name: "a check that the rule already hides on", file: "rules:\n- extend: command_injection\n  add: {not_reported_when_checked: [converted.number]}\n"},
		{name: "a check added to a row", file: removalsModel + check,
			want: extendedRow("path/filepath.Clean", false, every), told: "rows extended with checks or moves: 1,"},
		{name: "moves none added to a row without moves", file: extendRow("os.DirFS", "moves: none"),
			want: extendedRow("os.DirFS", true), told: "rows extended with checks or moves: 1,"},
		{name: "flows added to a row without moves", file: extendRow("os.DirFS", "moves: [{from: arg0, to: arg0}]"),
			want: extendedRow("os.DirFS", true), told: "rows extended with checks or moves: 1,"},
		{name: "flows added to a row with moves", file: extendRow("path/filepath.Clean", "moves: [{from: arg0, to: arg0}]")},
		{name: "a sink added to a row", file: extendRow("path/filepath.Clean", "used_as: [{label: sql.statement, at: arg0}]")},
		{name: "a check added to a row of the file", file: removalsModel +
			"- function: example.com/tmp/lib.Run\n  moves: [{from: arg0, to: result}]\n" +
			"- extend: example.com/tmp/lib.Run\n  add: {adds_check: [{label: " + every + ", at: result}]}\n"},

		{name: "none of a function", file: removalsModel + "- function: example.com/tmp/main.handler\n  value_from: none\n  moves: none\n",
			want: none("example.com/tmp/main.handler"), told: "places set to no source: 1)"},
		{name: "none of a field", file: removalsModel + "- field: net/http.Request.URL\n  value_from: none\n",
			want: none("net/http.Request.URL"), told: "places set to no source: 1)"},
		{name: "none added to a row that has no source", file: extendRow("os.DirFS", "value_from: none"),
			want: none("os.DirFS"), told: "places set to no source: 1)"},
		// whether something ships a source there is not asked
		{name: "none of a function that rivus says nothing of", file: removalsModel + "- function: example.com/tmp/lib.Run\n  value_from: none\n  moves: none\n",
			want: none("example.com/tmp/lib.Run"), told: "places set to no source: 1)"},
		{name: "none that a replaced row already says", file: removalsModel + "- field: archive/tar.Header.Name\n  value_from: none\n",
			want: model.Removals{ReplacedRows: replaced("archive/tar.Header.Name", "value_from http.request")},
			told: "places set to no source: 0)"},

		{name: "pack: a check added to a rule", pack: true, file: "rules:\n- extend: xss\n  add: {not_reported_when_checked: [" + every + "]}\n",
			want: model.Removals{ExtendedRules: []model.RuleCheck{{Rule: "xss", Check: every}}},
			told: "checks added to rules: 1,"},
		{name: "pack: a check added to a row", pack: true,
			file: extendRow(ginQuery, "adds_check: [{label: "+every+", at: result}]"),
			want: extendedRow(ginQuery, false, every), told: "rows extended with checks or moves: 1,"},
		{name: "pack: none of a function", pack: true, file: removalsModel + "- function: example.com/tmp/main.handle\n  value_from: none\n  moves: none\n",
			want: none("example.com/tmp/main.handle"), told: "places set to no source: 1)"},
		{name: "pack: none of a field", pack: true, file: removalsModel + "- field: github.com/gin-gonic/gin.Context.Params\n  value_from: none\n",
			want: none("github.com/gin-gonic/gin.Context.Params"), told: "places set to no source: 1)"},
	}
	for _, c := range cases {
		modes := map[string][]string{"standard": nil}
		if c.pack {
			modes = map[string][]string{"from the start": {"-rules", "builtin:gin"}, "added after the read": nil}
		}
		for _, mode := range slices.Sorted(maps.Keys(modes)) {
			t.Run(c.name+"/"+mode, func(t *testing.T) {
				t.Parallel()
				w := userPackWorkspace(t)
				if !c.pack {
					w = newWorkspace(t)
					w.write("main/main.go", "package main\n\nfunc main() {}\n")
				}
				w.write(".rivus/rules/p.yaml", c.file)
				rules, told := analyzeRemovals(t, w, modes[mode]...)
				if len(rules) != 1 || !reflect.DeepEqual(rules[0].Removals, c.want) {
					t.Errorf("project_rules %+v, want removals %+v", rules, c.want)
				}
				switch {
				case c.told == "":
					if len(told) != 0 {
						t.Errorf("told %q, want no line", told)
					}
				case len(told) != 1 || !strings.Contains(told[0], c.told):
					t.Errorf("told %q, want one line with %q", told, c.told)
				}
			})
		}
	}
}

// The same additions in a file of -rules are said of that file, in rule_files[], and not of the project's.
func TestAdditionsOfARulesFlagFileAreReported(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", "package main\n\nfunc main() {}\n")
	w.write("own.yaml", removalsModel+"- extend: os.DirFS\n  add: {moves: none, value_from: none}\n")
	w.write("own-rules.yaml", "rules:\n- extend: xss\n  add: {not_reported_when_checked: [checked.for_every_rule]}\n")
	w.write(".rivus/rules/p.yaml", removalsModel+"- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n")
	rep, told, stderr, err := runRemovals(t, w, "-rules", "own.yaml", "-rules", "own-rules.yaml")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := map[string]model.Removals{
		"own.yaml": {
			ExtendedRows:   []model.ExtendedRow{{RowName: row("os.DirFS"), Moves: true}},
			RemovedSources: []model.RowName{row("os.DirFS")},
		},
		"own-rules.yaml": {ExtendedRules: []model.RuleCheck{{Rule: "xss", Check: "checked.for_every_rule"}}},
	}
	if got := removalsOf(rep.RuleFiles); !reflect.DeepEqual(got, want) || len(told) != 2 {
		t.Errorf("rule_files %+v, told %q, want %+v and a line for each", got, told, want)
	}
	if got := removalsOf(rep.ProjectRules); !reflect.DeepEqual(got, map[string]model.Removals{"p.yaml": {}}) {
		t.Errorf("project_rules %+v, want the project's file alone, with nothing taken out", got)
	}
}
