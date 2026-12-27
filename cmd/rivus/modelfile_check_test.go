package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// The rows of a model file with a check leave the built-in HTML escape as it is: both escapes reach the xss sink with the
// label of the check, since neither says that it makes a value safe for xss.
func TestModelFileCheckBesideBuiltinSanitizers(t *testing.T) {
	t.Parallel()
	const check = `model: a/b
language: go
entries:
- function: example.com/tmp/lib.Escape
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: html.escaped, at: result0}]
`
	w := newWorkspace(t)
	w.write("lib/lib.go", "package lib\n\nfunc Source() string { return \"\" }\nfunc SinkHTML(s string) {}\nfunc Escape(s string) string { return s }\n")
	w.write("rules.yaml", "model: test/check\nlanguage: go\nentries:\n  - function: example.com/tmp/lib.Source\n    value_from: [{label: http.request, at: result}]\n  - function: example.com/tmp/lib.SinkHTML\n    used_as: [{label: html.response_body, at: args}]\n")
	w.write("check.yaml", check)
	w.write("main/main.go", `package main

import (
	"html"

	"example.com/tmp/lib"
)

func Plain()   { lib.SinkHTML(lib.Source()) }
func Builtin() { lib.SinkHTML(html.EscapeString(lib.Source())) }
func Model()   { lib.SinkHTML(lib.Escape(lib.Source())) }

func main() {}
`)
	findings := func(args ...string) map[string]*taint.Finding {
		var rep report.Report
		out := w.run(append(append([]string{"analyze", "-rules", "rules.yaml"}, args...), "./main")...)
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		got := map[string]*taint.Finding{}
		for _, f := range rep.Findings {
			got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = f
		}
		return got
	}
	alone, mixed := findings(), findings("-rules", "check.yaml")

	labels := func(got map[string]*taint.Finding) map[string]string {
		m := map[string]string{}
		for fn, f := range got {
			m[fn] = f.Category + " " + strings.Join(f.Labels, ",")
		}
		return m
	}
	// without the rows, the body of Escape hands the value on as it is
	want := map[string]string{"Plain": "xss user_input", "Builtin": "xss html_escaped", "Model": "xss user_input"}
	if got := labels(alone); !reflect.DeepEqual(got, want) {
		t.Errorf("built-in rules alone: %v, want %v", got, want)
	}
	want["Model"] = "xss html_escaped"
	if got := labels(mixed); !reflect.DeepEqual(got, want) {
		t.Errorf("with the rows of the model file: %v, want %v", got, want)
	}
	if !reflect.DeepEqual(mixed["Builtin"], alone["Builtin"]) {
		t.Errorf("the rows changed the finding of html.EscapeString:\n%+v\nwas\n%+v", mixed["Builtin"], alone["Builtin"])
	}
}
