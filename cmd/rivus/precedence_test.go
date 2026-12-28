package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// precedenceRun is a program and the files of a row of the table of which file wins.
type precedenceRun struct {
	files   map[string]string // the analysed directory is app/
	args    []string
	targets []string // the functions that the row is about
}

const (
	precedenceMod  = "module example.com/app\n\ngo 1.27\n"
	precedenceHead = "model: t/m\nlanguage: go\n"
	precedenceLib  = "package lib\n\nfunc Source() string { return \"\" }\nfunc Sink(s string) {}\n"
	precedenceMain = "package main\n\nimport \"example.com/app/lib\"\n\nfunc main() { lib.Sink(lib.Source()) }\n"
	libRows        = "entries:\n- function: example.com/app/lib.Source\n  value_from: [{label: http.request, at: result}]\n" +
		"- function: example.com/app/lib.Sink\n  used_as: [{label: sql.statement, at: arg0}]\n"
)

// run analyses app/ with the files of the run and more arguments, and returns the report and standard error.
func (p precedenceRun) run(t *testing.T, args ...string) (report.Report, string) {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, p.files)
	cmd := exec.Command(binary, slices.Concat([]string{"analyze"}, p.args, args, []string{"./..."})...)
	cmd.Dir = filepath.Join(root, "app")
	var stderr bytes.Buffer
	cmd.Stdin, cmd.Stderr = noInput(), &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return rep, stderr.String()
}

// dependencyRun is a program that hands a source of the dependency example.com/dep through fn of it to a sink of it.
func dependencyRun(dep, fn, rows string, args ...string) precedenceRun {
	return precedenceRun{files: map[string]string{
		"app/go.mod":  precedenceMod + "\nrequire example.com/dep v1.0.0\n\nreplace example.com/dep => ../dep\n",
		"app/main.go": "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Sink(dep." + fn + "(dep.Source())) }\n",
		"dep/go.mod":  "module example.com/dep\n\ngo 1.21\n",
		"dep/dep.go":  "package dep\n\nfunc Source() string { return \"\" }\nfunc Sink(s string) {}\n" + dep,
		"dep/x.s":     "",
		"m.yaml": precedenceHead + rows + "- function: example.com/dep.Source\n  value_from: [{label: http.request, at: result}]\n" +
			"- function: example.com/dep.Sink\n  used_as: [{label: sql.statement, at: arg0}]\n",
	}, args: append([]string{"-rules", "../m.yaml"}, args...), targets: []string{"example.com/dep." + fn}}
}

// ginRun is a program that hands what gin reads of a request to a command, with that version of gin vendored.
func ginRun(version string) precedenceRun {
	return precedenceRun{files: map[string]string{
		"app/go.mod":             precedenceMod + "\nrequire github.com/gin-gonic/gin " + version + "\n",
		"app/main.go":            "package main\n\nimport (\n\t\"os/exec\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc h(c *gin.Context) { exec.Command(c.Query(\"a\")) }\n\nfunc main() { h(nil) }\n",
		"app/vendor/modules.txt": "# github.com/gin-gonic/gin " + version + "\n## explicit; go 1.21\ngithub.com/gin-gonic/gin\n",
		"app/vendor/github.com/gin-gonic/gin/gin.go": "package gin\n\ntype Context struct{}\n\nfunc (c *Context) Query(k string) string { return \"\" }\n",
	}}
}

// overrideRun is a row of yours, in a file that either the analysed directory brings or -rules gives, for a bundled one.
func overrideRun(function, row string) precedenceRun {
	return precedenceRun{files: map[string]string{
		"app/go.mod":     precedenceMod,
		"app/lib/lib.go": precedenceLib,
		"app/main.go":    "package main\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/lib\"\n)\n\nfunc h(r *http.Request) { lib.Sink(r.FormValue(lib.Source())) }\n\nfunc main() { h(nil) }\n",
		"own.yaml":       precedenceHead + "entries:\n- function: " + function + "\n" + row,
		"lib.yaml":       precedenceHead + libRows,
	}, args: []string{"-rules", "../lib.yaml"}, targets: []string{function}}
}

