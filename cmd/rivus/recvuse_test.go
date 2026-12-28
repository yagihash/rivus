package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// recvUseSources are the functions that hold the source of a finding, by their names, sorted and each once.
func recvUseSources(rep report.Report, sep string) []string {
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Source.Func[strings.LastIndex(f.Source.Func, sep)+1:])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// A use at the receiver (used_as at: recv) takes the receiver and no argument.
func TestUseAtReceiver(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-recv-use")
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-rules", "rules.yaml", "./...")
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := []string{
		"allArg", "allRecv", "bothArg", "bothRecv", "embedded", "extended", "fieldUsed", "iface", "implementation",
		"onlyString", "otherField", "otherFieldOfArg", "pointer", "unlessOther", "value",
	}
	if got := recvUseSources(rep, "."); !slices.Equal(got, want) {
		t.Errorf("findings from %v, want %v", got, want)
	}
	// a function with no receiver takes nothing, and is said to
	unmatched := []report.UnmatchedRule{{Role: "sink", Symbol: "example.com/recvuse.Plain", File: "rules.yaml", At: []string{"recv"}}}
	if got := rep.Summary.UnmatchedRules; !reflect.DeepEqual(got, unmatched) {
		t.Errorf("unmatched_rules = %+v, want %+v", got, unmatched)
	}
}

// The same of Dart: a method, a getter and a cascade.
func TestDartUseAtReceiver(t *testing.T) {
	t.Parallel()
	rep := dartFixture(t, "recvuse").analyze(t, nil, "-no-project-rules")
	if got, want := recvUseSources(rep, "#"), []string{"cascadeOnly", "getter", "method"}; !slices.Equal(got, want) {
		t.Errorf("findings from %v, want %v", got, want)
	}
	unmatched := []string{"package:recvuse/recvuse.dart#plain"}
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		if slices.Equal(u.At, []string{"recv"}) {
			got = append(got, u.Symbol)
		}
	}
	if !slices.Equal(got, unmatched) {
		t.Errorf("unmatched_rules at recv of %v, want %v (%+v)", got, unmatched, rep.Summary.UnmatchedRules)
	}
}
