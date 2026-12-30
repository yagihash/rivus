package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

const checkedSrc = `package main

import (
	"os"
	"os/exec"
)

func sha() string     { return os.Getenv("SHA") }
func nonce() string   { return os.Getenv("NONCE") }
func title() string   { return os.Getenv("TITLE") }
func never() string   { return "" }
func two() string     { return os.Getenv("TWO") }
func both() string    { return os.Getenv("BOTH") }
func hex(s string) string { return s }

func run(s string) { exec.Command(s).Run() }

// checked at the source: not reported.
func a() { exec.Command(sha()).Run() }

// through another function: not reported.
func b() { run(sha()) }

// checked for every rule: not reported.
func c() { exec.Command(nonce()).Run() }

// stopped by a function's check, not by the source's.
func d() { exec.Command(hex(title())).Run() }

// reported.
func e() { exec.Command(title()).Run() }

// checked at the source and by a function too: the function alone stops it.
func f() { exec.Command(hex(sha())).Run() }

// one label is checked and another is not: reported.
func g() { exec.Command(two()).Run() }

func main() { a(); b(); c(); d(); e(); f(); g(); _ = never() }
`

const checkedModel = `model: test/checked
language: go
labels:
  checks:
    - {name: test/check.sha, means: "hexadecimal of a fixed length"}
    - {name: test/check.func, means: "hexadecimal made by a function"}
entries:
  - function: checked.sha
    moves: none
    value_from:
      - label: cli.argument
        at: result
        already_checked:
          - {label: test/check.sha, guaranteed_by: "the platform computes it"}
  - function: checked.nonce
    moves: none
    value_from:
      - label: cli.argument
        at: result
        already_checked:
          - {label: checked.for_every_rule, guaranteed_by: "made by rivus"}
  - function: checked.title
    moves: none
    value_from: [{label: cli.argument, at: result}]
  - function: checked.never
    moves: none
    value_from:
      - label: cli.argument
        at: result
      - label: cli.argument
        at: result
        already_checked:
          - {label: test/check.sha, guaranteed_by: "outvoted"}
  - function: checked.absent
    moves: none
    value_from:
      - label: cli.argument
        at: result
        already_checked:
          - {label: test/check.sha, guaranteed_by: "no such function"}
  - function: checked.two
    moves: none
    value_from:
      - label: cli.argument
        at: result
        already_checked:
          - {label: test/check.sha, guaranteed_by: "half"}
      - {label: file.content, at: result}
  - function: checked.hex
    moves: [{from: arg0, to: result}]
    adds_check: [{label: test/check.func, at: result}]
`

const checkedRules = `rules:
  - extend: command_injection
    add:
      not_reported_when_checked: [test/check.sha, test/check.func]
`

// checkedRun analyses the case with the model and gives the report, its JSON and what went to stderr.
func checkedRun(t *testing.T, model string, args ...string) (report.Report, string, string) {
	t.Helper()
	dir := writeFiles(t, map[string]string{"go.mod": "module checked\n\ngo 1.27\n", "main.go": checkedSrc, "m.yaml": model, "r.yaml": checkedRules})
	cmd := exec.Command(binary, append(append([]string{"analyze", "-rules", "m.yaml", "-rules", "r.yaml"}, args...), ".")...)
	var stderr strings.Builder
	cmd.Stdin, cmd.Dir, cmd.Stderr = noInput(), dir, &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	return rep, string(out), stderr.String()
}

// modelLine is the line of the model that has the text.
func modelLine(t *testing.T, text string) int {
	t.Helper()
	i := strings.Index(checkedModel, text)
	if i < 0 {
		t.Fatalf("the model has no %q", text)
	}
	return 1 + strings.Count(checkedModel[:i], "\n")
}

func checkedFindings(rep report.Report) []string {
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Source.Symbol+" "+f.Sink.Func)
	}
	slices.Sort(out)
	return out
}

func checkedFlows(rep report.Report) []string {
	var out []string
	for _, f := range rep.AlreadyChecked {
		row := f.Source.Func + " " + f.Sink.Func + " " + f.Category
		for _, c := range f.Checks {
			row += fmt.Sprintf(" [%s|%s|%s:%d]", c.Label, c.GuaranteedBy, c.File, c.Line)
		}
		out = append(out, row)
	}
	slices.Sort(out)
	return out
}

