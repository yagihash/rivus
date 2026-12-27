package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// What an `extend` of the user's adds as a source, a sink or a check is in summary.unmatched_rules when the program does
// not have the name, as a row of `function:` is; the bundled rows that it extends are not.
func TestUnmatchedExtends(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/ue\n\ngo 1.26\n")
	w.write("main.go", `package main

import (
	"net/url"
	"strings"
)

func left(s string) string { return strings.TrimSpace(s) }

func use(u *url.URL) string { return strings.ToUpper(left(u.Path)) }

func main() { println(use(nil)) }
`)
	const head = "language: go\nentries:\n"
	// the three targets: called, not called, and called only in a body that is left out
	file := func(model, add string) string {
		out := "model: test/" + model + "\n" + head
		for _, target := range []string{"strings.ToUpper", "strings.ToLower", "strings.TrimSpace"} {
			out += "- extend: " + target + "\n  add: " + add + "\n"
		}
		return out
	}
	w.write("source.yaml", file("source", "{value_from: [{label: http.request, at: result}]}"))
	w.write("sink.yaml", file("sink", "{used_as: [{label: file.path, at: arg0}]}"))
	w.write("check.yaml", file("check", "{adds_check: [{label: url.percent_encoded, at: result}]}"))
	w.write("replace.yaml", "model: test/replace\n"+head+"- function: example.com/ue.left\n  moves: none\n"+
		"bodies:\n  reason: the row stands for the body\n  replaced_by_rows: [{function: example.com/ue.left}]\n")
	// a library that the program does not use: its pack is not loaded, and the name is not in the program. A row of the
	// user's own that another file extends is listed for each; one with `match: implementations` is listed when the program has no implementation (here no such interface), not what extends it
	w.write("other.yaml", "model: test/other\n"+head+
		"- extend: (*github.com/gin-gonic/gin.Context).Query\n  add: {used_as: [{label: file.path, at: arg0}]}\n"+
		"- extend: example.com/ue.gone\n  add: {used_as: [{label: file.path, at: arg0}]}\n"+
		"- extend: (example.com/ue.I).M\n  add: {used_as: [{label: file.path, at: arg1}]}\n")
	w.write("own.yaml", "model: test/own\n"+head+"- function: example.com/ue.gone\n  moves: none\n  used_as: [{label: file.path, at: arg0}]\n"+
		"- function: (example.com/ue.I).M\n  match: implementations\n  moves: none\n  used_as: [{label: file.path, at: arg0}]\n")
	var args []string
	for _, f := range []string{"source.yaml", "sink.yaml", "check.yaml", "replace.yaml", "other.yaml", "own.yaml"} {
		args = append(args, "-rules", f)
	}
	var rep report.Report
	if err := json.Unmarshal(w.run(append(append([]string{"analyze"}, args...), ".")...), &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		got = append(got, fmt.Sprintf("%s %s %s %s%s %t", u.File, u.Role, u.Kind, u.Symbol, u.Type, u.OnlyInReplacedBodies))
	}
	want := []string{
		"check.yaml sanitizer  strings.ToLower false",
		"check.yaml sanitizer  strings.TrimSpace true",
		"other.yaml sink  (*github.com/gin-gonic/gin.Context).Query false",
		"other.yaml sink  example.com/ue.gone false",
		"own.yaml sink  (example.com/ue.I).M false",
		"own.yaml sink  example.com/ue.gone false",
		"sink.yaml sink  strings.ToLower false",
		"sink.yaml sink  strings.TrimSpace true",
		"source.yaml source call_result strings.ToLower false",
		"source.yaml source call_result strings.TrimSpace true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("unmatched_rules = %q, want %q", got, want)
	}
}
