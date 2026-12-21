package graphcheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Result is what Run measured on one input.
type Result struct {
	Violations []Violation
	Hops       HopStats
	// Calls are the call sites of the graph of analyze
	Calls int
	// Notes are what the check could not read (a failed "graph callees --refs", output that is not JSON): the hops that needed it are
	// judged without it, so a count is only as good as this list is empty. Not violations.
	Notes []string
}

// Run indexes and analyzes the same input with the rivus binary and checks the invariants. args are the flags and
// the packages that both commands take (-lang, -rules, ./...), the commands run in dir (-C alone is not enough: the Go loader
// reads the module of the working directory), and env is added to their environment.
func Run(rivus, dir string, args, env []string) (*Result, error) {
	return RunAnalyzed(rivus, dir, args, env, nil)
}

// Analyzed is an `analyze -db DB` that was run already (for one input, with the same args, by a batch of rivus): Findings is its output, DB the
// graph file it wrote and Traced the file of RIVUS_INTERNAL_TRACED_CALLS (it may not exist: nothing was followed).
type Analyzed struct {
	Findings   []byte
	DB, Traced string
}

// RunAnalyzed is Run with the analyze step done by the caller (pre; nil: it is run here).
func RunAnalyzed(rivus, dir string, args, env []string, pre *Analyzed) (*Result, error) {
	return check(rivus, dir, args, env, pre, false)
}

// RunExtractOnce is Run for a language with an extractor of its own (Dart, Rust): the project is extracted by the first run only (`index -ir-out` keeps
// the IR), and the other two read that IR (-ir) instead of running the extractor again. The three graphs are made as they were, from the same
// stream; what is checked is the same.
func RunExtractOnce(rivus, dir string, args, env []string) (*Result, error) {
	return check(rivus, dir, args, env, nil, true)
}

// check is the three runs and the invariants. once: the first run keeps the IR of the extractor and the other two read it.
func check(rivus, dir string, args, env []string, pre *Analyzed, once bool) (*Result, error) {
	tmp, err := os.MkdirTemp("", "graphcheck")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	idx, fidx, an, traced := filepath.Join(tmp, "i.db"), filepath.Join(tmp, "f.db"), filepath.Join(tmp, "a.db"), filepath.Join(tmp, "traced.tsv")
	// the flags of the two runs after the first: from the IR when it was kept, else the project again
	first, rest := []string{"index", "-db", idx}, []string(nil)
	if once {
		irFile := filepath.Join(tmp, "ir.jsonl")
		first, rest = append(first, "-ir-out", irFile), []string{"-ir", irFile}
	}
	if _, err := run(rivus, dir, env, append(first, args...)); err != nil {
		return nil, err
	}
	if _, err := run(rivus, dir, env, append(append([]string{"index", "-flow", "-db", fidx}, rest...), args...)); err != nil {
		return nil, err
	}
	var findings []byte
	if pre != nil {
		findings, an, traced = pre.Findings, pre.DB, pre.Traced
	} else if findings, err = run(rivus, dir, append(append([]string{}, env...), "RIVUS_INTERNAL_TRACED_CALLS="+traced), append(append([]string{"analyze", "-db", an}, rest...), args...)); err != nil {
		return nil, err
	}
	ic, err := run(rivus, dir, env, []string{"graph", "calls", "-db", idx})
	if err != nil {
		return nil, err
	}
	ac, err := run(rivus, dir, env, []string{"graph", "calls", "-db", an})
	if err != nil {
		return nil, err
	}
	// hop_is_edge and traced_in_calls read the calls inside the dependencies too: a path goes through a generic of std (maps.Keys,
	// slices.Collect) and the closure given to it, and the graph has those edges although "graph calls" does not list them by default.
	acd, err := run(rivus, dir, env, []string{"graph", "calls", "-db", an, "--include-deps"})
	if err != nil {
		return nil, err
	}
	fc, err := run(rivus, dir, env, []string{"graph", "calls", "-db", fidx})
	if err != nil {
		return nil, err
	}
	fg, err := ParseCalls(fc)
	if err != nil {
		return nil, err
	}
	ig, err := ParseCalls(ic)
	if err != nil {
		return nil, err
	}
	ag, err := ParseCalls(ac)
	if err != nil {
		return nil, err
	}
	agd, err := ParseCalls(acd)
	if err != nil {
		return nil, err
	}
	var notes []string
	agd.SetRegistered(registeredBy(rivus, dir, env, an, &notes))
	res := &Result{Calls: len(ag.Calls)}
	res.Violations = SameCallsViolations(ig, ag)
	res.Violations = append(res.Violations, FlowSameCallsViolations(fg, ag)...)
	res.Violations = append(res.Violations, StructureInFlowViolations(ig, ag)...)
	hops, st, err := HopViolations(findings, agd)
	if err != nil {
		return nil, err
	}
	res.Hops = st
	res.Violations = append(res.Violations, hops...)
	tr, err := os.ReadFile(traced)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	res.Violations = append(res.Violations, TracedViolations(tr, agd)...)
	res.Notes = notes
	return res, nil
}

// run runs rivus and returns its stdout. Exit 4 (the analysis is incomplete, the result is written) is not an error.
func run(rivus, dir string, env, args []string) ([]byte, error) {
	cmd := exec.Command(rivus, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 4 {
			return nil, fmt.Errorf("rivus %v: %v\n%s", args, err, stderr.String())
		}
	}
	return out.Bytes(), nil
}

// registeredBy reads, for a function, the functions it gives to Stream.listen and the closures it makes (the references of "rivus graph
// callees --refs"), once for each function. A closure that the analysis applied where it is made is a hop of a path with no call
// edge: the make site is a reference of the kind closure, and the call is where the closure is run. A failure of the command or output that is not JSON is added to notes (the function then registers nothing).
func registeredBy(rivus, dir string, env []string, graph string, notes *[]string) func(caller string) map[string]bool {
	memo := map[string]map[string]bool{}
	return func(caller string) map[string]bool {
		if m, ok := memo[caller]; ok {
			return m
		}
		m := map[string]bool{}
		memo[caller] = m
		out, err := run(rivus, dir, env, []string{"graph", "callees", "--refs", "--depth", "1", "--limit", "10000", "-db", graph, caller})
		if err != nil {
			*notes = append(*notes, fmt.Sprintf("graph callees --refs %s: %v", caller, err))
			return m
		}
		var doc struct {
			Edges []struct {
				To, Kind  string
				ViaCallee string `json:"via_callee"`
				RefKind   string `json:"ref_kind"`
			}
		}
		if err := json.Unmarshal(out, &doc); err != nil {
			*notes = append(*notes, fmt.Sprintf("graph callees --refs %s: output is not JSON: %v", caller, err))
			return m
		}
		for _, e := range doc.Edges {
			if e.Kind == "ref" && (e.ViaCallee == "dart:async#Stream.listen" || e.RefKind == "closure") {
				m[e.To] = true
			}
		}
		return m
	}
}