// The flows that are not reported because their source says the value is checked from the start are listed and
// counted by check, apart from those that a function's check stops (checked.d, checked.f).
func TestAlreadyCheckedIsReported(t *testing.T) {
	t.Parallel()
	rep, out, stderr := checkedRun(t, checkedModel)
	if got, want := checkedFindings(rep), []string{"checked.title checked.e", "checked.two checked.g"}; !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	sha := fmt.Sprintf(" command_injection [test/check.sha|the platform computes it|m.yaml:%d]", modelLine(t, "{label: test/check.sha, guaranteed_by: \"the platform"))
	every := fmt.Sprintf(" command_injection [checked.for_every_rule|made by rivus|m.yaml:%d]", modelLine(t, "{label: checked.for_every_rule"))
	want := []string{"checked.a checked.a" + sha, "checked.b checked.run" + sha, "checked.c checked.c" + every}
	if got := checkedFlows(rep); !slices.Equal(got, want) {
		t.Errorf("already_checked:\n got %q\nwant %q", got, want)
	}
	for _, f := range rep.AlreadyChecked {
		if f.Source.Position.Line == 0 || f.Sink.Position.Line == 0 || f.Sink.Snippet == "" {
			t.Errorf("a flow with no place: %+v", f)
		}
	}
	if got, want := rep.Summary.AlreadyChecked, []report.CheckedCount{{Label: "checked.for_every_rule", Flows: 1}, {Label: "test/check.sha", Flows: 2}}; !slices.Equal(got, want) {
		t.Errorf("summary.already_checked %v, want %v", got, want)
	}
	// an item of a row that met nothing is said once, by the row; one that another item outvotes is said by itself
	var unused []string
	for _, u := range rep.Summary.UnmatchedRules {
		if u.Role == "source" {
			unused = append(unused, fmt.Sprintf("%s|%s|%s:%d", u.Symbol, u.AlreadyChecked, u.File, u.Line))
		}
	}
	want = []string{"checked.absent||m.yaml:0", fmt.Sprintf("checked.never|test/check.sha|m.yaml:%d", modelLine(t, "{label: test/check.sha, guaranteed_by: \"outvoted"))}
	if !slices.Equal(unused, want) {
		t.Errorf("unmatched sources %q, want %q", unused, want)
	}
	if !strings.Contains(stderr, "1 already_checked item(s) of your model or rule files") {
		t.Errorf("stderr does not say the item that checked nothing: %s", stderr)
	}
	// nothing of the value that stands for the unchecked one is in the output
	if strings.Contains(out, "unchecked:") {
		t.Errorf("an origin of an unchecked value is in the output")
	}
}

func TestAlreadyCheckedReportNarrowed(t *testing.T) {
	t.Parallel()
	rep, _, _ := checkedRun(t, checkedModel, "-detail", "summary")
	if len(rep.AlreadyChecked) != 3 || rep.AlreadyChecked[0].Sink.Snippet != "" || rep.AlreadyChecked[0].Source.Snippet != "" {
		t.Errorf("-detail summary: want the flows without snippets, got %+v", rep.AlreadyChecked)
	}
	rep, _, _ = checkedRun(t, checkedModel, "-skip-categories", "command_injection")
	if len(rep.AlreadyChecked) != 0 || len(rep.Summary.AlreadyChecked) != 0 {
		t.Errorf("-skip-categories: the flows of the category are left, %+v", rep.Summary.AlreadyChecked)
	}
}

// With no already_checked the output has nothing of it, and the flows it took away are findings.
func TestNoAlreadyCheckedNothingSaid(t *testing.T) {
	t.Parallel()
	plain := regexp.MustCompile(`\n        already_checked:\n          - \{[^\n]*\}`).ReplaceAllString(checkedModel, "")
	rep, out, _ := checkedRun(t, plain)
	want := []string{"checked.nonce checked.c", "checked.sha checked.a", "checked.sha checked.run", "checked.title checked.e", "checked.two checked.g"}
	if got := checkedFindings(rep); !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	if strings.Contains(out, "already_checked") {
		t.Errorf("the output says already_checked although no model file does")
	}
}
