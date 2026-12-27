package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// A row of a user's file that stands for a set of functions is told of when the program has none of the set.

const setsProgram = `package main

import "example.com/s/lib"

type a struct{}

func (a) Zap(string) {}

type b1 struct{}

func (b1) Zip(string) {}

type b2 struct{}

func (b2) Zip(string) {}

var (
	_ lib.One = a{}
	_ lib.Two = b1{}
	_ lib.Two = b2{}
)

type gen[T any] struct{ v T }

func (gen[T]) Zop(string) {}

func use(n lib.None, s string) { n.Zap(s) }

func useGeneric(g lib.Generic, s string) { g.Zop(s) }

func main() {
	use(nil, "x")
	useGeneric(gen[int]{}, "x")
}
`

func TestUnmatchedImplementations(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module example.com/s\n\ngo 1.27\n",
		"lib/lib.go": `package lib

type One interface{ Zap(s string) }

type Two interface{ Zip(s string) }

type Generic interface{ Zop(s string) }

type None interface {
	Zap(s string)
	Zot() string
}
`,
		"main.go": setsProgram,
	})
	const used = "  used_as: [{label: sql.statement, at: arg0}]\n"
	row := func(name, rest string) string {
		return "model: test/sets\nlanguage: go\nentries:\n- function: (example.com/s/lib." + name + "\n  match: implementations\n" + rest
	}
	// what each line of stderr that names the row says
	const (
		noneFits    = "no function of the program's own code fits"
		notExpanded = "not expanded"
		overLimit   = "exceed the limit"
		badArgument = "name an argument that no declaration or call"
	)
	for _, c := range []struct {
		name, symbol, rules string
		args                []string
		want                []string
		said                []string
	}{
		{name: "one implementation", symbol: "One).Zap", rules: row("One).Zap", used)},
		{name: "two implementations", symbol: "Two).Zip", rules: row("Two).Zip", used)},
		{name: "none", symbol: "None).Zap", rules: row("None).Zap", used),
			want: []string{"r.yaml sink (example.com/s/lib.None).Zap"}, said: []string{noneFits}},
		{name: "none, moves and a use", symbol: "None).Zap", rules: row("None).Zap", "  moves: none\n"+used),
			want: []string{"r.yaml sink (example.com/s/lib.None).Zap"}, said: []string{noneFits}},
		{name: "none, moves only", symbol: "None).Zap", rules: row("None).Zap", "  moves: none\n"),
			want: []string{"r.yaml propagator (example.com/s/lib.None).Zap"}, said: []string{noneFits}},
		{name: "none, a source", symbol: "None).Zot", rules: row("None).Zot", "  value_from: [{label: http.request, at: result}]\n"),
			want: []string{"r.yaml source (example.com/s/lib.None).Zot"}, said: []string{noneFits}},
		// the only implementation is a generic type, which is not looked at
		{name: "a generic implementation", symbol: "Generic).Zop", rules: row("Generic).Zop", used),
			want: []string{"r.yaml sink (example.com/s/lib.Generic).Zop"}, said: []string{"types with type parameters are not looked at"}},
		{name: "over the limit", symbol: "Two).Zip", rules: row("Two).Zip", used), args: []string{"-max-implementations", "1"},
			said: []string{overLimit}},
		{name: "no such interface", symbol: "Nope).Zap", rules: row("Nope).Zap", used),
			want: []string{"r.yaml sink (example.com/s/lib.Nope).Zap"}, said: []string{notExpanded}},
		{name: "none and a wrong argument", symbol: "None).Zap", rules: row("None).Zap", "  used_as: [{label: sql.statement, at: arg3}]\n"),
			want: []string{"r.yaml sink (example.com/s/lib.None).Zap arg3"}, said: []string{badArgument}},
	} {
		t.Run(c.name, func(t *testing.T) {
			to := t.TempDir()
			copyTree(t, dir, to)
			writeTree(t, to, map[string]string{"r.yaml": c.rules})
			got, stderr := atRules(t, to, append(append([]string{"-rules", "r.yaml"}, c.args...), "./...")...)
			if !slices.Equal(got, c.want) {
				t.Errorf("unmatched_rules = %q, want %q\n%s", got, c.want, stderr)
			}
			var lines []string
			for _, l := range strings.Split(stderr, "\n") {
				if strings.Contains(l, c.symbol) {
					lines = append(lines, l)
				}
			}
			if len(lines) != len(c.said) {
				t.Fatalf("stderr names the row in %d line(s), want %d:\n%s", len(lines), len(c.said), stderr)
			}
			for i, s := range c.said {
				if !strings.Contains(lines[i], s) {
					t.Errorf("stderr line %q does not say %q", lines[i], s)
				}
			}
			// the row with a wrong argument says on its one line that nothing fits it either
			if c.name == "none and a wrong argument" && !strings.Contains(lines[0], "no function of the program's own code fits it (types with type parameters are not looked at)") {
				t.Errorf("stderr does not say that nothing fits: %q", lines[0])
			}
		})
	}
}

