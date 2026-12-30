package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

func ownModel(name string, entries ...string) string {
	return "model: acme/" + name + "\nlanguage: go\nlibrary: {module: example.com/tmp}\nentries:\n" + strings.Join(entries, "")
}

// removalsOf are the removals of each entry, by the name of its file without the directory.
func removalsOf(files []report.RuleFileSummary) map[string]model.Removals {
	out := map[string]model.Removals{}
	for _, f := range files {
		out[f.File[strings.LastIndex(f.File, "/")+1:]] = f.Removals
	}
	return out
}

// A file of -rules says what it takes out of what rivus ships as a file of the project does, in rule_files[] and with a
// line on stderr only where it takes something out. Two of the user's files cannot write a row for one function,
// wherever they are.
func TestRemovalsByPlaceOfTheRuleFile(t *testing.T) {
	t.Parallel()
	const (
		drops  = "- function: path/filepath.Clean\n  moves: none\n"
		keeps  = "- function: path/filepath.Base\n  moves: [{from: arg0, to: result}]\n"
		cancel = "- cancel: os/exec.Command\n"
		extend = "- extend: path/filepath.Clean\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n"
		own    = "- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n"
	)
	cases := []struct {
		name, entry string
		want        model.Removals
		told        string // "" is no line
		twice       bool   // the same entry in two files is an error
	}{
		{name: "replace and drop", entry: drops, twice: true,
			want: model.Removals{ReplacedRows: replaced("path/filepath.Clean", "moves arg0 -> result")},
			told: "rows cancelled: 0, rules cancelled: 0, rows replaced without all their facts: 1,"},
		{name: "replace and keep", entry: keeps, twice: true, want: model.Removals{ReplacedRows: replaced("path/filepath.Base")}},
		{name: "cancel", entry: cancel,
			want: model.Removals{CancelledRows: []model.RowName{row("os/exec.Command")}},
			told: "rows cancelled: 1,"},
		{name: "extend alone", entry: extend},
		{name: "a function of its own", entry: own, twice: true},
	}
	const (
		given   = "own.yaml"
		project = "p.yaml"
		lineOf  = ": this model or rule file of -rules takes from what rivus ships ("
		lineOfP = ": this project model or rule file takes from what rivus ships ("
	)
	for _, c := range cases {
		for _, place := range []string{"-rules", "project", "both"} {
			t.Run(c.name+"/"+place, func(t *testing.T) {
				t.Parallel()
				w := newWorkspace(t)
				w.write("main/main.go", "package main\n\nfunc main() {}\n")
				var args []string
				inGiven, inProject := place != "project", place != "-rules"
				if inGiven {
					w.write(given, ownModel("given", c.entry))
					args = []string{"-rules", given}
				}
				if inProject {
					w.write(".rivus/rules/"+project, ownModel("project", c.entry))
				}
				rep, told, stderr, err := runRemovals(t, w, args...)
				if c.twice && place == "both" {
					// the message of an error does not quote a file of the project
					if err == nil || !strings.Contains(stderr, "the project model or rule file is not valid") {
						t.Errorf("err %v, want the file of the project refused:\n%s", err, stderr)
					}
					return
				}
				if err != nil {
					t.Fatalf("%v\n%s", err, stderr)
				}
				wantGiven, wantProject, wantLines := map[string]model.Removals{}, map[string]model.Removals{}, []string{}
				if inProject {
					wantProject[project] = c.want
					if c.told != "" {
						wantLines = append(wantLines, project+lineOfP+c.told)
					}
				}
				if inGiven {
					wantGiven[given] = c.want
					if c.told != "" {
						wantLines = append(wantLines, given+lineOf+c.told)
					}
				}
				if got := removalsOf(rep.RuleFiles); !reflect.DeepEqual(got, wantGiven) {
					t.Errorf("rule_files %+v, want %+v", got, wantGiven)
				}
				if got := removalsOf(rep.ProjectRules); !reflect.DeepEqual(got, wantProject) {
					t.Errorf("project_rules %+v, want %+v", got, wantProject)
				}
				if len(told) != len(wantLines) {
					t.Fatalf("told %q, want %q", told, wantLines)
				}
				for i, want := range wantLines {
					if !strings.Contains(told[i], want) {
						t.Errorf("told %q, want %q", told[i], want)
					}
				}
			})
		}
	}
}

// Of two files of -rules, a row for one function is refused in both. Where one cancels and the other writes a row, the
// one that cancels is named, whichever is given first.
func TestRemovalsOfTwoGivenFiles(t *testing.T) {
	t.Parallel()
	const function = "- function: os/exec.Command\n  moves: none\n"
	w := newWorkspace(t)
	w.write("main/main.go", "package main\n\nfunc main() {}\n")
	w.write("cancel.yaml", ownModel("cancel", "- cancel: os/exec.Command\n"))
	w.write("row.yaml", ownModel("row", function))
	w.write("other.yaml", ownModel("other", function))

	if _, _, stderr, err := runRemovals(t, w, "-rules", "row.yaml", "-rules", "other.yaml"); err == nil || !strings.Contains(stderr, "E-duplicate-row") {
		t.Errorf("err %v, want E-duplicate-row:\n%s", err, stderr)
	}
	for _, order := range [][]string{{"-rules", "cancel.yaml", "-rules", "row.yaml"}, {"-rules", "row.yaml", "-rules", "cancel.yaml"}} {
		rep, told, stderr, err := runRemovals(t, w, order...)
		if err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		want := map[string]model.Removals{"cancel.yaml": {CancelledRows: []model.RowName{row("os/exec.Command")}}, "row.yaml": {}}
		if got := removalsOf(rep.RuleFiles); !reflect.DeepEqual(got, want) {
			t.Errorf("%v: rule_files %+v, want %+v", order, got, want)
		}
		if len(told) != 1 || !strings.Contains(told[0], "cancel.yaml: this model or rule file of -rules") {
			t.Errorf("%v: told %q, want the line of cancel.yaml alone", order, told)
		}
	}
}

// A pack that comes in after the code is read counts for a file of -rules too, and -no-project-rules does not
// silence it. A pack named by -rules is not a rule file.
func TestRemovalsOfAGivenFileFromAPack(t *testing.T) {
	t.Parallel()
	w := userPackWorkspace(t)
	w.write("own.yaml", ownModel("own", "- cancel: "+removalsString+"\n"))
	want := map[string]model.Removals{"own.yaml": {CancelledRows: []model.RowName{row(removalsString)}}}
	for _, args := range [][]string{nil, {"-rules", "builtin:gin"}} {
		rep, told, stderr, err := runRemovals(t, w, append(args, "-no-project-rules", "-rules", "own.yaml")...)
		if err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		if got := removalsOf(rep.RuleFiles); !reflect.DeepEqual(got, want) || len(told) != 1 {
			t.Errorf("%v: rule_files %+v, told %q, want %+v and one line", args, got, told, want)
		}
	}
}
