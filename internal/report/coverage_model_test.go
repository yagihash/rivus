package report

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/taint"
)

// stubCall is one call with no model: the function that makes it, what it calls and the operands (recv "": no receiver
// apart from the arguments).
type stubCall struct {
	kind, caller, symbol, recv string
	args                       []string
}

func stubCoverage(calls []stubCall, exists ...StubForms) *Coverage {
	r := &Report{}
	for _, c := range calls {
		kind := c.kind
		if kind == "" {
			kind = taint.KindUnmodeledLibraryCall
		}
		u := taint.NewUncertainty(kind, "", c.symbol)
		u.Func = c.caller
		if c.recv != "" {
			u.Recv = &taint.Operand{Type: "T", Class: "pointer"}
		}
		for _, class := range c.args {
			o := taint.Operand{Type: "T", Class: "string"}
			switch class {
			case "ctx":
				o = taint.Operand{Type: contextType, Class: "interface"}
			case "ptr":
				o.Class = "pointer"
			}
			u.Operands = append(u.Operands, o)
		}
		r.Uncertainties = append(r.Uncertainties, u)
	}
	var rows StubForms
	if len(exists) > 0 {
		rows = exists[0]
	}
	return r.Coverage(rows)
}

// loadStub reads a generated model file as a user's file, beside the files of base, and gives the flows of each
// function, sorted and each once.
func loadStub(t *testing.T, file string, base ...string) map[string][]string {
	t.Helper()
	return stubFlows(stubSets(t, file, base...)...)
}

// stubSets are the rule sets of a model file, with the files of base as the ones that rivus embeds.
func stubSets(t *testing.T, file string, base ...string) []*model.RuleSet {
	t.Helper()
	files := []modelfile.File{{Name: "stub.yaml", Data: []byte(file)}}
	for i, b := range base {
		files = append(files, modelfile.File{Name: fmt.Sprintf("base%d.yaml", i), Data: []byte(b), Bundled: true})
	}
	set, err := modelfile.Load(files)
	if err != nil {
		t.Fatalf("the stub does not load: %v\n%s", err, file)
	}
	l, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatalf("%v\n%s", err, file)
	}
	var sets []*model.RuleSet
	for _, f := range files {
		rs, err := l.RuleSet(modelfile.FileID{Name: f.Name, Bundled: f.Bundled})
		if err != nil {
			t.Fatalf("the stub does not become rules: %v\n%s", err, file)
		}
		sets = append(sets, rs)
	}
	return sets
}

func stubFlows(sets ...*model.RuleSet) map[string][]string {
	out := map[string][]string{}
	for _, rs := range sets {
		for _, p := range rs.Propagators {
			for _, f := range p.Flows {
				from, to := f.From, f.To
				if rs.SelfFirst {
					from, to = modelfile.ReceiverAsArg0(from), modelfile.ReceiverAsArg0(to)
				}
				out[p.Symbol] = append(out[p.Symbol], from+">"+to)
			}
		}
	}
	for s, f := range out {
		slices.Sort(f)
		out[s] = slices.Compact(f)
	}
	return out
}

// otherFiles takes the commented out files of the other languages out of a generated file.
func otherFiles(file string) map[string]string {
	out := map[string]string{}
	lang := ""
	for line := range strings.Lines(file) {
		if rest, ok := strings.CutPrefix(line, "# ---- another file: "); ok {
			lang = strings.TrimSuffix(rest, " ----\n")
		} else if lang != "" {
			if body, ok := strings.CutPrefix(line, "# "); ok {
				out[lang] += body
			}
		}
	}
	return out
}