// A shipped row whose set is empty is not told of: the same row of a user's file is.
func TestUnmatchedImplementationsOfUsersOnly(t *testing.T) {
	t.Parallel()
	const symbol = "(example.com/s/lib.None).Zap"
	expansions := []model.Expansion{{Symbol: symbol, Role: model.RoleSink}}
	for from, want := range map[model.SetFrom]int{model.FromBuiltin: 0, model.FromUser: 1} {
		sets := []*model.RuleSet{{From: from, Origin: "r.yaml", Sinks: []model.Sink{{Symbol: symbol, Match: model.MatchImplementations}}}}
		if got := unmatchedRules(ir.MemSource(&ir.Program{}), sets, userRuleSet, progNames{}, typeFacts{}, nil, expansions); len(got) != want {
			t.Errorf("from %v: unmatched_rules = %+v, want %d", from, got, want)
		}
	}
}

// The name of a rule file, which a project chooses, does not reach the terminal as it is.
func TestUnmatchedImplementationsFileNameEscaped(t *testing.T) {
	t.Parallel()
	var w strings.Builder
	noteUnmatchedRules(&w, []report.UnmatchedRule{{Role: model.RoleSink, Symbol: "(p.I).M", File: "a\x1b[2J.yaml", EmptySet: report.NoneFits}})
	if got := w.String(); strings.ContainsRune(got, '\x1b') || !strings.Contains(got, sanitizeForTerminal([]byte("a\x1b[2J.yaml"))) {
		t.Errorf("stderr = %q", got)
	}
}

const broadProgram = `package main

import "example.com/b/lib"

type Base struct{}

func (*Base) Handle(_ *lib.Req, _ string) {}

type h struct{}

func (h) MarkerOfSvc() {}

func (h) Call(*lib.Msg) {}

var (
	_ lib.Svc = h{}
	_         = lib.Lonely(nil)
)

func main() { lib.Serve() }
`

// A marker or subtype_parameter row is told of once when its set has no function, and not when it has one.
func TestUnmatchedBroadRows(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module example.com/b\n\ngo 1.27\n",
		"lib/lib.go": `package lib

type Req struct{ X string }

type Msg struct{}

type Svc interface {
	MarkerOfSvc()
	Call(m *Msg)
}

type Lonely interface {
	LonelyMarker()
	Alone(m *Msg)
}

func Serve() {}
`,
		"main.go": broadProgram,
	})
	head := "model: test/broad\nlanguage: go\nentries:\n"
	marker := func(glob, more string) string {
		return "- marker: \"" + glob + "\"\n  value_from: [{label: http.request, as: parameter" + more + "}]\n"
	}
	subtype := func(base, more string) string {
		return "- type: \"" + base + "\"\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: \"*example.com/b/lib.Req\"" + more + "}]\n"
	}
	const noneFits = "no function of the program's own code fits"
	for _, c := range []struct {
		name, rules, named string
		want               []string
		said               []string
	}{
		{name: "marker with a function", rules: marker("MarkerOf*", ""), named: "MarkerOf*"},
		{name: "marker with none", rules: marker("nosuch*", ""), named: "nosuch*",
			want: []string{"r.yaml source nosuch*"}, said: []string{noneFits}},
		// the interface is there, and nothing implements it
		{name: "marker with no implementation", rules: marker("Lonely*", ""), named: "Lonely*",
			want: []string{"r.yaml source Lonely*"}, said: []string{noneFits}},
		{name: "marker with none, marker_call not called", rules: marker("nosuch*", ", marker_call: example.com/b/lib.Nope"), named: "nosuch*",
			want: []string{"r.yaml source nosuch*"}, said: []string{noneFits}},
		{name: "marker with none, marker_call called", rules: marker("nosuch*", ", marker_call: example.com/b/lib.Serve"), named: "nosuch*",
			want: []string{"r.yaml source nosuch*"}, said: []string{"the code generated from the service definitions"}},
		{name: "subtype with a function", rules: subtype("*example.com/b.Base", ""), named: "*example.com/b.Base"},
		{name: "subtype of no type", rules: subtype("*example.com/b/lib.Gone", ""), named: "lib.Gone",
			want: []string{"r.yaml source type *example.com/b/lib.Gone"}, said: []string{noneFits}},
		{name: "subtype, all excluded", rules: subtype("*example.com/b.Base", ", exclude_methods: [\"Han*\"]"), named: "*example.com/b.Base",
			want: []string{"r.yaml source type *example.com/b.Base"}, said: []string{noneFits}},
		{name: "subtype with none, marker_call called", rules: subtype("*example.com/b/lib.Gone", ", marker_call: example.com/b/lib.Serve"), named: "lib.Gone",
			want: []string{"r.yaml source type *example.com/b/lib.Gone"}, said: []string{noneFits}},
		// one row whose items pick in two ways: one of them finds, so the row has an effect
		{name: "subtype, one way finds", named: "*example.com/b.Base",
			rules: "- type: \"*example.com/b.Base\"\n  value_from:\n" +
				"  - {label: http.request, as: subtype_parameter, with_param_type: \"*example.com/b/lib.Req\"}\n" +
				"  - {label: http.request, as: subtype_parameter, with_param_type: example.com/b/lib.Other}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			to := t.TempDir()
			copyTree(t, dir, to)
			writeTree(t, to, map[string]string{"r.yaml": head + c.rules})
			cmd := exec.Command(binary, "analyze", "-rules", "r.yaml", "./...")
			cmd.Dir = to
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, _ := cmd.Output()
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatalf("%v\n%s", err, stderr.String())
			}
			var got []string
			for _, u := range rep.Summary.UnmatchedRules {
				name := u.Symbol
				if name == "" {
					name = "type " + u.Type
				}
				got = append(got, u.File+" "+u.Role+" "+name)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("unmatched_rules = %q, want %q\n%s", got, c.want, stderr.String())
			}
			var lines []string
			for _, l := range strings.Split(stderr.String(), "\n") {
				if strings.Contains(l, c.named) {
					lines = append(lines, l)
				}
			}
			if len(lines) != len(c.said) {
				t.Fatalf("stderr names the row in %d line(s), want %d:\n%s", len(lines), len(c.said), stderr.String())
			}
			for i, s := range c.said {
				if !strings.Contains(lines[i], s) {
					t.Errorf("stderr line %q does not say %q", lines[i], s)
				}
			}
		})
	}
}

