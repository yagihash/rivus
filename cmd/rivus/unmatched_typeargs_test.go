package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

const typeArgsLib = `package lib

type Box[T any] struct {
	V T
	S string
}

func (b *Box[T]) Load(s string, t T) {}

func F[T any](s string, t T) {}

type Getter[T any] interface{ Get(s string, t T) }

type G[T any] struct{}

func (G[T]) Get(s string, t T) {}

func Take(s string) {}
`

const typeArgsMain = `package main

import (
	"net/http"

	"example.com/tmp/lib"
)

func main() { http.HandleFunc("/", h) }

func use(b *lib.Box[string]) { lib.Take(b.S) }

func h(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue("a")
	(&lib.Box[string]{}).Load(v, "x")
	lib.F[string](v, "x")
	var value lib.Getter[string] = lib.G[string]{}
	value.Get(v, "x")
}
`

// analyzeRows runs analyze with a rule file of the entries, and gives the report and stderr.
func analyzeRows(t *testing.T, w *workspace, entries string) (report.Report, string) {
	t.Helper()
	w.write("rules.yaml", "model: test/generic\nlanguage: go\nentries:\n"+entries)
	var stderr strings.Builder
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", ".")
	cmd.Dir, cmd.Stdin, cmd.Stderr = w.dir, noInput(), &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v\n%s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return rep, stderr.String()
}

func unmatchedNames(rep report.Report) []string {
	var out []string
	for _, u := range rep.Summary.UnmatchedRules {
		out = append(out, fmt.Sprintf("%s %s%s", u.Role, u.Symbol, u.Type))
	}
	slices.Sort(out)
	return out
}

func sinkRow(function string) string {
	return fmt.Sprintf("  - function: %q\n    used_as: [{label: process.program, at: arg0}]\n", function)
}

