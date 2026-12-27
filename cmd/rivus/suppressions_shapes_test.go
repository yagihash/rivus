package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// suppressedIn lists "function model-symbol origin" for the rows of suppressions, sorted.
func suppressedIn(rep report.Report) []string {
	out := []string{}
	for _, s := range rep.Suppressions {
		name := s.Func[strings.LastIndexAny(s.Func, ".#:")+1:]
		out = append(out, name+" "+s.Model.Symbol+" "+s.Model.Origin)
	}
	slices.Sort(out)
	return out
}

const suppressionShapes = `package main

import (
	"os"
	"strings"

	"example.com/tmp/lib"
)

// built-in pure
func pureString() { lib.Sink(os.Getenv(lib.Source())) }
func pureBool()   { _ = strings.HasPrefix(lib.Source(), "a") }
func pureUnused() { os.Getenv(lib.Source()) }
func pureConst()  { lib.Sink(os.Getenv("a")) }
func pureParam(x string) { lib.Sink(os.Getenv(x)) }

// built-in flows that leave the second argument out
func flowString() { lib.Sink(strings.Replace("a", lib.Source(), "b", 1)) }
func flowUnused() { strings.Replace("a", lib.Source(), "b", 1) }
func flowConst()  { lib.Sink(strings.Replace("a", "b", "c", 1)) }
func flowParam(x string) { lib.Sink(strings.Replace("a", x, "b", 1)) }

// a row that a person wrote
func humanString() { lib.Sink(lib.Human(lib.Source())) }
func humanNumber() { _ = lib.HumanNumber(lib.Source()) }
func humanUnused() { lib.Human(lib.Source()) }
func humanParam(x string) { lib.Sink(lib.Human(x)) }

// a row of the user's rule file decided by an LLM
func llmString() { lib.Sink(lib.LLM(lib.Source())) }
func llmNumber() { _ = lib.LLMNumber(lib.Source()) }
func llmUnused() { lib.LLM(lib.Source()) }
func llmParam(x string) { lib.Sink(lib.LLM(x)) }
`

// Every model that stops the data of a source is recorded, whatever its origin. A result that is a number or a bool, and
// data that is not from a source, are not. A result that is not used is one as any other.
func TestSuppressionsOfEveryOrigin(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", wsLib+`
func Human(s string) string     { return "" }
func HumanNumber(s string) int  { return 0 }
func LLM(s string) string       { return "" }
func LLMNumber(s string) int    { return 0 }
`)
	rules := "replaces_bodies: true\n" + wsOldRules + "propagators:\n"
	for _, n := range []string{"Human", "HumanNumber"} {
		rules += "  - {symbol: example.com/tmp/lib." + n + ", pure: true, origin: human}\n"
	}
	for _, n := range []string{"LLM", "LLMNumber"} {
		rules += "  - {symbol: example.com/tmp/lib." + n + ", pure: true, origin: llm, rationale: r, model_version: m, decided_at: \"2026-01-01\"}\n"
	}
	w.write("rules.yaml", rules)
	w.write("main/main.go", suppressionShapes)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"flowString strings.Replace builtin",
		"flowUnused strings.Replace builtin",
		"humanString example.com/tmp/lib.Human human",
		"humanUnused example.com/tmp/lib.Human human",
		"llmString example.com/tmp/lib.LLM llm",
		"llmUnused example.com/tmp/lib.LLM llm",
		"pureString os.Getenv builtin",
		"pureUnused os.Getenv builtin",
	}
	if got := suppressedIn(rep); !reflect.DeepEqual(got, want) {
		t.Errorf("suppressions = %q\nwant %q", got, want)
	}
	sites := map[string]int{}
	for _, m := range rep.Summary.ModelStops {
		sites[m.Symbol] += m.Sites
	}
	if got := slices.Sorted(maps.Keys(sites)); len(got) != 4 || sites["os.Getenv"] != 2 || sites["strings.Replace"] != 2 {
		t.Errorf("model_stops = %v", sites)
	}
}

// A sanitizer that no LLM decided is not a row of suppressions, also where a row that cuts the result of the same call is one:
// each is a record of its own.
func TestHumanSanitizerBesideACutIsNotARow(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", wsLib+"\nfunc Clean(s, t string) string { return \"\" }\n")
	w.write("rules.yaml", "replaces_bodies: true\n"+wsOldRules+`
  - symbol: example.com/tmp/lib.Clean
    drops: [user_input]
propagators:
  - symbol: example.com/tmp/lib.Clean
    origin: human
    flows: [{from: arg0, to: result}]
`)
	w.write("main/main.go", `package main

import "example.com/tmp/lib"

func F() { lib.Sink(lib.Clean(lib.Source(), lib.Source())) }
`)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Suppressions) != 1 || rep.Suppressions[0].Model.Role != "propagator" || len(rep.Suppressions[0].Origins) != 1 {
		t.Errorf("suppressions = %+v", rep.Suppressions)
	}
	var roles []string
	for _, m := range rep.Summary.ModelStops {
		roles = append(roles, m.Role)
	}
	if !reflect.DeepEqual(roles, []string{"propagator", "sanitizer"}) {
		t.Errorf("model_stops roles = %q", roles)
	}
}

// Rows of one place are in one order, whatever the order in which the analysis holds its records.
func TestSuppressionsOfOnePlaceAreOrdered(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", wsLib+"\ntype I interface{ Do(s string) string }\n"+dispatchImpls("A", "B", "C", "D", "E", "F", "G", "H"))
	model, replaced := wsModel, ""
	for _, n := range []string{"H", "G", "F", "E", "D", "C", "B", "A"} {
		model += "- {function: \"(example.com/tmp/lib." + n + ").Do\", moves: none}\n"
		replaced += "  - {function: \"(example.com/tmp/lib." + n + ").Do\"}\n"
	}
	rules := modelAndRules(t, model+"bodies:\n  reason: the rows stand for the bodies\n  replaced_by_rows:\n"+replaced, wsModelRules)
	w.write("main/main.go", `package main

import "example.com/tmp/lib"

func F(i lib.I) { lib.Sink(i.Do(lib.Source())) }

func main() {
	for _, i := range []lib.I{lib.A{}, lib.B{}, lib.C{}, lib.D{}, lib.E{}, lib.F{}, lib.G{}, lib.H{}} {
		F(i)
	}
}
`)
	var rep report.Report
	if err := json.Unmarshal(w.run(append(append([]string{"analyze"}, rules...), "./main")...), &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range rep.Suppressions {
		got = append(got, s.Model.Symbol)
	}
	if len(got) != 8 || !slices.IsSorted(got) {
		t.Errorf("suppressions = %q, want the 8 methods sorted by symbol", got)
	}
}

func dispatchImpls(names ...string) string {
	out := ""
	for _, n := range names {
		out += "type " + n + " struct{}\n\nfunc (" + n + ") Do(s string) string { return \"\" }\n"
	}
	return out
}
