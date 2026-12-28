package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The sinks inside dependencies are collected only under RIVUS_INTERNAL_DEP_SINKS: a finding of one is at the call of the
// project that goes into the dependency, and says where the sink is. Over the limit on the ways to them, the result is
// the one without them, and a note (testdata/go-dep-sinks).
func TestDependencySinks(t *testing.T) {
	t.Parallel()
	fixture, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-dep-sinks"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	app, env := moduleCacheApp(t, "example.invalid/depsinks", read("app/go.mod"), read("app/main.go"), map[string]string{"go.mod": read("lib/go.mod"), "lib.go": read("lib/lib.go")})
	short := func(s string) string { return s[strings.LastIndex(s, ".")+1:] }
	// "<function of the source> <category>", and, for a sink inside a dependency, " in <function that has the sink>"
	analyze := func(t *testing.T, env []string, more ...string) (findings, notes []string) {
		t.Helper()
		args := append([]string{"analyze", "-no-project-rules", "-rules", filepath.Join(fixture, "model.yaml"), "-rules", filepath.Join(fixture, "rules.yaml")}, more...)
		var rep report.Report
		if err := json.Unmarshal(runIn(t, binary, app, env, append(args, "./...")...), &rep); err != nil {
			t.Fatal(err)
		}
		for _, f := range rep.Findings {
			s := short(f.Source.Func) + " " + f.Category
			if d := f.DependencySink; d != nil {
				s += " in " + short(d.Func)
				// the sink is the call of the project, and the place inside the dependency is beside it
				if filepath.Base(f.Sink.Position.File) != "main.go" || filepath.Base(d.Position.File) != "lib.go" {
					t.Errorf("%s: sink at %s, inside at %s", s, f.Sink.Position.File, d.Position.File)
				}
			}
			findings = append(findings, s)
		}
		for _, u := range rep.Uncertainties {
			if name, _, ok := strings.Cut(u.Detail, ":"); ok && strings.HasPrefix(name, "dependency_sink") {
				notes = append(notes, fmt.Sprintf("%s %s", name, short(u.Func)))
			}
		}
		slices.Sort(findings)
		slices.Sort(notes)
		return findings, notes
	}
	// the sink that a model row names at the call: the one inside the call is not told beside it
	without := []string{
		"cleaned command_injection",
		"cleanedRun command_injection",
		"modeled command_injection",
		"namedArg command_injection",
		"notWhenHit command_injection",
		"notWhenUnread command_injection",
		"onlyWhenHit command_injection",
		"otherCategory command_injection",
	}
	inside := []string{
		"again command_injection in Again",
		"both command_injection in Both",
		"both sql_injection in Both",
		"cleaned command_injection",
		"cleanedBoth command_injection in Both",
		"cleanedRun command_injection",
		"direct command_injection in One",
		"dynamic command_injection in One",
		"four command_injection in One",
		"mixed command_injection in Mixed", // the way of the field below the paths' depth is not told beside the clear one
		"modeled command_injection",
		"namedArg command_injection",
		"notWhenHit command_injection",
		"notWhenHit sql_injection in Both",
		"notWhenSafe sql_injection in Both",
		"notWhenUnread command_injection",
		"notWhenUnread sql_injection in Both",
		"onlyWhenHit command_injection",
		"onlyWhenHit sql_injection in Both",
		"onlyWhenSafe sql_injection in Both",
		"onlyWhenUnread command_injection in Both",
		"onlyWhenUnread sql_injection in Both",
		"otherArg command_injection in One",
		"otherArgSafe command_injection in One",
		"otherCategory command_injection",
		"otherCategory sql_injection in Wrap",
		"otherCategorySafe sql_injection in Guarded",
		"otherImpl command_injection in One",
		"otherRecv command_injection in One",
		"through command_injection in One",
		"twice command_injection in One",
		"twice command_injection in One",
		"two command_injection in One",
		"typeUnread command_injection in One",
	}
	with := func(more ...string) []string { return append(slices.Clone(env), more...) }

	t.Run("off", func(t *testing.T) {
		t.Parallel()
		findings, notes := analyze(t, env)
		if !slices.Equal(findings, without) || notes != nil {
			t.Errorf("findings %q, notes %q", findings, notes)
		}
	})
	for _, workers := range []string{"1", "4"} {
		t.Run("on, workers "+workers, func(t *testing.T) {
			t.Parallel()
			findings, notes := analyze(t, with("RIVUS_INTERNAL_DEP_SINKS=1"), "-workers", workers)
			if !slices.Equal(findings, inside) {
				t.Errorf("findings\n %q\nwant\n %q", findings, inside)
			}
			// the value that was widened is a note and no finding
			if want := []string{"dependency_sink_widened deep"}; !slices.Equal(notes, want) {
				t.Errorf("notes %q, want %q", notes, want)
			}
		})
	}
	t.Run("over the limit", func(t *testing.T) {
		t.Parallel()
		findings, notes := analyze(t, with("RIVUS_INTERNAL_DEP_SINKS=1", "RIVUS_INTERNAL_DEP_SINKS_LIMIT=1"))
		if !slices.Equal(findings, without) {
			t.Errorf("findings %q, want %q", findings, without)
		}
		if want := []string{"dependency_sink_limit "}; !slices.Equal(notes, want) {
			t.Errorf("notes %q, want %q", notes, want)
		}
	})
}
