package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// implMethods are the four methods of an implementation, each with a body that says the opposite of its row: nothing
// comes out of Read and Pass, Run does nothing, and Clean hands its argument on.
const implMethods = `
func (%[1]s) Read() string          { return "" }
func (%[1]s) Run(s string)          {}
func (%[1]s) Pass(s string) string  { return "" }
func (%[1]s) Clean(s string) string { return s }
`

// implCalls are the calls of one implementation, p: what a row of each kind says of a method of the interface.
const implCalls = `
func source%[1]s(r *http.Request) { %[2]s; exec.Command("sh", "-c", p.Read()) }
func sink%[1]s(r *http.Request)   { %[2]s; p.Run(r.FormValue("sink")) }
func flow%[1]s(r *http.Request)   { %[2]s; exec.Command("sh", "-c", p.Pass(r.FormValue("flow"))) }
func check%[1]s(r *http.Request)  { %[2]s; exec.Command("sh", "-c", p.Clean(r.FormValue("check"))) }
`

const implOldRules = `ruleset: t@1
sources:
  - {symbol: "(example.com/tmp/lib.Svc).Read", match: implementations, labels: [user_input]}
  - {symbol: "(example.com/tmp/lib.Lonely).Read", match: implementations, labels: [user_input]}
sinks:
  - {symbol: "(example.com/tmp/lib.Svc).Run", match: implementations, args: [0], category: test}
  - {symbol: "(example.com/tmp/lib.Lonely).Run", match: implementations, args: [0], category: test}
propagators:
  - {symbol: "(example.com/tmp/lib.Svc).Pass", match: implementations, flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/tmp/lib.Lonely).Pass", match: implementations, flows: [{from: arg0, to: result}]}
sanitizers:
  - {symbol: "(example.com/tmp/lib.Svc).Clean", match: implementations, allow_sanitizer_expansion: true, drops: [user_input], flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/tmp/lib.Lonely).Clean", match: implementations, allow_sanitizer_expansion: true, drops: [user_input], flows: [{from: arg0, to: result}]}
`

const implNewModel = `model: acme/impl
language: go
labels:
  used_as: [{name: acme/sink.test, means: test}]
entries:
`

const implNewRows = `  - function: "(example.com/tmp/lib.%[1]s).Read"
    match: implementations
    value_from: [{label: http.request, at: result}]
  - function: "(example.com/tmp/lib.%[1]s).Run"
    match: implementations
    used_as: [{label: acme/sink.test, at: arg0}]
  - function: "(example.com/tmp/lib.%[1]s).Pass"
    match: implementations
    moves: [{from: arg0, to: result}]
  - function: "(example.com/tmp/lib.%[1]s).Clean"
    match: implementations
    moves: [{from: arg0, to: result}]
    adds_check:
      - label: checked.for_every_rule
        at: result
        only_on_values_from: [http.request, http.request.body, http.request.query, http.request.path, http.request.header, rpc.request.message, rpc.request.metadata, cli.argument, cli.stdin, archive.entry_name, vcs.post_text, vcs.file_content, validation.target]
`

const implNewRule = `rules:
  - rule: test
    pairs:
      - pair: input
        value_from: [{label: "*"}]
        used_as: [{label: acme/sink.test}]
`

