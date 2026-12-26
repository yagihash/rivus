package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

const (
	removalsModel  = "model: acme/own\nlanguage: go\nlibrary: {module: example.com/tmp}\nentries:\n"
	removalsString = "(*github.com/gin-gonic/gin.Context).String"
)

// analyzeRemovals runs analyze in w and returns what the report says of the project's rule files, and the lines on
// stderr that tell of one that takes something out.
func analyzeRemovals(t *testing.T, w *workspace, args ...string) ([]report.ProjectRules, []string) {
	t.Helper()
	cmd := exec.Command(binary, append(append([]string{"analyze"}, args...), "./main")...)
	cmd.Stdin = noInput()
	cmd.Dir = w.dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	var told []string
	for line := range strings.Lines(errOut.String()) {
		if strings.Contains(line, "takes from what rivus ships") {
			told = append(told, strings.TrimSpace(line))
		}
	}
	return rep.ProjectRules, told
}

func row(name string) model.RowName { return model.RowName{Language: "go", Name: name} }

func replaced(name string, dropped ...string) []model.ReplacedRow {
	return []model.ReplacedRow{{RowName: row(name), Dropped: dropped}}
}

// A file of the analysed project says in the report what it cancels and replaces of what rivus ships, and a line on
// stderr says that it takes something out. The rows of a pack count the same whether the pack is there from the start
// or comes in after the code is read, and a file that only adds gets no line.
func TestProjectRemovalsAreReported(t *testing.T) {
	t.Parallel()
	const stringUses = "  used_as: [{label: html.response_body, at: arg1}, {label: html.response_body, at: arg2}]\n"
	cases := []struct {
		name string
		pack bool // the program uses gin
		file string
		want model.Removals
		told string // "" is no line
	}{
		{name: "cancel a row", file: removalsModel + "- cancel: os/exec.Command\n",
			want: model.Removals{CancelledRows: []model.RowName{row("os/exec.Command")}},
			told: "rows cancelled: 1, rules cancelled: 0, rows replaced without all their facts: 0"},
		{name: "cancel a rule", file: "rules:\n- cancel: command_injection\n",
			want: model.Removals{CancelledRules: []string{"command_injection"}},
			told: "rows cancelled: 0, rules cancelled: 1, rows replaced without all their facts: 0"},
		{name: "replace and drop a fact", file: removalsModel + "- function: path/filepath.Clean\n  moves: none\n",
			want: model.Removals{ReplacedRows: replaced("path/filepath.Clean", "moves arg0 -> result")},
			told: "rows cancelled: 0, rules cancelled: 0, rows replaced without all their facts: 1"},
		{name: "replace and keep every fact", file: removalsModel + "- function: path/filepath.Base\n  moves: [{from: arg0, to: result}]\n",
			want: model.Removals{ReplacedRows: replaced("path/filepath.Base")}},
		{name: "a row of its own", file: removalsModel + "- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n"},

		{name: "pack: cancel a row", pack: true, file: removalsModel + "- cancel: " + removalsString + "\n",
			want: model.Removals{CancelledRows: []model.RowName{row(removalsString)}},
			told: "rows cancelled: 1, rules cancelled: 0, rows replaced without all their facts: 0"},
		{name: "pack: cancel a rule", pack: true, file: "rules:\n- cancel: xss\n",
			want: model.Removals{CancelledRules: []string{"xss"}},
			told: "rows cancelled: 0, rules cancelled: 1, rows replaced without all their facts: 0"},
		{name: "pack: replace and drop facts", pack: true, file: removalsModel + "- function: " + removalsString + "\n  moves: none\n",
			want: model.Removals{ReplacedRows: replaced(removalsString, "used_as html.response_body at arg1", "used_as html.response_body at arg2")},
			told: "rows cancelled: 0, rules cancelled: 0, rows replaced without all their facts: 1"},
		{name: "pack: replace and keep every fact", pack: true, file: removalsModel + "- function: " + removalsString + "\n" + stringUses,
			want: model.Removals{ReplacedRows: replaced(removalsString)}},
		{name: "pack: a row of its own", pack: true, file: removalsModel + "- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n"},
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
				case len(told) != 1 || !strings.Contains(told[0], "p.yaml") || !strings.Contains(told[0], c.told):
					t.Errorf("told %q, want one line with %q", told, c.told)
				}
			})
		}
	}
}

// What a file of -rules takes out is the will of who passes it, and -no-project-rules reads nothing of the project.
func TestRemovalsOfOtherFilesAreNotReported(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", "package main\n\nfunc main() {}\n")
	w.write("own.yaml", removalsModel+"- cancel: os/exec.Command\n")
	w.write(".rivus/rules/p.yaml", "rules:\n- cancel: command_injection\n")
	if rules, told := analyzeRemovals(t, w, "-no-project-rules", "-rules", "own.yaml"); len(rules) != 0 || len(told) != 0 {
		t.Errorf("project_rules %+v, told %q, want neither", rules, told)
	}
	rules, told := analyzeRemovals(t, w, "-rules", "own.yaml")
	want := model.Removals{CancelledRules: []string{"command_injection"}}
	if len(rules) != 1 || !reflect.DeepEqual(rules[0].Removals, want) || len(told) != 1 {
		t.Errorf("project_rules %+v, told %q, want the project's file alone", rules, told)
	}
}

// A file of the new format counts what it can remove as a file of the old one does: the checks, the models that say that
// nothing moves, and the checks that every rule hides on.
func TestProjectRemovalCountsOfTheNewFormat(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", "package main\n\nfunc main() {}\n")
	w.write(".rivus/rules/p.yaml", removalsModel+
		"- function: example.com/tmp/lib.Every\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: checked.for_every_rule, at: result}]\n"+
		"- function: example.com/tmp/lib.HTML\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: html.escaped, at: result}]\n"+
		"- function: example.com/tmp/lib.Quiet\n  moves: none\n")
	rules, told := analyzeRemovals(t, w)
	want := report.ProjectRules{Sanitizers: 2, Propagators: 1, PureModels: 1, DropAll: 1, Unscoped: 1}
	if len(rules) != 1 {
		t.Fatalf("project_rules %+v", rules)
	}
	want.File = rules[0].File
	if !reflect.DeepEqual(rules[0], want) || len(told) != 0 {
		t.Errorf("project_rules %+v, told %q, want %+v and no line", rules[0], told, want)
	}
}
