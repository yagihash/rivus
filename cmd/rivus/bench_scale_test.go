package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// TestScaleSynth is the guard of the scale of the engine: small modules
// of about 2,000 functions, each of one shape that made Gitea and gogs big (a cache of types, os.Stderr,
// a widen that keeps the parts, a ring of 200 functions, ...). Each one carries its answer key in the
// comments of testdata/go-curated (flows that must stay, sinks that must stay quiet: checkCuratedReport), and
// testdata/go-scale/expected/<profile>-w<workers>.json holds what the analysis gave when the file was written:
//
//   - the set of the findings, the kinds of the uncertainties and "converged" must be the same;
//   - the sizes (passes, reanalyses, summary_elems, the largest summary) must not be more than 10% over the file;
//     when they are different, the difference is logged (a smaller number is an improvement: write the file).
//
// The analysis is deterministic, so the same input gives the same numbers on every run. Time is not looked at.
// RIVUS_SCALE_UPDATE=1 writes the files (for a change that is meant to move them: the diff of the files is
// what a commit shows). -workers is fixed: R-43 makes summary_elems depend on it, and the ring
// profile keeps both numbers, so that the day it is fixed the two files become one.
func TestScaleSynth(t *testing.T) {
	// It runs under -short too (tens of seconds, and every row added to the table adds to it): a change to the
	// engine that blows up a summary has to be seen in the pull request, not on main after the merge.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gen := filepath.Join(t.TempDir(), "gen")
	build := exec.Command("go", "build", "-o", gen, "./internal/testutil/goscalegen")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the generator: %v\n%s", err, out)
	}
	profiles := []struct {
		name    string // the name of the expected file
		shapes  string
		flags   []string
		workers []int
		noconv  bool // the run does not converge (the expected file says so)
	}{
		{"types", "types", nil, []int{1}, false},
		{"typeschain", "typeschain", nil, []int{1}, false},
		{"stderr", "stderr", nil, []int{1}, false},
		{"widen", "widen", nil, []int{1}, false},
		{"scc", "scc", nil, []int{1, 4}, false},
		// the chain of globals, one step a pass: the number of passes follows the number of steps (3 steps 4 passes, 10 steps 11),
		// and at 12 passes (MaxPasses) it stops: 13 and 30 steps do not converge and the flow is lost (@miss).
		{"chain3", "chain", []string{"-chain", "3"}, []int{1}, false},
		{"chain", "chain", nil, []int{1}, false},
		{"chain13", "chain", []string{"-chain", "13"}, []int{1}, true},
		{"chain30", "chain", []string{"-chain", "30"}, []int{1}, true},
		{"dyn", "dyn", nil, []int{1}, false},
		{"glob", "glob", nil, []int{1}, false},
		{"giant", "giant", nil, []int{1}, false},
		{"selfcopy", "selfcopy", nil, []int{1}, false},
		// the shape of smithy-go's stack of steps: 40 operations put 9 stages into a stack of their own and call it
		{"middleware", "middleware", nil, []int{1}, false},
		// 18 stages: the output of (*mw.Step).HandleMiddleware has more than 24 elements and is widened: the
		// depth_limit of the expected file includes the out_limit record
		{"middleware18", "middleware", []string{"-stages", "18"}, []int{1, 4}, false},
		// the same shape with a stage type and an output type of its own for every operation (memos' form): the
		// elements grow with ops x fields in every member of the one SCC
		// N handlers write their requests into a registry (a map in a package variable), a decoder reads it under another key:
		// the one real finding lists the other N-1 handlers as other sources (stage 2)
		{"registry", "registry", []string{"-ops", "40"}, []int{1}, false},
		// N handlers fill a long-lived receiver by a library call and pass it whole to a function that reads another
		// field and writes a package variable: the other N-1 requests are other sources of the one finding (the
		// acceptance of the fifth stage of the shared-state work, a path that tells the fields apart; not part of "all")
		{"longlived", "longlived", []string{"-ops", "40"}, []int{1}, false},
		{"stagefield", "stagefield", []string{"-ops", "40", "-stages", "4", "-fields", "8"}, []int{1}, false},
		// a recursive group (origins, param, cell, elemsOf of valuecalls) that hands closures to one helper which calls
		// them: the helper's call has every closure for a candidate, so each user of the helper gets the effect of all of them
		// (passes, reanalyses and the largest summary follow the number of closures, not the one a call gives)
		{"visitor", "visitor", []string{"-walkers", "16"}, []int{1}, false},
		// the same group reading through an interface whose implementation writes a package variable that nothing reads (the shape
		// that swelled valuecalls' summaries to 75k elements). From 11 members of each kind the summaries swell to 60k+
		// elements and the run does not settle; at 10 it still settles, so this row keeps the form in the guard until the engine
		// drops the writes nobody reads, and then moves up in size
		{"visitorsrc", "visitorsrc", []string{"-srcwalkers", "10"}, []int{1}, false},
		// all the shapes in one module (2,500 functions): what Gitea is, small. The causes that are alone above add up here:
		// without the three fixes of 2026-11-21 it swells 5.5 times and does not converge (the overlap row)
		{"all", "all", nil, []int{1}, false},
	}
	var outLimit18 []string
	for _, pr := range profiles {
		pr := pr
		t.Run(pr.name, func(t *testing.T) {
			dir := t.TempDir()
			if out, err := exec.Command(gen, append([]string{"-shapes", pr.shapes, "-out", dir}, pr.flags...)...).CombinedOutput(); err != nil {
				t.Fatalf("gen: %v\n%s", err, out)
			}
			for _, w := range pr.workers {
				cmd := exec.Command(binary, append([]string{"analyze"}, heavyLimits("-sites", "-workers", fmt.Sprint(w), "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")...)...)
				cmd.Dir = dir
				out, err := cmd.Output()
				// exit code 4 (not complete) only for the chains that stop by the pass limit on purpose (noconv); the expected file holds converged
				if err = notFailedIf(err, pr.noconv); err != nil {
					t.Fatalf("analyze: %v", err)
				}
				var rep report.Report
				if err := json.Unmarshal(out, &rep); err != nil {
					t.Fatal(err)
				}
				if pr.name == "registry" {
					// the handlers write under their own keys of the map and the decoder reads another one: the values of a constant key
					// are cells of their own (internal/taint/mapkeycells.go), so no other handler is a source of the finding
					for _, f := range rep.Findings {
						if len(f.OtherSources) != 0 {
							t.Errorf("registry: %d other sources listed, the decoder reads another key", len(f.OtherSources))
						}
					}
				}
				if pr.name == "longlived" {
					// each other source went through the package variable too: the mark that says so
					for _, f := range rep.Findings {
						if len(f.OtherSources) == 0 {
							t.Errorf("%s: no other sources listed", pr.name)
						}
						for _, o := range f.OtherSources {
							if len(o.ViaSharedState) == 0 {
								t.Errorf("%s: other source %s has no via_shared_state", pr.name, o.Func)
							}
						}
					}
				}
				if pr.name == "middleware18" {
					// the widened output is listed, the same list at any number of workers (the decision does not depend on the number of workers)
					var cands []string
					for _, u := range rep.Uncertainties {
						if strings.HasPrefix(u.Detail, "out_limit:") {
							cands = append(cands, u.Candidates...)
						}
					}
					has := false
					for _, c := range cands {
						has = has || c == "(*scale/mw.Step).HandleMiddleware"
					}
					if !has {
						t.Errorf("out_limit candidates = %v, want (*scale/mw.Step).HandleMiddleware among them", cands)
					}
					if outLimit18 != nil && !reflect.DeepEqual(outLimit18, cands) {
						t.Errorf("out_limit candidates differ by workers: %v and %v", outLimit18, cands)
					}
					outLimit18 = cands
				}
				curatedAllowUnconverged = pr.noconv
				// the longlived code has no answer key: its expected file is the check (other_sources_count 39, a false trace).
				// Give it one and take this skip out.
				if pr.name != "longlived" {
					checkCuratedReport(t, dir, out, ".go")
				}
				curatedAllowUnconverged = false
				got := scaleResultOf(&rep)
				path := filepath.Join(root, "testdata", "go-scale", "expected", fmt.Sprintf("%s-w%d.json", pr.name, w))
				if os.Getenv("RIVUS_SCALE_UPDATE") == "1" {
					if pr.name == "registry" {
						got.Note = registryNote
					}
					if pr.name == "longlived" {
						got.Note = longlivedNote
					}
					b, _ := json.MarshalIndent(got, "", "  ")
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("no expected file (RIVUS_SCALE_UPDATE=1 writes it): %v", err)
				}
				var want scaleResult
				if err := json.Unmarshal(raw, &want); err != nil {
					t.Fatal(err)
				}
				compareScale(t, fmt.Sprintf("%s -workers %d", pr.name, w), want, got)
			}
		})
	}
}

