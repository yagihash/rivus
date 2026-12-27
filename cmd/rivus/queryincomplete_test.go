package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// Every answer of "query" and "resolve" says, at the top of the output (not in stats), whether the analysis that it comes
// from was complete: incomplete and incomplete_reasons, as summary.* of "analyze". Without them, an answer of
// an index that timed out reads "matched, and nothing reaches it".

// runCode runs rivus in the workspace and gives the raw output and the exit code.
func (w *workspace) runCode(args ...string) ([]byte, int) {
	w.t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Stdin = noInput()
	cmd.Dir = w.dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			w.t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return out.Bytes(), code
}

// index makes the JSON index (the graph file and the index are in the workspace, not in the user's cache) and says the exit code.
func (w *workspace) index(name string, extra ...string) (string, int) {
	w.t.Helper()
	args := append([]string{"index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", w.out(name + ".db")}, extra...)
	_, code := w.runCode(append(args, "./main")...)
	return w.out(name + ".db"), code
}

// top is the two items of the output, as they stand in the JSON (a missing or null item is not an array).
type top struct {
	Incomplete        *bool     `json:"incomplete"`
	IncompleteReasons *[]string `json:"incomplete_reasons"`
	Matched           []any     `json:"matched"`
	Findings          []any     `json:"findings"`
}

func (w *workspace) top(out []byte) top {
	w.t.Helper()
	var v top
	if err := json.Unmarshal(out, &v); err != nil {
		w.t.Fatalf("%v\n%s", err, out)
	}
	if v.Incomplete == nil || v.IncompleteReasons == nil || *v.IncompleteReasons == nil {
		w.t.Fatalf("incomplete and incomplete_reasons (an array) are always in the output: %s", out)
	}
	return v
}

const sinkSym = "example.com/tmp/lib.Sink"

func wantState(t *testing.T, v top, incomplete bool, reasons []string) {
	t.Helper()
	if *v.Incomplete != incomplete || !reflect.DeepEqual(*v.IncompleteReasons, reasons) {
		t.Errorf("incomplete %v %v, want %v %v", *v.Incomplete, *v.IncompleteReasons, incomplete, reasons)
	}
}

// (a) An index that timed out: the sink is matched, no finding was found, and the answer says that it is not complete.
func TestQueryIndexOfATimedOutAnalysis(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	idx, code := w.index("idx", "-timeout", "1ns")
	if code != exitIncomplete {
		t.Fatalf("index exit code %d", code)
	}
	out, code := w.runCode("query", "-db", idx, "-sink", sinkSym)
	if code != 0 {
		t.Errorf("a query of a saved index ends with 0, got %d", code)
	}
	v := w.top(out)
	if len(v.Matched) == 0 || len(v.Findings) != 0 {
		t.Errorf("the case is: matched and no finding; got %d, %d", len(v.Matched), len(v.Findings))
	}
	wantState(t, v, true, []string{report.ReasonTimeout})
}

// (b) A complete index: false and [] (an empty array, not null).
func TestQueryIndexOfACompleteAnalysis(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	idx, code := w.index("idx")
	if code != 0 {
		t.Fatalf("index exit code %d", code)
	}
	out, code := w.runCode("query", "-db", idx, "-sink", sinkSym)
	if code != 0 {
		t.Errorf("exit code %d", code)
	}
	wantState(t, w.top(out), false, []string{})
	if !strings.Contains(string(out), `"incomplete_reasons": []`) && !strings.Contains(string(out), `"incomplete_reasons":[]`) {
		t.Errorf("incomplete_reasons is [] in the JSON: %s", out)
	}
}

// (c) A query that analyses the code now says it too, with the exit code.
func TestQueryOfTheSourceSaysIncomplete(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	out, code := w.runCode("query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-sink", sinkSym, "./main")
	if code != 0 {
		t.Errorf("exit code %d", code)
	}
	wantState(t, w.top(out), false, []string{})
	out, code = w.runCode("query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-timeout", "1ns", "-sink", sinkSym, "./main")
	if code != exitIncomplete {
		t.Errorf("exit code %d, want %d", code, exitIncomplete)
	}
	wantState(t, w.top(out), true, []string{report.ReasonTimeout})
}

// (d) resolve -db says it too.
func TestResolveDBSaysIncomplete(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	for _, c := range []struct {
		name       string
		extra      []string
		incomplete bool
		reasons    []string
	}{
		{"idx-ok", nil, false, []string{}},
		{"idx-timeout", []string{"-timeout", "1ns"}, true, []string{report.ReasonTimeout}},
	} {
		idx, _ := w.index(c.name, c.extra...)
		out, code := w.runCode("resolve", "-bookmarks", bm, "-db", idx)
		if code != 0 {
			t.Errorf("%s: exit code %d", c.name, code)
		}
		wantState(t, w.top(out), c.incomplete, c.reasons)
	}
}

// models coverage -db reads a saved database file: its output is a coverage, not an answer about reaching.
func TestCoverageReadsTheDB(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	idx, _ := w.index("idx")
	if _, code := w.runCode("models", "coverage", "-db", idx); code != 0 {
		t.Errorf("exit code %d", code)
	}
	// an old file is refused, as by "query -db"; -stale answers from it and says so, in both forms
	w.write("main/main.go", wsBase+"\nfunc Added() {}\n")
	if out, code := w.runCode("models", "coverage", "-db", idx); code != exitStale || len(out) != 0 {
		t.Errorf("an old file: exit code %d, output %s", code, out)
	}
	out, code := w.runCode("models", "coverage", "-db", idx, "-stale")
	var cov report.Coverage
	if err := json.Unmarshal(out, &cov); err != nil || code != 0 || !cov.Stale || len(cov.StaleReasons) == 0 {
		t.Errorf("-stale: exit code %d, output %s", code, out)
	}
	if out, _ := w.runCode("models", "coverage", "-db", idx, "-stale", "-yaml"); !strings.Contains(string(out), "# stale: true") {
		t.Errorf("-stale -yaml: %s", out)
	}
	if _, code := w.runCode("models", "coverage", "-stale", "./main"); code != 1 {
		t.Errorf("-stale without -db: exit code %d, want 1", code)
	}
}

// (f) A function that was cut by its own limit is in the answer of query now.
func TestQuerySaysFunctionLimits(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	out, code := w.runCode("query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-func-timeout", "1ns", "-sink", sinkSym, "./main")
	if code != exitIncomplete {
		t.Errorf("exit code %d, want %d", code, exitIncomplete)
	}
	wantState(t, w.top(out), true, []string{report.ReasonFuncTimeout})
}
