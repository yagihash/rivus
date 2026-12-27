package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

const modelStopsSanitizeMain = `package main

import "example.com/tmp/lib"

func F() {
	a := lib.Source()
	lib.Sink(lib.Sanitize(a))
	lib.Sink(lib.Sanitize(a))
}
`

// A sanitizer of a rule file that a person wrote removes the only flow: no finding is left, and
// summary.model_stops still says where, how many times and for which labels.
func TestModelStopsShowsASanitizerThatLeftNoFinding(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", modelStopsSanitizeMain)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 0 {
		t.Fatalf("the sanitizer removes the flow: %d findings", len(rep.Findings))
	}
	if len(rep.Suppressions) != 0 {
		t.Errorf("only models decided by an LLM are suppressions: %+v", rep.Suppressions)
	}
	got := rep.Summary.ModelStops
	if len(got) != 1 {
		t.Fatalf("model_stops = %+v", got)
	}
	s := got[0]
	if s.Symbol != "example.com/tmp/lib.Sanitize" || s.Role != "sanitizer" || s.Origin == "" || s.Sites != 2 ||
		!reflect.DeepEqual(s.Labels, []string{"user_input"}) || len(s.Origins) != 1 {
		t.Errorf("model_stops[0] = %+v", s)
	}
}

// A pure model of a rule file that a person wrote removes the flow of the result.
func TestModelStopsShowsAPureModelThatLeftNoFinding(t *testing.T) {
	t.Parallel()
	rep := runCutRows(t, "\nfunc Cut(s, t string) string { return s }\n", `- function: example.com/tmp/lib.Cut
  moves: none
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: example.com/tmp/lib.Cut}]
`, wsCutMain)
	if len(rep.Findings) != 0 {
		t.Fatalf("the model cuts the flow: %d findings", len(rep.Findings))
	}
	got := rep.Summary.ModelStops
	if len(got) != 1 || got[0].Symbol != "example.com/tmp/lib.Cut" || got[0].Role != "propagator" ||
		got[0].Origin != "human" || got[0].Sites != 1 || !reflect.DeepEqual(got[0].Labels, []string{"user_input"}) {
		t.Errorf("model_stops = %+v", got)
	}
}

// Nothing is removed: the field is absent, and the finding stays.
func TestModelStopsAbsentWithoutAStop(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 || len(rep.Summary.ModelStops) != 0 {
		t.Errorf("findings=%d model_stops=%+v", len(rep.Findings), rep.Summary.ModelStops)
	}
}

// Sites counts a call once for each function that is analysed with it: a call in a generic function counts once for the
// function itself and once for each of its instances, a call in a closure once, however often they are called.
func TestModelStopsSitesByAnalysedFunction(t *testing.T) {
	t.Parallel()
	rep := runCutRows(t, "", "", `package main

import "example.com/tmp/lib"

type name string

func clean[T ~string]() { lib.Sink(lib.Sanitize(string(T(lib.Source())))) }

func F() {
	clean[string]()
	clean[string]()
	clean[name]()
	g := func() { lib.Sink(lib.Sanitize(lib.Source())) }
	g()
	g()
}
`)
	if got := rep.Summary.ModelStops; len(got) != 1 || got[0].Sites != 4 {
		t.Errorf("model_stops = %+v, want 4 sites: clean, clean[string], clean[name] and the closure", got)
	}
}

const wsCutMain = `package main

import "example.com/tmp/lib"

func F() {
	a := lib.Source()
	lib.Sink(lib.Cut(a, "x"))
}
`
