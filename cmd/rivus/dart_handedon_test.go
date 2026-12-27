package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// A `yield* inner(v)` in a sync* generator that a loop runs: the graph has no line for the call (the body of inner runs in the
// loop), so the path of the analysis shows the hop at the loop. Every hop of every path of seqorder is an edge of the graph, and
// the hops of the yield* cases go from the loop into inner, with the place of the yield* in the step's text.
func TestDartYieldStarHopIsAtTheLoop(t *testing.T) {
	t.Parallel()
	res := driftDart(t, "seqorder")
	for _, v := range res.Violations {
		if v.Invariant == graphcheck.HopIsEdge {
			t.Errorf("a hop of a path that is not an edge of the graph: %+v", v)
		}
	}
	dir := driftAbs(t, "testdata", "dart", "cases", "seqorder")
	var doc struct {
		Findings []struct {
			Paths []struct {
				Steps []struct{ Func, Desc string }
			}
		}
	}
	extractor := driftAbs(t, "extractor", "dart")
	env := []string{"RIVUS_DART_EXTRACTOR=" + os.Getenv("RIVUS_DART") + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	if err := json.Unmarshal(runIn(t, binary, dir, env, "analyze", "-lang", "dart", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."), &doc); err != nil {
		t.Fatal(err)
	}
	moved := 0
	for _, f := range doc.Findings {
		for _, p := range f.Paths {
			for i, s := range p.Steps {
				if !strings.Contains(s.Desc, "yield* at ") {
					continue
				}
				moved++
				if strings.Contains(s.Func, "$") || !strings.HasPrefix(s.Desc, "call ") || i == 0 || p.Steps[i-1].Func != s.Func {
					t.Errorf("the moved hop is not in the function that holds the loop, after its call: %+v (before: %+v)", s, p.Steps[:i])
				}
			}
		}
	}
	if moved == 0 {
		t.Error("no hop was moved to the loop")
	}
}

// The call of an async* generator that an `await for` of the same function runs is shown, in the path, at the `await` (the place the
// body is run from), not at the call that only makes the Stream.
func TestDartAwaitForHopIsAtTheAwait(t *testing.T) {
	t.Parallel()
	if os.Getenv("RIVUS_DART") == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	driftDart(t, "seqorder") // gets the packages of the case first
	dir := driftAbs(t, "testdata", "dart", "cases", "seqorder")
	var doc struct {
		Findings []struct {
			Paths []struct {
				Steps []struct {
					Func     string
					Desc     string
					Position struct{ Line, Column int }
				}
			}
		}
	}
	extractor := driftAbs(t, "extractor", "dart")
	env := []string{"RIVUS_DART_EXTRACTOR=" + os.Getenv("RIVUS_DART") + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	if err := json.Unmarshal(runIn(t, binary, dir, env, "analyze", "-lang", "dart", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."), &doc); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "seqorder.dart"))
	if err != nil {
		t.Fatal(err)
	}
	line, col := 0, 0
	for i, l := range strings.Split(string(src), "\n") {
		if c := strings.Index(l, "await for (final x in gen(source()))"); c >= 0 {
			line, col = i+1, c+1
			break
		}
	}
	found := 0
	for _, f := range doc.Findings {
		for _, p := range f.Paths {
			for _, s := range p.Steps {
				if strings.HasSuffix(s.Func, "#awaitForOnceN") && strings.HasSuffix(s.Desc, "#awaitForOnceN$1") && strings.HasPrefix(s.Desc, "call ") {
					found++
					if s.Position.Line != line || s.Position.Column != col {
						t.Errorf("the hop into the generator is at %d:%d, want the await at %d:%d", s.Position.Line, s.Position.Column, line, col)
					}
				}
			}
		}
	}
	if found == 0 {
		t.Error("no hop into the async* generator in the paths")
	}
}

// Two loops of one function run the same generator, each over the Iterable of its own call: the path of the flow of the second one
// shows its hop into the generator at the second loop, not at the first.
func TestDartYieldStarHopIsAtItsOwnLoop(t *testing.T) {
	t.Parallel()
	res := driftDart(t, "handedon")
	for _, v := range res.Violations {
		if v.Invariant == graphcheck.HopIsEdge {
			t.Errorf("a hop of a path that is not an edge of the graph: %+v", v)
		}
	}
	dir := driftAbs(t, "testdata", "dart", "cases", "handedon")
	var doc struct {
		Findings []struct {
			Paths []struct {
				Steps []struct {
					Desc     string
					Position struct{ Line int }
				}
			}
		}
	}
	extractor := driftAbs(t, "extractor", "dart")
	env := []string{"RIVUS_DART_EXTRACTOR=" + os.Getenv("RIVUS_DART") + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	if err := json.Unmarshal(runIn(t, binary, dir, env, "analyze", "-lang", "dart", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."), &doc); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "handedon.dart"))
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(l, "in outer(source())") {
			want = i + 1
		}
	}
	moved := 0
	for _, f := range doc.Findings {
		for _, p := range f.Paths {
			for _, s := range p.Steps {
				if strings.Contains(s.Desc, "yield* at ") {
					moved++
					if s.Position.Line != want {
						t.Errorf("the hop is at line %d, want the loop of its own call at line %d", s.Position.Line, want)
					}
				}
			}
		}
	}
	if moved == 0 {
		t.Error("no hop was moved to a loop")
	}
}