var precedenceRuns = map[string]precedenceRun{
	"cli-override-row":  overrideRun("(*net/http.Request).FormValue", "  used_as: [{label: sql.statement, at: arg0}]\n"),
	"cli-override-none": overrideRun("(*database/sql.Rows).Scan", "  value_from: none\n"),
	"cli-extend-unloaded": {files: map[string]string{
		"app/go.mod":  precedenceMod,
		"app/main.go": "package main\n\nfunc main() {}\n",
		"m.yaml":      precedenceHead + "entries:\n- extend: (*github.com/gin-gonic/gin.Context).Query\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n",
	}, args: []string{"-rules", "../m.yaml"}, targets: []string{"(*github.com/gin-gonic/gin.Context).Query"}},
	"cli-version-out": ginRun("v1.0.0"),
	// Drop hands nothing on, so a finding shows that its body was not read
	"cli-row-missing": dependencyRun("func Drop(s string) string { return \"\" }\n", "Drop",
		"library: {module: example.com/dep}\nbodies: {default: replaced_by_rows}\nentries:\n"),
	"cli-unreadable": dependencyRun("func Ext(s string) string\n", "Ext", "entries:\n"),
	"cli-unused": {files: map[string]string{
		"app/go.mod":     precedenceMod,
		"app/lib/lib.go": precedenceLib,
		"app/main.go":    precedenceMain,
		"m.yaml":         precedenceHead + libRows + "- function: example.com/app/lib.Missing\n  used_as: [{label: sql.statement, at: arg0}]\n",
		"r.yaml": "rules:\n- rule: mine\n  pairs: [{pair: p, value_from: {any_except: [file.content]}, " +
			"used_as: [{function: example.com/app/lib.Gone, at: arg0}]}]\n",
	}, args: []string{"-rules", "../m.yaml", "-rules", "../r.yaml"}, targets: []string{"example.com/app/lib.Missing", "example.com/app/lib.Gone"}},
	"cli-two-rules": {files: map[string]string{
		"app/go.mod":     precedenceMod,
		"app/lib/lib.go": precedenceLib,
		"app/main.go":    precedenceMain,
		"m.yaml":         precedenceHead + "entries:\n- function: example.com/app/lib.Source\n  value_from: [{label: http.request, at: result}]\n",
		"r.yaml":         "rules:\n" + twoRule("one") + twoRule("two"),
	}, args: []string{"-rules", "../m.yaml", "-rules", "../r.yaml"}},
}

func twoRule(id string) string {
	return "- rule: " + id + "\n  pairs: [{pair: p, value_from: {any_except: [file.content]}, used_as: [{function: example.com/app/lib.Sink, at: arg0}]}]\n"
}

