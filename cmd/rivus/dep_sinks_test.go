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
// project that goes into the dependency, and says where the sink is. A flow that was widened and then guessed by every
// way is a note and no finding. Over the limit on the ways to them, the result is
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
	// "<function of the source> <category>", and, for a sink inside a dependency, " in <function that has the sink>";
	// marked: the findings whose path says that the value was widened
	analyze := func(t *testing.T, env []string, more ...string) (findings, notes []string, marked map[string]bool) {
		t.Helper()
		marked = map[string]bool{}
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
			for _, u := range f.Uncertainties {
				if u.Kind == "access_path_truncated" || u.Kind == "depth_limit" {
					marked[s] = true
				}
			}
		}
		for _, u := range rep.Uncertainties {
			if name, _, ok := strings.Cut(u.Detail, ":"); ok && strings.HasPrefix(name, "dependency_sink") {
				notes = append(notes, fmt.Sprintf("%s %s", name, short(u.Func)))
			}
		}
		slices.Sort(findings)
		slices.Sort(notes)
		return findings, notes, marked
	}
	// the sink that a model row names at the call: the one inside the call is not told beside it
	without := []string{
		"cleaned command_injection",
		"cleanedRun command_injection",
		"guessedOwn ssrf",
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
		"deep command_injection in Deep", // the value was widened, and no more: a finding, with the mark of it
		"direct command_injection in One",
		"dynamic command_injection in One",
		"either command_injection in Either", // one way is widened and guessed, the other is neither
		"far command_injection in One",       // the clear way, not the shorter widened one in Deep
		"four command_injection in One",
		"guessedOwn ssrf",                  // the value that is only a note inside the dependency, at a sink of the program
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
		"shared command_injection in Either", // one function finds only the marked way, another the unmarked one
		"sibling command_injection in Other", // only the field beside the one that is run is from the source
		"split command_injection in One",     // the sink that is reached as it is, not the one of the marked way
		"through command_injection in One",
		"twice command_injection in One",
		"twice command_injection in One",
		"two command_injection in One",
		"typeUnread command_injection in One",
	}
	// the path of either is that of its marked way, the shorter one: the other way still makes it a finding
	widened := []string{"deep command_injection in Deep", "either command_injection in Either", "sibling command_injection in Other"}
	with := func(more ...string) []string { return append(slices.Clone(env), more...) }

	t.Run("off", func(t *testing.T) {
		t.Parallel()
		findings, notes, _ := analyze(t, env)
		if !slices.Equal(findings, without) || notes != nil {
			t.Errorf("findings %q, notes %q", findings, notes)
		}
	})
	for _, workers := range []string{"1", "4"} {
		t.Run("on, workers "+workers, func(t *testing.T) {
			t.Parallel()
			findings, notes, marked := analyze(t, with("RIVUS_INTERNAL_DEP_SINKS=1"), "-workers", workers)
			if !slices.Equal(findings, inside) {
				t.Errorf("findings\n %q\nwant\n %q", findings, inside)
			}
			// the values that were widened and then guessed are notes and no findings
			want := []string{"dependency_sink_guessed guessed", "dependency_sink_guessed guessedOwn", "dependency_sink_guessed neither"}
			if !slices.Equal(notes, want) {
				t.Errorf("notes %q, want %q", notes, want)
			}
			// the findings of a value that was widened keep the note of it
			for _, f := range widened {
				if !slices.Contains(findings, f) || !marked[f] {
					t.Errorf("%s: not a finding that says the value was widened", f)
				}
			}
		})
	}
	t.Run("over the limit", func(t *testing.T) {
		t.Parallel()
		findings, notes, _ := analyze(t, with("RIVUS_INTERNAL_DEP_SINKS=1", "RIVUS_INTERNAL_DEP_SINKS_LIMIT=1"))
		if !slices.Equal(findings, without) {
			t.Errorf("findings %q, want %q", findings, without)
		}
		if want := []string{"dependency_sink_limit "}; !slices.Equal(notes, want) {
			t.Errorf("notes %q, want %q", notes, want)
		}
	})
}