// A program with no type list, and Dart: a subtype_parameter row of the user's has no method there; a shipped one is not told of.
func TestUnmatchedSubtypeWithoutExpansion(t *testing.T) {
	t.Parallel()
	source := model.Source{Kind: model.KindParam, Extends: "p#Base", WithParamType: "p#Req"}
	for from, want := range map[model.SetFrom]int{model.FromBuiltin: 0, model.FromUser: 1} {
		sets := []*model.RuleSet{{From: from, Origin: "r.yaml", Sources: []model.Source{source}}}
		got := unmatchedRules(ir.MemSource(&ir.Program{}), sets, userRuleSet, progNames{}, typeFacts{}, nil, expandSubtypes(model.Merge(sets...), ir.MemSource(&ir.Program{})))
		if len(got) != want {
			t.Errorf("from %v: unmatched_rules = %+v, want %d", from, got, want)
		}
	}
}

func TestUnmatchedSubtypeDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir := writeFiles(t, map[string]string{
		"pubspec.yaml": "name: demo\nenvironment:\n  sdk: ^3.0.0\n",
		"lib/demo.dart": `class Req {}

class Base {}

class Svc extends Base {
  void handle(Req r, String name) {}
}
`,
		"r.yaml": "model: test/broad\nlanguage: dart\nentries:\n" +
			"- type: \"package:demo/demo.dart#Base\"\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: \"package:demo/demo.dart#Req\"}]\n" +
			"- type: \"package:demo/demo.dart#Gone\"\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: \"package:demo/demo.dart#Req\"}]\n",
	})
	got, stderr := atRules(t, dir, "-ir", dartPackage(t, dart, dir).ir, "-rules", "r.yaml")
	if len(got) != 1 || !strings.HasPrefix(got[0], "r.yaml source") || !strings.Contains(stderr, "#Gone") || strings.Contains(stderr, "demo.dart#Base") {
		t.Errorf("unmatched_rules = %q\n%s", got, stderr)
	}
}

// A marker row that Expand reported as missing is said where the rules are fitted; a subtype row's report is not said
// anywhere else.
func TestUnmatchedBroadMissing(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		set  model.BroadSet
		want report.EmptySet
	}{
		{model.BroadSet{Marker: "m*"}, report.NotExpanded},
		{model.BroadSet{Extends: "p#Base"}, report.NoneFits},
	} {
		filled := broadSets([]model.Expansion{{Broad: c.set, Missing: true, Note: "missing"}, {Broad: c.set, Note: ""}})
		if got := broadEmpty([]model.BroadSet{c.set}, filled); got != c.want {
			t.Errorf("%+v: %v, want %v", c.set, got, c.want)
		}
	}
}
