package probe

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func probeLib(t *testing.T, cfg Config) *Report {
	t.Helper()
	cfg.Dir = "testdata/lib"
	cfg.Load = []string{"./..."}
	cfg.RuleFiles = []string{"testdata/rows.yaml"}
	r, err := Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// lines gives one "from>to: verdict" for each entry of a function.
func lines(f FuncReport) []string {
	var out []string
	for _, e := range f.Entries {
		out = append(out, e.From+">"+e.To+": "+string(e.Verdict))
	}
	return out
}

func TestVerdicts(t *testing.T) {
	r := probeLib(t, Config{Packages: []string{"example.com/lib"}})
	got := map[string]FuncReport{}
	for _, f := range r.Funcs {
		got[strings.Replace(f.Symbol, "example.com/lib.", "", 1)] = f
	}
	for name, want := range map[string][]string{
		"Upper":  {"arg0>result0: match"},
		"Join":   {"arg0>result0: match", "arg1>result0: not in the row"},
		"First":  {"arg0>result0: match", "arg1>result0: not in the body"},
		"Wrap":   {"arg0>result0: cannot confirm"},
		"Asm":    {"arg0>result0: cannot confirm"},
		"Encode": {"arg0>result0: match"},
		"Apply":  {"arg1>result0: cannot confirm"},
		// a flow by a way that rests on no guess is compared, whatever else of the argument cannot be told
		"Log":     {"arg0>result0: not in the row"},
		"Printed": {"arg0>result0: match", "arg0>sink:command_injection: not in the row"},
		// by a way that rests on a guess alone it is not, whether the row says it or not
		"Guessed":     {"arg0>result0: cannot confirm"},
		"GuessedSink": {"arg0>sink:command_injection: cannot confirm"},
		// a call that is not read is a guess whatever the kind of its note: an interface with no implementation, reflection
		"Coded":      {"arg0>result0: cannot confirm", "arg1>result0: cannot confirm"},
		"Reflected":  {"arg0>result0: cannot confirm"},
		"(*Box).Set": {"arg0>recv: match"},
		"Save":       {"arg0>: cannot confirm", "arg1>: cannot confirm"},
		"Remember":   {"arg0>global example.com/lib.Last: not in the row"},
		"Run":        {"arg0>sink:command_injection: match"},
		"Safe":       {"arg0>sink:command_injection: not in the body"},
		// data that becomes a number is not followed: no flow of it is denied, and a "pure" row does not agree
		"Renumber":            {"arg0>result0: cannot confirm"},
		"RenumberPure":        {"arg0>: cannot confirm"},
		"(*Box).RenumberKept": {"arg0>result0: cannot confirm"},
		"Number":              {"arg0>result0: number argument"},
		// text that is read into a struct is not followed
		"Year": {"arg0>result0: cannot confirm"},
		// one character at a time is followed, as analyze does by default
		"Spell": {"arg0>result0: match"},
		// promoted methods are targets under the symbol that declares them
		"(*example.com/lib/internal/base.Named).SetName": {"arg0>recv: match"},
		"(*tag).Tag": {"arg0>recv: not in the row"},
	} {
		f, ok := got[name]
		if !ok {
			t.Errorf("%s: not reported", name)
			continue
		}
		have := lines(f)
		for _, w := range want {
			if !slices.Contains(have, w) {
				t.Errorf("%s (%s): %q does not have %q", name, f.Why, have, w)
			}
		}
	}
	if !slices.Contains(r.Missing, "example.com/lib.Exported") || !slices.Contains(r.Missing, "(*example.com/lib.Box).Get") {
		t.Errorf("functions with no row: %q", r.Missing)
	}
	if !slices.Contains(r.Missing, "(*example.com/lib.tag).Tag") {
		t.Errorf("a promoted method with no row is not listed: %q", r.Missing)
	}
	// a method promoted from another module or the standard library is that library's
	for _, f := range r.Funcs {
		if strings.Contains(f.Symbol, "strings.Builder") {
			t.Errorf("%s is a target", f.Symbol)
		}
	}
	if slices.Contains(r.Missing, "example.com/lib.Upper") {
		t.Errorf("Upper has a row and is listed as missing: %q", r.Missing)
	}
}

// What is analysed for some functions is what the analysis of everything says// A flow that the rows say of a field only has a row, and is told from one that they say of the whole.
func TestRowsOfAFieldAreToldFromRowsOfTheWhole(t *testing.T) {
	r := probeLib(t, Config{Packages: []string{"example.com/lib"}})
	got := map[string][]Entry{}
	for _, f := range r.Funcs {
		got[strings.TrimPrefix(f.Symbol, "example.com/lib.")] = f.Entries
	}
	for name, want := range map[string]Entry{
		"MakePair":    {From: "arg0", To: "result0", Verdict: Match, FieldsOnly: true},
		"FirstOfPair": {From: "arg0", To: "result0", Verdict: Match, FieldsOnly: true},
		"WholePair":   {From: "arg0", To: "result0", Verdict: Match},
		"EmptyPair":   {From: "arg0", To: "result0", Verdict: NotInBody, FieldsOnly: true},
		"Upper":       {From: "arg0", To: "result0", Verdict: Match},
	} {
		if !slices.ContainsFunc(got[name], func(e Entry) bool { return reflect.DeepEqual(e, want) }) {
			t.Errorf("%s: %+v does not have %+v", name, got[name], want)
		}
	}
}

// about them, and no more functions than they reach are analysed.
func TestRestrictedIsAsWhole(t *testing.T) {
	targets := Config{Funcs: []string{"example.com/lib.Encode", "example.com/lib.Run", "example.com/lib.Hooked"}}
	some := probeLib(t, targets)
	targets.Whole = true
	all := probeLib(t, targets)
	if len(some.Summaries) == 0 {
		t.Error("nothing was analysed")
	}
	for id, sum := range some.Summaries {
		if all.Summaries[id] != sum {
			t.Errorf("%s: restricted %q, whole %q", id, sum, all.Summaries[id])
		}
	}
	if some.Stats.Functions >= all.Stats.Functions {
		t.Errorf("restricted analysed %d functions, whole %d", some.Stats.Functions, all.Stats.Functions)
	}
}