// scaleResult is what an expected file holds.
type scaleResult struct {
	Findings         []string       `json:"findings"` // "source file:line -> sink file:line", sorted
	UncertaintyKinds map[string]int `json:"uncertainty_kinds"`
	Converged        bool           `json:"converged"`
	Passes           int            `json:"passes"`
	Reanalyses       int            `json:"reanalyses"`
	SummaryElems     int            `json:"summary_elems"`
	LargestSummary   int            `json:"largest_summary_elems"`
	// OtherSources is the sum of other_sources_count of the findings: the sources of the same kind that are
	// folded into a finding. It is a number to bring to 0 for a false trace, so it must not move (more or fewer).
	OtherSources int `json:"other_sources_count,omitempty"`
	// Note is for the reader of the file; it is not compared.
	Note string `json:"note,omitempty"`
}

// registryNote is written into registry-w1.json.
const registryNote = "the decoder reads another key than the handlers write, so the finding has no other source (other_sources_count 0): the values of a constant key of a map are cells of their own."

// longlivedNote is written into longlived-w1.json: the 39 is a false trace that is fixed in place, not a goal.
const longlivedNote = "other_sources_count 39 is a false trace that the test pins (it must not grow). The acceptance of the fifth stage of the shared-state work (a flow that tells the fields apart, the other field quiet) brings it to 0; registry stays the acceptance of the third stage. Then give the code an answer key and take the skip of checkCuratedReport out."