var stubCases = map[string]struct {
	calls []stubCall
	// want is what the rows mean, as a model file writes it
	want string
}{
	"go": {
		calls: []stubCall{
			{caller: "m.main", symbol: "(*lib.T).Fill", recv: "ptr", args: []string{"ctx", "ptr"}},
			{caller: "m.main", symbol: "lib.Pair", args: []string{"string", "string"}}, // gives (value, error)
			{caller: "m.main", symbol: "lib.Now"},
			{caller: "m.main", symbol: "lib.Map[lib.K, lib.V]: #1", args: []string{"string"}},
		},
		want: `entries:
    - function: (*lib.T).Fill
      moves:
        - from: recv
          to: results
        - from: args
          to: results
        - from: recv
          to: arg1
        - from: arg1
          to: arg1
        - from: arg1
          to: recv
    - function: lib.Pair
      moves:
        - from: args
          to: results
    - function: lib.Now
      moves:
        - from: recv
          to: results
        - from: args
          to: results
        - from: recv
          to: args
        - from: args
          to: args
    - function: 'lib.Map[lib.K, lib.V]: #1'
      moves:
        - from: args
          to: results
language: go
model: migrated/coverage_model-128
`,
	},
	"dart": {
		calls: []stubCall{
			{caller: "package:app/a.dart.main", symbol: "package:lib/c.dart.Client.send", recv: "ptr", args: []string{"ptr"}},
			{caller: "package:app/a.dart.main", symbol: "package:lib/c.dart.pair", args: []string{"string", "string"}},
			{caller: "package:app/a.dart.main", symbol: "dart:core.now"},
			{caller: "package:app/a.dart.main", symbol: "package:lib/c.dart.Client.[]=", args: []string{"string"}},
		},
		want: `entries:
    - function: package:lib/c.dart.Client.send
      moves:
        - from: recv
          to: results
        - from: args
          to: results
        - from: recv
          to: arg0
        - from: args
          to: arg0
        - from: args
          to: recv
    - function: package:lib/c.dart.pair
      moves:
        - from: args
          to: results
    - function: dart:core.now
      moves:
        - from: recv
          to: results
        - from: args
          to: results
        - from: recv
          to: args
        - from: args
          to: args
    - function: package:lib/c.dart.Client.[]=
      moves:
        - from: args
          to: results
language: dart
model: migrated/coverage_model-150
`,
	},
	"rust": {
		calls: []stubCall{
			// self is among the operands of a call that names the implementation
			{caller: "app::main", symbol: "lib::T::fill", args: []string{"ptr", "string"}},
			// and apart from them in a call through a trait: the other arguments are arg1 and on
			{kind: taint.KindDynamicDispatch, caller: "app::main", symbol: "lib::Sink::put", recv: "ptr", args: []string{"string", "ptr"}},
			{caller: "app::main", symbol: "lib::pair", args: []string{"string", "string"}},
			{caller: "app::main", symbol: "lib::now"},
			{caller: "app::main", symbol: "<lib::T as std::fmt::Display>::fmt: #1", args: []string{"string"}},
			// one function called both ways has one row for each kind
			{caller: "app::main", symbol: "lib::Both::run", args: []string{"ptr", "string"}},
			{kind: taint.KindDynamicDispatch, caller: "app::main", symbol: "lib::Both::run", recv: "ptr", args: []string{"string"}},
		},
		want: `entries:
    - function: lib::T::fill
      moves:
        - from: args
          to: results
        - from: args
          to: arg0
    - function: lib::Sink::put
      moves:
        - from: arg0
          to: results
        - from: args
          to: results
        - from: arg0
          to: arg2
        - from: args
          to: arg2
        - from: args
          to: arg0
    - function: lib::pair
      moves:
        - from: args
          to: results
    - function: lib::now
      moves:
        - from: arg0
          to: results
        - from: args
          to: results
        - from: arg0
          to: args
        - from: args
          to: args
    - function: '<lib::T as std::fmt::Display>::fmt: #1'
      moves:
        - from: args
          to: results
    - function: lib::Both::run
      moves:
        - from: args
          to: results
        - from: args
          to: arg0
        - from: arg0
          to: results
language: rust
model: migrated/coverage_model-178
`,
	},
}

