package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// noBuiltinFlags are the ways to run with and without the bundled rows. A sink of the user's says the same in each.
var noBuiltinFlags = []string{"", "-no-builtin-sources-sinks", "-no-builtin-rules"}

// argTypeOutcome is what a run says of the functions: those with a finding (by their category) and those with only the
// note of a sink whose argument type is decided at run time.
func argTypeOutcome(rep report.Report, sep string) (found, noted []string) {
	name := func(fn string) string { return fn[strings.LastIndex(fn, sep)+1:] }
	for _, f := range rep.Findings {
		found = append(found, name(f.Sink.Func)+" "+f.Category)
	}
	for _, u := range rep.Uncertainties {
		if strings.Contains(u.Detail, "was not taken as a sink") {
			noted = append(noted, name(u.Func))
		}
	}
	slices.Sort(found)
	slices.Sort(noted)
	return found, noted
}

// A user's sink with a condition on the type of an argument is read with and without the bundled rows
// (testdata/go-arg-type-cond). -numeric-taint makes the int value a tainted one, so that only the condition keeps it off.
func TestGoUserArgTypeConditionWithoutBuiltinRows(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-arg-type-cond")
	wantFound := []string{"bundledDeclaredF sql_injection", "bundledStringF sql_injection", "ownDeclaredF own", "ownStringF own"}
	wantNoted := []string{"bundledParamN", "ownParamN"}
	for _, flag := range noBuiltinFlags {
		args := []string{"analyze", "-numeric-taint", "-no-project-rules", "-rules", "rules.yaml", "-rules", "rules.rules.yaml"}
		if flag != "" {
			args = append(args, flag)
		}
		var rep report.Report
		if err := json.Unmarshal(runIn(t, binary, dir, nil, append(args, ".")...), &rep); err != nil {
			t.Fatal(err)
		}
		found, noted := argTypeOutcome(rep, ".")
		if !slices.Equal(found, wantFound) || !slices.Equal(noted, wantNoted) {
			t.Errorf("%q: findings %v, notes %v; want %v, %v", flag, found, noted, wantFound, wantNoted)
		}
	}
}

// The Dart counterpart (testdata/dart/cases/argtypecond).
func TestDartUserArgTypeConditionWithoutBuiltinRows(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "argtypecond")
	for _, flag := range noBuiltinFlags {
		flags := []string{"-numeric-taint"}
		if flag != "" {
			flags = append(flags, flag)
		}
		found, _ := argTypeOutcome(fx.analyze(t, flags), "#")
		if want := []string{"stringF sql_injection"}; !slices.Equal(found, want) {
			t.Errorf("%q: findings %v, want %v", flag, found, want)
		}
	}
}