// A row with `match: implementations` is also about every method that implements the one it names, as a row of the old
// format with the same key: the same findings with the same IDs, whatever the row says and wherever the implementation
// is. The dependency is a module that a replace points to a directory, which the search for implementations covers.
func TestModelFileMatchImplementations(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/tmp\n\ngo 1.27\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n")
	w.write("dep/go.mod", "module example.com/dep\n\ngo 1.27\n")
	w.write("dep/dep.go", "package dep\n\ntype Remote struct{}\n"+fmt.Sprintf(implMethods, "Remote"))
	w.write("lib/lib.go", `package lib

type Svc interface {
	Read() string
	Run(s string)
	Pass(s string) string
	Clean(s string) string
}

// Lonely has no implementation: its methods have other names than those of Svc in their signatures.
type Lonely interface {
	Read() string
	Run(s string)
	Pass(s string) string
	Clean(s string) string
	alone()
}

type Local struct{}
`+fmt.Sprintf(implMethods, "Local")+`
type Base struct{}
`+fmt.Sprintf(implMethods, "Base")+`
type Embeds struct{ Base }
`)
	main := `package main

import (
	"net/http"
	"os/exec"

	"example.com/dep"
	"example.com/tmp/lib"
)
`
	impls := map[string]string{
		"Project":    "var p lib.Local",
		"Dependency": "var p dep.Remote",
		"Embedded":   "var p lib.Embeds",
		"None":       "var p lib.Lonely",
	}
	for _, name := range []string{"Project", "Dependency", "Embedded", "None"} {
		main += fmt.Sprintf(implCalls, name, impls[name])
	}
	w.write("main/main.go", main+"\nfunc main() {}\n")
	w.write("old.yaml", implOldRules)
	w.write("model.yaml", implNewModel+fmt.Sprintf(implNewRows, "Svc")+fmt.Sprintf(implNewRows, "Lonely"))
	w.write("rule.yaml", implNewRule)

	analyze := func(rules ...string) (found []string, ids []string) {
		args := []string{"analyze"}
		for _, r := range rules {
			args = append(args, "-rules", r)
		}
		var rep report.Report
		if err := json.Unmarshal(w.run(append(args, "./main")...), &rep); err != nil {
			t.Fatal(err)
		}
		for _, f := range rep.Findings {
			found = append(found, f.Category+" "+f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:])
			ids = append(ids, f.ID)
		}
		slices.Sort(found)
		slices.Sort(ids)
		return found, ids
	}
	old, oldIDs := analyze("old.yaml")
	got, gotIDs := analyze("model.yaml", "rule.yaml")
	// through the interface, the row is about the call itself (None); a call of an implementation needs the key
	var want []string
	for _, impl := range []string{"Dependency", "Embedded", "None", "Project"} {
		want = append(want, "command_injection flow"+impl, "command_injection source"+impl, "test sink"+impl)
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("new format: %q, want %q", got, want)
	}
	if !slices.Equal(got, old) || !slices.Equal(gotIDs, oldIDs) {
		t.Errorf("new format: %q %q\nold format: %q %q", got, gotIDs, old, oldIDs)
	}
	w.write("model.yaml", strings.ReplaceAll(implNewModel+fmt.Sprintf(implNewRows, "Svc")+fmt.Sprintf(implNewRows, "Lonely"), "    match: implementations\n", ""))
	without, _ := analyze("model.yaml", "rule.yaml")
	// without the key the rows are about the interface only: the bodies of the implementations are read
	want = []string{"command_injection checkDependency", "command_injection checkEmbedded", "command_injection checkProject",
		"command_injection flowNone", "command_injection sourceNone", "test sinkNone"}
	if !slices.Equal(without, want) {
		t.Errorf("without match: %q, want %q", without, want)
	}
}

// A row of an implementation itself wins over the row of the interface method that stands for it, and that one over a
// broad row: `value_from: none` takes the place out of the sources whichever of them made it one.
func TestModelFileMatchImplementationsBesideNone(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", `package lib

type I interface {
	H(s string)
	Read() string
}

type T struct{}

func (T) H(s string)   { Sink(s) }
func (T) Read() string { return "" }

type U struct{}

func (U) H(s string)   { Sink(s) }
func (U) Read() string { return "" }

func Sink(s string) {}
`)
	w.write("main/main.go", `package main

import "example.com/tmp/lib"

func ReadT() { var t lib.T; lib.Sink(t.Read()) }
func ReadU() { var u lib.U; lib.Sink(u.Read()) }

func main() {}
`)
	w.write("rule.yaml", implNewRule)
	const head = implNewModel + `  - function: example.com/tmp/lib.Sink
    used_as: [{label: acme/sink.test, at: arg0}]
`
	iface := func(method, sources string) string {
		return fmt.Sprintf("  - function: \"(example.com/tmp/lib.I).%s\"\n    match: implementations\n    value_from: %s\n", method, sources)
	}
	none := func(method string) string {
		return fmt.Sprintf("  - function: \"(example.com/tmp/lib.T).%s\"\n    value_from: none\n", method)
	}
	const param, result = "[{label: http.request, at: arg0, as: parameter}]", "[{label: http.request, at: result}]"
	const typeRow = "  - type: string\n    value_from: [{label: http.request, as: parameter}]\n"
	found := func(rows string) []string {
		w.write("model.yaml", head+rows)
		var rep report.Report
		if err := json.Unmarshal(w.run("analyze", "-rules", "model.yaml", "-rules", "rule.yaml", "./..."), &rep); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range rep.Findings {
			out = append(out, strings.ReplaceAll(f.Sink.Func, "example.com/tmp/", ""))
		}
		slices.Sort(out)
		return out
	}
	for _, c := range []struct {
		name, rows string
		want       []string
	}{
		{"a parameter", iface("H", param), []string{"(lib.T).H", "(lib.U).H"}},
		{"a parameter, none of one", iface("H", param) + none("H"), []string{"(lib.U).H"}},
		{"a result", iface("Read", result), []string{"main.ReadT", "main.ReadU"}},
		{"a result, none of one", iface("Read", result) + none("Read"), []string{"main.ReadU"}},
		{"a type row", typeRow, []string{"(lib.T).H", "(lib.U).H"}},
		{"none of the interface method, a type row", iface("H", "none") + typeRow, nil},
	} {
		if got := found(c.rows); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