func sameFlows(t *testing.T, got, want map[string][]string) {
	t.Helper()
	for s := range want {
		if !slices.Equal(got[s], want[s]) {
			t.Errorf("%s: flows %q, want %q", s, got[s], want[s])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d functions, want %d: %v", len(got), len(want), got)
	}
}

// The file that is written for each language loads as a model file, and its rows say what they are meant to.
func TestCoverageYAMLIsAModelFile(t *testing.T) {
	for lang, c := range stubCases {
		t.Run(lang, func(t *testing.T) {
			file := stubCoverage(c.calls).YAML(0)
			if !strings.Contains(file, "\nlanguage: "+lang+"\n") || !strings.Contains(file, "TODO") {
				t.Errorf("language or TODO missing:\n%s", file)
			}
			if len(otherFiles(file)) != 0 {
				t.Errorf("one language, one file:\n%s", file)
			}
			sameFlows(t, loadStub(t, file), loadStub(t, c.want))
		})
	}
}

// A function that a file has a row for gets an entry that adds to it: it loads beside that file, and the flows are
// those of the row that would be written for a function with none.
func TestCoverageYAMLExtendsARowThatThereIs(t *testing.T) {
	for lang, c := range stubCases {
		t.Run(lang, func(t *testing.T) {
			has := map[string]bool{}
			for _, call := range c.calls {
				has[call.symbol] = true
			}
			base := "model: a/base\nlanguage: " + lang + "\nentries:\n"
			for s := range has {
				base += fmt.Sprintf("  - function: %q\n    reorders: true\n", s)
			}
			asked := map[ir.Lang]bool{}
			cov := stubCoverage(c.calls, func(l ir.Lang, f string, to []string) StubForm {
				asked[l] = true
				if has[f] {
					return StubExtend
				}
				return StubFunction
			})
			file := cov.YAML(0)
			if strings.Contains(file, "- function: \"") || strings.Count(file, "- extend: \"") != len(has) {
				t.Fatalf("every entry extends:\n%s", file)
			}
			if !asked[ir.Lang(lang)] || len(asked) != 1 {
				t.Errorf("asked of %v", asked)
			}
			for _, s := range cov.Symbols {
				if !strings.HasPrefix(s.Stub, "  - extend: ") {
					t.Errorf("the stub of the JSON has the same form:\n%s", s.Stub)
				}
			}
			sameFlows(t, loadStub(t, file, base), loadStub(t, c.want))
		})
	}
}

// Where no entry can be written, the file says why and still loads.
func TestCoverageYAMLOfARowThatTakesNoFlow(t *testing.T) {
	c := stubCases["go"]
	for form, why := range map[StubForm]string{StubNothing: "says `moves: none`", StubChecked: "has a check on only a part"} {
		file := stubCoverage(c.calls, func(ir.Lang, string, []string) StubForm { return form }).YAML(0)
		if len(loadStub(t, file)) != 0 || strings.Count(file, "# no entry for ") != len(c.calls) || !strings.Contains(file, why) {
			t.Errorf("%s", file)
		}
	}
}

// The places that the flows of a stub write to are what the form of the stub is asked for.
func TestCoverageStubFormsAreAskedForTheDestinations(t *testing.T) {
	asked := map[string]bool{}
	stubCoverage(stubCases["go"].calls, func(_ ir.Lang, _ string, to []string) StubForm {
		for _, s := range to {
			asked[s] = true
		}
		return StubFunction
	})
	for _, s := range []string{"results", "recv", "args", "arg1"} {
		if !asked[s] {
			t.Errorf("%s was not asked about: %v", s, asked)
		}
	}
}

// Calls of several languages: the file loads as it is with the rows of the first, and each other language is a file
// that loads once its comment marks are taken off. No row is lost.
func TestCoverageYAMLOfSeveralLanguages(t *testing.T) {
	var calls []stubCall
	for _, lang := range []string{"go", "dart", "rust"} {
		calls = append(calls, stubCases[lang].calls...)
	}
	// called more often, so that it is the first symbol
	calls = append(calls, stubCases["rust"].calls[0])
	cov := stubCoverage(calls)
	file := cov.YAML(0)
	sameFlows(t, loadStub(t, file), loadStub(t, stubCases["rust"].want))
	others := otherFiles(file)
	if len(others) != 2 {
		t.Fatalf("other files: %v\n%s", others, file)
	}
	for lang, other := range others {
		if !strings.Contains(other, "\nlanguage: "+lang+"\n") {
			t.Errorf("not of %s:\n%s", lang, other)
		}
		sameFlows(t, loadStub(t, other), loadStub(t, stubCases[lang].want))
	}
	// the first n symbols only, whatever their language
	if top := cov.YAML(1); len(otherFiles(top)) != 0 || len(loadStub(t, top)) != 1 {
		t.Errorf("top 1:\n%s", top)
	}
}

// Without a symbol the file still loads, and a stale graph file is said.
func TestCoverageYAMLOfNothing(t *testing.T) {
	c := stubCoverage(nil)
	c.Stale, c.StaleReasons = true, []string{"a: b"}
	file := c.YAML(0)
	if len(loadStub(t, file)) != 0 || !strings.Contains(file, "# stale: true") {
		t.Errorf("%s", file)
	}
}

// The examples of the head of the file load when put in an entry, and say what its words say.
func TestCoverageYAMLHeaderExamples(t *testing.T) {
	example := func(key string) string {
		var out string
		for line := range strings.Lines(stubHeader) {
			switch {
			case line == "#   "+key+":\n":
				out = "    " + key + ":\n"
			case out != "" && strings.HasPrefix(line, "#     "):
				out += "  " + line[1:]
			case out != "":
				return out
			}
		}
		t.Fatalf("no example of %s", key)
		return ""
	}
	file := "model: a/b\nlanguage: go\nentries:\n  - function: lib.Handle\n    moves: none\n" + example("callbacks") + example("calls")
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte(file)}})
	if err != nil {
		t.Fatalf("%v\n%s", err, file)
	}
	l, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := l.RuleSet(modelfile.FileID{Name: "m.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sources) != 1 || rs.Sources[0].Kind != model.KindCallbackParam || rs.Sources[0].Operand == nil || *rs.Sources[0].Operand != 1 ||
		rs.Sources[0].From == nil || *rs.Sources[0].From != 1 || rs.Sources[0].To != nil {
		t.Errorf("source of the callback: %+v", rs.Sources)
	}
	if !slices.ContainsFunc(rs.Propagators, func(p model.Propagator) bool { return len(p.Calls) == 1 && p.Calls[0].Fn == "arg1" }) {
		t.Errorf("calls: %+v", rs.Propagators)
	}
}
