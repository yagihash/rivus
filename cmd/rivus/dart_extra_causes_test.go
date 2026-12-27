package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The calls that rivus has an edge for and the program does not make (the `extra` of benchcmp: rivus-bench's programs have it for router, eventloop and
// plugins), each in the smallest program that has it. A fixture is testdata/dart/cases/extra_<cause>/lib/lib.dart; the call marked `// call:<name>` is
// the one the case is about. The cases record what rivus says today: the edges of the call, and which of them only the flow layer's analysis with the
// function values of a caller gives (a context edge, `*`). They do not say that it is right: truth is what the program calls, and an edge that is not in
// it is an extra one. A change that removes an extra edge (or adds one) changes the numbers here, and says so.
//
// Which cause each case shows, and what moves it (the same programs, measured with the change in the other column; nothing of it is in the code):
//
//	extra_loop      the loop of chain() (`h = ms[i](h)`) does not tell the rounds apart: the handler of one round is the handler of every round (b: 2 extra
//	                edges, none when chain is written out), and a closure's own function is in the cell of its next (a: 1, the case with chain written out
//	                has it too).
//	extra_instance  the instances that one allocation makes are one cell: the Guard of the handler that is never called (toNothing), and the function of
//	                the handler that came out of it (Guard.call$bound, which the case with the allocation written at the place has too).
//	extra_return    a function that returns one of two handlers by a condition gives both (not a cell of function values: the candidates of the call).
//	extra_slot      the captured values of a closure take the functions of the other closures of the list (a check that is given allow or deny has the
//	                wrap and run of both layers), the cause of the `check` calls of router.
//	extra_field     a function kept in a field (`late Factory fallback`) is in the cell of the list element of the same registry (`e.build(c)` has the
//	                default of the registry).
//
// Which of them a change of the engine can take back is read from these numbers: they are fixed cases, not a ratchet of rivus-bench.
func TestDartExtraCauses(t *testing.T) {
	t.Parallel()
	type call struct {
		marker string
		// truth are the callees the program calls at the marked call; edges are the callees rivus has an edge to ("*": a context edge); more says that
		// rivus also says "there may be more" (implicit_callee_unknown) on the call.
		truth []string
		edges []string
		more  bool
		// extra is how many of the edges are not in truth
		extra int
	}
	cases := []struct {
		dir   string
		calls []call
	}{
		{"extra_loop", []call{
			{"a", []string{"layerB$1$1"}, []string{"layerA$1$1*", "layerB$1$1*"}, true, 1},
			{"b", []string{"leaf"}, []string{"layerA$1$1*", "layerB$1$1*"}, true, 2},
		}},
		{"extra_instance", []call{
			{"guard", []string{"toSink"}, []string{"Guard.call$bound*", "toNothing*", "toSink*"}, true, 2},
		}},
		{"extra_return", []call{
			{"pick", []string{"toSink"}, []string{"toNothing", "toSink"}, false, 1},
		}},
		{"extra_slot", []call{
			{"check", []string{"allow", "deny"}, []string{"allow*", "deny*", "gate$1*", "gate$1$1*", "plain$1*", "plain$1$1*"}, true, 4},
		}},
		{"extra_field", []call{
			{"build", []string{"Makers.net$bound"}, []string{"Makers.net$bound*", "Makers.quiet$bound*"}, true, 1},
			{"fallback", []string{"Makers.quiet$bound"}, []string{"Makers.quiet$bound*"}, true, 0},
		}},
	}
	for _, c := range cases {
		t.Run(c.dir, func(t *testing.T) {
			t.Parallel()
			f := dartFixture(t, c.dir)
			src, err := os.ReadFile(filepath.Join(f.dir, "lib", "lib.dart"))
			if err != nil {
				t.Fatal(err)
			}
			lines := map[string]int{}
			for i, l := range strings.Split(string(src), "\n") {
				if m := regexp.MustCompile(`// call:(\w+)`).FindStringSubmatch(l); m != nil {
					lines[m[1]] = i + 1
				}
			}
			tmp := t.TempDir()
			db := filepath.Join(tmp, "g.db")
			runIn(t, binary, f.dir, nil, "analyze", "-ir", f.ir, "-rules", filepath.Join(f.dir, "rules.yaml"), "-rules", filepath.Join(f.dir, "rules.rules.yaml"), "-no-project-rules", "-no-builtin-sources-sinks", "-numeric-taint", "-detail", "summary", "-db", db)
			out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)
			for _, want := range c.calls {
				ln, ok := lines[want.marker]
				if !ok {
					t.Fatalf("no `// call:%s` in lib.dart", want.marker)
				}
				prefix := "lib/lib.dart:" + strconv.Itoa(ln) + ":"
				var edges []string
				more := false
				for _, l := range parseCalls(t, out) {
					if !strings.Contains(l.Site, prefix) {
						continue
					}
					if l.Unresolved == "implicit_callee_unknown" {
						more = true
					}
					if l.Callee != nil && l.Callee.ID != "" {
						name := l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:]
						if l.Context {
							name += "*"
						}
						edges = append(edges, name)
					}
				}
				sort.Strings(edges)
				recorded := slices.Sorted(slices.Values(want.edges))
				if strings.Join(edges, " ") != strings.Join(recorded, " ") || more != want.more {
					t.Errorf("%s call:%s: edges %v (more: %v), recorded %v (more: %v)", c.dir, want.marker, edges, more, want.edges, want.more)
				}
				extra := 0
				for _, e := range want.edges {
					if !slices.Contains(want.truth, strings.TrimSuffix(e, "*")) {
						extra++
					}
				}
				if extra != want.extra {
					t.Errorf("%s call:%s: %d of the recorded edges are not in truth %v, the case says %d", c.dir, want.marker, extra, want.truth, want.extra)
				}
			}
		})
	}
}