// A row that writes type arguments either takes effect or is listed in summary.unmatched_rules, with the advice to write
// the name without them.
func TestUnmatchedTypeArgs(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", typeArgsLib)
	w.write("main.go", typeArgsMain)

	const box, f = "(*example.com/tmp/lib.Box", "example.com/tmp/lib.F"
	for _, c := range []struct {
		function string
		findings int
	}{
		{box + ").Load", 1},
		{box + "[T]).Load", 1},
		{f, 1},
		{box + "[string]).Load", 0},
		{f + "[string]", 0},
		{box + "[int]).Load", 0},
		{f + "[int]", 0},
		// an instance of a generic interface is what the call names
		{"(example.com/tmp/lib.Getter[string]).Get", 1},
		// the implementation is held by value, so no call reaches the wrapper that has its type arguments
		{"(example.com/tmp/lib.G[string]).Get", 0},
		{"(example.com/tmp/lib.G[T]).Get", 1},
	} {
		rep, stderr := analyzeRows(t, w, sinkRow(c.function))
		var want []string
		if c.findings == 0 {
			want = []string{"sink " + c.function}
		}
		if got := unmatchedNames(rep); len(rep.Findings) != c.findings || !slices.Equal(got, want) {
			t.Errorf("%s: %d findings, unmatched %q; want %d, %q", c.function, len(rep.Findings), got, c.findings, want)
		}
		if advised := strings.Contains(stderr, "without type arguments: sink "+c.function+" "); advised != (c.findings == 0) {
			t.Errorf("%s: advised = %t: %s", c.function, advised, stderr)
		}
	}

	// every kind of row, and what extend adds to one
	rep, _ := analyzeRows(t, w, sinkRow(f+"[int]")+
		fmt.Sprintf("  - function: %q\n    value_from: [{label: http.request, at: arg0}]\n", f+"[bool]")+
		fmt.Sprintf("  - function: %q\n    adds_check: [{label: url.percent_encoded, at: result}]\n    moves: [{from: arg0, to: result}]\n", f+"[rune]")+
		fmt.Sprintf("  - function: %q\n    moves: none\n", f+"[byte]")+
		fmt.Sprintf("  - extend: %q\n    add: {used_as: [{label: file.path, at: arg1}]}\n", f+"[int]"))
	want := []string{
		"propagator " + f + "[byte]",
		"sanitizer " + f + "[rune]",
		"sink " + f + "[int]",
		"source " + f + "[bool]",
	}
	if got := unmatchedNames(rep); !slices.Equal(got, want) {
		t.Errorf("unmatched = %q, want %q", got, want)
	}

	// a type row takes a parameter of exactly its type, and a field row names the field by the generic type
	take := sinkRow("example.com/tmp/lib.Take")
	for _, c := range []struct {
		row, name string
		met       bool
	}{
		{"type", "*example.com/tmp/lib.Box[string]", true},
		{"type", "*example.com/tmp/lib.Box[int]", false},
		{"type", "*example.com/tmp/lib.Box[T]", false},
		{"field", "example.com/tmp/lib.Box.S", true},
		{"field", "example.com/tmp/lib.Box[string].S", false},
	} {
		as := ""
		if c.row == "type" {
			as = ", as: parameter"
		}
		rep, stderr := analyzeRows(t, w, take+fmt.Sprintf("  - %s: %q\n    value_from: [{label: http.request%s}]\n", c.row, c.name, as))
		var want []string
		if !c.met {
			want = []string{"source " + c.name}
		}
		if got := unmatchedNames(rep); (len(rep.Findings) > 0) != c.met || !slices.Equal(got, want) {
			t.Errorf("%s: %d findings, unmatched %q, want met = %t", c.name, len(rep.Findings), got, c.met)
		}
		if advised := strings.Contains(stderr, "without type arguments: source "); advised == c.met {
			t.Errorf("%s: advised = %t: %s", c.name, advised, stderr)
		}
	}

	// where a call reaches the wrapper of go/ssa, a row of its name takes effect
	for name, call := range map[string]string{
		"held by pointer": "var p lib.Getter[string] = &lib.G[string]{}\n\tp.Get(v, \"x\")",
		"a method value":  "m := lib.G[string]{}.Get\n\tm(v, \"x\")",
	} {
		w := newWorkspace(t)
		w.write("lib/lib.go", typeArgsLib)
		w.write("main.go", strings.Replace(typeArgsMain, "var value lib.Getter[string] = lib.G[string]{}\n\tvalue.Get(v, \"x\")", call, 1))
		rep, _ := analyzeRows(t, w, sinkRow("(example.com/tmp/lib.G[string]).Get"))
		if got := unmatchedNames(rep); len(rep.Findings) != 1 || len(got) != 0 {
			t.Errorf("%s: %d findings, unmatched %q; want 1 and none", name, len(rep.Findings), got)
		}
	}

	// a parameter source needs no call: the wrapper takes it also where nothing reaches it
	for name, use := range map[string]string{
		"held by value":         "var value lib.Getter[string] = lib.G[string]{}\n\tvalue.Get(\"k\", \"x\")",
		"a pointer only stored": "hold = &lib.G[string]{}",
		"a value only stored":   "hold = lib.G[string]{}.Get",
	} {
		w := newWorkspace(t)
		w.write("lib/lib.go", strings.Replace(typeArgsLib, "func (G[T]) Get(s string, t T) {}", "func (G[T]) Get(s string, t T) { Take(s) }", 1))
		main := strings.Replace(typeArgsMain, "var value lib.Getter[string] = lib.G[string]{}\n\tvalue.Get(v, \"x\")", use, 1)
		w.write("main.go", main+"\nvar hold any\n")
		rep, stderr := analyzeRows(t, w, sinkRow("example.com/tmp/lib.Take")+
			"  - function: \"(example.com/tmp/lib.G[string]).Get\"\n    value_from: [{label: http.request, at: arg0, as: parameter}]\n")
		if got := unmatchedNames(rep); len(rep.Findings) != 1 || len(got) != 0 {
			t.Errorf("%s: %d findings, unmatched %q; want 1 and none: %s", name, len(rep.Findings), got, stderr)
		}
		// a `value_from: none` of that name takes no source away, and is listed as that
		rep, stderr = analyzeRows(t, w, "  - function: \"(example.com/tmp/lib.G[string]).Get\"\n    value_from: none\n")
		if un := rep.Summary.UnmatchedRules; len(un) != 1 || !un[0].NoSource {
			t.Errorf("%s: value_from none: unmatched %+v; want the row with no_source: %s", name, un, stderr)
		}
	}

	// cancel of a name that no row has stops the run, so it is not silent either
	for _, entry := range []string{"cancel", "extend"} {
		add := ""
		if entry == "extend" {
			add = "    add: {used_as: [{label: file.path, at: arg0}]}\n"
		}
		w.write("rules.yaml", fmt.Sprintf("model: test/generic\nlanguage: go\nentries:\n  - %s: %q\n    rationale: t\n%s", entry, f+"[string]", add))
		cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", ".")
		cmd.Dir, cmd.Stdin = w.dir, noInput()
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "E-no-"+entry+"-target") {
			t.Errorf("%s: err = %v: %s", entry, err, out)
		}
	}
}