// TestPrecedenceTable checks the rows of the table of which file wins that only the program shows.
func TestPrecedenceTable(t *testing.T) {
	t.Parallel()
	doc, err := os.ReadFile(filepath.Join(skillDir, "references", "precedence.md"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\| (P[0-9]+) \|[^|]*\| ([^|]+) \| (cli-[a-z-]+) \|$`).FindAllStringSubmatch(string(doc), -1) {
		id, outcome, name := m[1], m[2], m[3]
		seen[name] = true
		p, ok := precedenceRuns[name]
		if !ok {
			t.Errorf("%s (%s) has no test", id, name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkPrecedenceRun(t, outcome, p)
		})
	}
	for name := range precedenceRuns {
		if !seen[name] {
			t.Errorf("the run %q is not in the table", name)
		}
	}
}

func checkPrecedenceRun(t *testing.T, outcome string, p precedenceRun) {
	// passes checks the one flow through the function of the row, and the note that it has no model
	passes := func(rep report.Report, p precedenceRun) {
		t.Helper()
		noted := slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
			return u.Kind == "unmodeled_library_call" && u.Symbol == p.targets[0]
		})
		if len(rep.Findings) != 1 || !noted {
			t.Errorf("%d findings, noted %v; want the flow and the note of %s", len(rep.Findings), noted, p.targets[0])
		}
	}
	unmatched := func(rep report.Report, stderr string) {
		t.Helper()
		var got []string
		for _, u := range rep.Summary.UnmatchedRules {
			got = append(got, u.Symbol)
		}
		if !slices.Equal(got, p.targets) {
			t.Errorf("unmatched_rules = %q, want %q", got, p.targets)
		}
		for _, name := range p.targets {
			if !strings.Contains(stderr, name) {
				t.Errorf("stderr does not name %s:\n%s", name, stderr)
			}
		}
	}
	switch outcome {
	case "your-row-whole; a file that drops a bundled fact is named on stderr and in `replaced_rows` of `project_rules[]` (`.rivus/rules/`) or `rule_files[]` (`-rules`)":
		const warning = "takes from what rivus ships"
		project := p
		project.files = map[string]string{"app/.rivus/rules/own.yaml": p.files["own.yaml"]}
		for name, data := range p.files {
			project.files[name] = data
		}
		rep, stderr := project.run(t)
		if len(rep.ProjectRules) != 1 || len(rep.ProjectRules[0].ReplacedRows) != 1 ||
			rep.ProjectRules[0].ReplacedRows[0].Name != p.targets[0] || len(rep.ProjectRules[0].ReplacedRows[0].Dropped) == 0 {
			t.Errorf("project_rules = %+v, want the dropped facts of %s", rep.ProjectRules, p.targets[0])
		}
		if !strings.Contains(stderr, warning) {
			t.Errorf("no warning:\n%s", stderr)
		}
		// your row stands alone: a use that it says is a sink
		if strings.HasSuffix(p.targets[0], "FormValue") && !slices.ContainsFunc(rep.Findings, func(f *taint.Finding) bool { return f.Sink.Symbol == p.targets[0] }) {
			t.Error("the use of your row is no sink")
		}
		rep, stderr = p.run(t, "-rules", "../own.yaml")
		i := slices.IndexFunc(rep.RuleFiles, func(f report.RuleFileSummary) bool { return len(f.ReplacedRows) > 0 })
		if len(rep.ProjectRules) != 0 || i < 0 || !strings.HasSuffix(rep.RuleFiles[i].File, "own.yaml") ||
			rep.RuleFiles[i].ReplacedRows[0].Name != p.targets[0] || !strings.Contains(stderr, warning) {
			t.Errorf("project_rules %+v, rule_files %+v, want the dropped facts of %s in rule_files\n%s", rep.ProjectRules, rep.RuleFiles, p.targets[0], stderr)
		}
	case "not applied, and said on stderr; in `summary.unmatched_rules` where it adds a source, or a use whose label a loaded rule takes":
		rep, stderr := p.run(t)
		unmatched(rep, stderr)
		if len(rep.Findings) != 0 {
			t.Errorf("%d findings", len(rep.Findings))
		}
		// a use that no loaded rule takes makes no sink, so only stderr says the row
		noRule := p
		noRule.files = maps.Clone(p.files)
		noRule.files["m.yaml"] = strings.Replace(p.files["m.yaml"], "label: sql.statement", "label: acme/area.unused", 1)
		noRule.files["m.yaml"] = strings.Replace(noRule.files["m.yaml"], "entries:\n", "labels: {used_as: [{name: acme/area.unused, means: m}]}\nentries:\n", 1)
		rep, stderr = noRule.run(t)
		if len(rep.Summary.UnmatchedRules) != 0 {
			t.Errorf("unmatched_rules = %+v for a label that no rule takes", rep.Summary.UnmatchedRules)
		}
		if !strings.Contains(stderr, "are not applied: extend "+p.targets[0]) {
			t.Errorf("stderr does not say the row of a label that no rule takes:\n%s", stderr)
		}
	case "row used; said in `summary.packs.loaded[].outside_verified_versions` and `summary.unverified_versions`; nothing on stderr":
		check := func(p precedenceRun, outside bool) {
			t.Helper()
			rep, stderr := p.run(t)
			if len(rep.Findings) != 1 || rep.Summary.Packs == nil || len(rep.Summary.Packs.Loaded) != 1 {
				t.Fatalf("%d findings, packs %+v", len(rep.Findings), rep.Summary.Packs)
			}
			if got := rep.Summary.Packs.Loaded[0].OutsideVerifiedVersions; got != outside {
				t.Errorf("outside_verified_versions = %v, want %v", got, outside)
			}
			if got := len(rep.Summary.UnverifiedVersions) != 0; got != outside {
				t.Errorf("unverified_versions = %+v", rep.Summary.UnverifiedVersions)
			}
			if strings.Contains(stderr, "gin") {
				t.Errorf("stderr:\n%s", stderr)
			}
		}
		check(p, true)
		check(ginRun("v1.12.0"), false)
	case "body not read; the call is assumed to pass; uncertainty `unmodeled_library_call`; the other rows are used":
		rep, _ := p.run(t)
		passes(rep, p) // the source and the sink are the other rows
	case "assumed to pass; uncertainty `unmodeled_library_call`":
		rep, _ := p.run(t)
		passes(rep, p)
		withBody := dependencyRun("func Ext(s string) string { return \"\" }\n", "Ext", "entries:\n", "-no-deps")
		delete(withBody.files, "dep/x.s")
		rep, _ = withBody.run(t)
		passes(rep, withBody)
	case "listed in `summary.unmatched_rules` and on stderr":
		rep, stderr := p.run(t)
		unmatched(rep, stderr)
	case "one finding; its `categories` lists both rules":
		rep, _ := p.run(t)
		if len(rep.Findings) != 1 || !slices.Equal(rep.Findings[0].Categories, []string{"one", "two"}) {
			t.Errorf("findings = %+v", rep.Findings)
		}
	default:
		t.Fatalf("the test cannot read the outcome %q", outcome)
	}
}
