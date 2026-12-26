package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A caveat of a model file is one check row for the result of its function. Two things follow that a user can see, and
// neither changes a finding or its id: the JSEscaper of the template packages is a sanitizer of its path (the label, the
// description of the step and its role), and a value that enters json.MarshalIndent as the prefix or the indent carries
// the note about where the escaping is not enough, as the encoded value does.
func TestBuiltinCaveatRows(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", `package lib

func Source() string  { return "" }
func SinkHTML(s string) {}
`)
	w.write("rules.yaml", `
sources:
  - symbol: example.com/tmp/lib.Source
    labels: [user_input]
sinks:
  - symbol: example.com/tmp/lib.SinkHTML
    category: xss
`)
	w.write("main/main.go", `package main

import (
	"encoding/json"
	htmltemplate "html/template"
	texttemplate "text/template"

	"example.com/tmp/lib"
)

func HTMLJSEscaper() { lib.SinkHTML(htmltemplate.JSEscaper(lib.Source())) }

func TextJSEscaper() { lib.SinkHTML(texttemplate.JSEscaper(lib.Source())) }

func Prefix() {
	b, _ := json.MarshalIndent("x", lib.Source(), " ")
	lib.SinkHTML(string(b))
}

func Indent() {
	b, _ := json.MarshalIndent("x", "", lib.Source())
	lib.SinkHTML(string(b))
}

func main() {
	HTMLJSEscaper()
	TextJSEscaper()
	Prefix()
	Indent()
}
`)
	var rep struct {
		Findings []struct {
			ID     string                `json:"id"`
			Sink   struct{ Func string } `json:"sink"`
			Labels []string              `json:"labels"`
			Paths  []struct {
				Steps []struct {
					Desc  string          `json:"desc"`
					Model *taint.ModelRef `json:"model"`
				} `json:"steps"`
			} `json:"paths"`
			Uncertainties []struct{ Kind string } `json:"uncertainties"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "./..."), &rep); err != nil {
		t.Fatal(err)
	}
	type seen struct{ id, label, step, role, origin string }
	got := map[string]seen{}
	for _, f := range rep.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		s := seen{id: f.ID, label: strings.Join(f.Labels, ",")}
		for _, step := range f.Paths[0].Steps {
			if step.Model != nil && step.Model.Role != "source" && step.Model.Role != "sink" {
				s.step, s.role, s.origin = step.Desc, step.Model.Role, step.Model.Origin
			}
		}
		got[fn] = s
		noted := false
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == "context_dependent_sanitizer"
		}
		if !noted {
			t.Errorf("%s: no context_dependent_sanitizer note: %v", fn, f.Uncertainties)
		}
	}
	want := map[string]seen{
		"HTMLJSEscaper": {"f1:4561574bba55cda1e83a", "js_escaped", "sanitized by html/template.JSEscaper", "sanitizer", "builtin"},
		"TextJSEscaper": {"f1:40610a62dbca0c222cf9", "js_escaped", "sanitized by text/template.JSEscaper", "sanitizer", "builtin"},
		"Prefix":        {"f1:6942f42dd67f63e1ee9c", "json_escaped", "sanitized by encoding/json.MarshalIndent", "sanitizer", "builtin"},
		"Indent":        {"f1:10bdba21392439af8a21", "json_escaped", "sanitized by encoding/json.MarshalIndent", "sanitizer", "builtin"},
	}
	if len(got) != len(want) || len(rep.Findings) != len(want) {
		t.Errorf("%d findings %v, want %v", len(rep.Findings), got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %+v, want %+v", k, got[k], v)
		}
	}
}