func scaleResultOf(rep *report.Report) scaleResult {
	r := scaleResult{UncertaintyKinds: map[string]int{}, Findings: []string{}}
	for _, f := range rep.Findings {
		r.OtherSources += f.OtherSourcesCount
		r.Findings = append(r.Findings, fmt.Sprintf("%s:%d -> %s:%d", f.Source.Position.File, f.Source.Position.Line, f.Sink.Position.File, f.Sink.Position.Line))
	}
	sort.Strings(r.Findings)
	for _, u := range rep.Uncertainties {
		r.UncertaintyKinds[u.Kind]++
	}
	st := rep.Stats
	r.Converged, r.Passes, r.Reanalyses, r.SummaryElems, r.LargestSummary = st.Converged, st.Passes, st.Reanalyses, st.SummaryElems, st.LargestElems
	return r
}

func compareScale(t *testing.T, name string, want, got scaleResult) {
	t.Helper()
	reportScaleSizes(t, name, want, got)
	if fmt.Sprint(want.Findings) != fmt.Sprint(got.Findings) {
		t.Errorf("%s: the findings are not the ones of the expected file:\n want %v\n  got %v", name, want.Findings, got.Findings)
	}
	if fmt.Sprint(want.UncertaintyKinds) != fmt.Sprint(got.UncertaintyKinds) {
		t.Errorf("%s: the uncertainties by kind are not the ones of the expected file: want %v, got %v", name, want.UncertaintyKinds, got.UncertaintyKinds)
	}
	if want.OtherSources != got.OtherSources {
		t.Errorf("%s: other_sources_count was %d, now %d (fewer: write the file; more: a false trace is new)", name, want.OtherSources, got.OtherSources)
	}
	if want.Converged != got.Converged {
		t.Errorf("%s: converged was %v, now %v", name, want.Converged, got.Converged)
	}
	for _, m := range []struct {
		what      string
		want, got int
	}{
		{"passes", want.Passes, got.Passes},
		{"reanalyses", want.Reanalyses, got.Reanalyses},
		{"summary_elems", want.SummaryElems, got.SummaryElems},
		{"largest_summary_elems", want.LargestSummary, got.LargestSummary},
	} {
		switch {
		case m.got*10 > m.want*11: // more than 10% over
			t.Errorf("%s: %s grew from %d to %d (more than 10%%: the engine got worse on this shape, or the change is meant: RIVUS_SCALE_UPDATE=1)", name, m.what, m.want, m.got)
		case m.got != m.want:
			t.Logf("%s: %s is %d, the expected file says %d (inside 10%%: write the file when it is an improvement)", name, m.what, m.got, m.want)
		}
	}
}

// scaleSummaryOnce writes the header of the table to the job summary once per test binary.
var scaleSummaryOnce sync.Once

// reportScaleSizes shows the sizes of a run next to the ones of the expected file, in the log and (in CI) in the
// job summary, so that a change that moves them shows by how much. It judges nothing: compareScale does.
func reportScaleSizes(t *testing.T, name string, want, got scaleResult) {
	t.Helper()
	t.Logf("%s: summary_elems %d (file %d), largest_summary_elems %d (file %d), passes %d (file %d)",
		name, got.SummaryElems, want.SummaryElems, got.LargestSummary, want.LargestSummary, got.Passes, want.Passes)
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Logf("the job summary is not written: %v", err)
		return
	}
	defer f.Close()
	scaleSummaryOnce.Do(func() {
		fmt.Fprint(f, "\n### TestScaleSynth\n\n| profile | summary_elems | largest_summary_elems | passes |\n|---|---:|---:|---:|\n")
	})
	fmt.Fprintf(f, "| %s | %d (file %d) | %d (file %d) | %d (file %d) |\n", name,
		got.SummaryElems, want.SummaryElems, got.LargestSummary, want.LargestSummary, got.Passes, want.Passes)
}
