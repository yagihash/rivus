package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/runlimit"
	"github.com/yagihash/rivus/internal/taint"
)

// threeFlows is a module whose analysis finds three flows.
func threeFlows(t *testing.T) string {
	t.Helper()
	return writeFiles(t, map[string]string{
		"go.mod": "module written\n\ngo 1.27\n",
		"rules.yaml": `model: test/written
language: go
entries:
  - extend: os.Getenv
    add:
      value_from: [{label: http.request, at: result}]
`,
		"a.go": `package main

import (
	"os"
	"os/exec"
)

func main() {
	exec.Command(os.Getenv("A")).Run()
	exec.Command(os.Getenv("B")).Run()
	exec.Command(os.Getenv("C")).Run()
}
`,
	})
}

var writeLimits = []struct {
	flags  []string
	reason string
}{
	{[]string{"-timeout", "1h"}, report.ReasonTimeout},
	{[]string{"-stop-memory", "64GiB"}, report.ReasonMemory},
}

// A limit that is reached while the findings are written into the JSON leaves the ones written so far, and the document
// says how many are missing.
func TestStoppedWhileWritingTheReport(t *testing.T) {
	t.Parallel()
	dir := threeFlows(t)
	full := runPartial(t, dir, nil, "./...")
	if full.code != 0 || len(full.findings) != 3 {
		t.Fatalf("complete run: exit %d, findings %v\n%s", full.code, full.findings, full.stderr)
	}
	for _, limit := range writeLimits {
		args := append(slices.Clone(limit.flags), "./...")
		for n := 1; n < 3; n++ {
			env := []string{"RIVUS_INTERNAL_STOP_AFTER_WRITTEN=" + strconv.Itoa(n)}
			r := runPartial(t, dir, env, args...)
			if r.code != exitIncomplete || !slices.Equal(r.summary.IncompleteReasons, []string{limit.reason}) || !slices.Equal(r.findings, full.findings[:n]) || r.summary.Findings != 3 {
				t.Errorf("%s after %d findings: exit %d, reasons %v, findings %v of %d\n%s", limit.reason, n, r.code, r.summary.IncompleteReasons, r.findings, r.summary.Findings, r.stderr)
			}
			want := fmt.Sprintf("%d of 3 findings were not written into the report", 3-n)
			if details := depthLimitDetails(t, dir, env, args...); !slices.ContainsFunc(details, func(d string) bool { return strings.Contains(d, want) }) {
				t.Errorf("%s after %d findings: no note %q in %q", limit.reason, n, want, details)
			}
		}
		// a limit that is reached only once the last finding is written has left nothing out
		r := runPartial(t, dir, []string{"RIVUS_INTERNAL_STOP_AFTER_WRITTEN=3"}, args...)
		if r.code != 0 || r.summary.Incomplete || !slices.Equal(r.findings, full.findings) {
			t.Errorf("%s after all findings: exit %d, reasons %v, findings %v\n%s", limit.reason, r.code, r.summary.IncompleteReasons, r.findings, r.stderr)
		}
	}
}

// A limit that is reached while the findings are written into a graph file leaves the ones written so far in it, and the
// file and the report of the run say that the run is not complete. The same run again leaves the same file.
func TestStoppedWhileWritingTheGraphFile(t *testing.T) {
	t.Parallel()
	dir := threeFlows(t)
	for _, limit := range writeLimits {
		db := filepath.Join(t.TempDir(), "g.db")
		args := append(slices.Clone(limit.flags), "-db", db, "./...")
		env := []string{"RIVUS_INTERNAL_STOP_AFTER_STORED=1"}
		for range 2 {
			r := runPartial(t, dir, env, args...)
			if r.code != exitIncomplete || !slices.Equal(r.summary.IncompleteReasons, []string{limit.reason}) || len(r.findings) != 3 {
				t.Errorf("%s: exit %d, reasons %v, findings %v\n%s", limit.reason, r.code, r.summary.IncompleteReasons, r.findings, r.stderr)
			}
			if note := "rivus: 2 of 3 findings were not written into the graph file"; !strings.Contains(r.stderr, note) {
				t.Errorf("%s: stderr has no %q:\n%s", limit.reason, note, r.stderr)
			}
			saved := savedAnswer(t, dir, db)
			if len(saved.Findings) != 1 || !saved.Incomplete || !slices.Equal(saved.IncompleteReasons, []string{limit.reason}) {
				t.Errorf("%s: the file has %d findings, incomplete %v %v", limit.reason, len(saved.Findings), saved.Incomplete, saved.IncompleteReasons)
			}
		}
	}
}

// A writing that begins after the line of -stop-memory has the shorter grace, and the findings left when it is over are
// counted in a note.
func TestWritingAfterTheMemoryLineHasAShorterGrace(t *testing.T) {
	t.Parallel()
	clock := withRun(analyzeOpts{})
	clock.deadline = time.Now().Add(-time.Second)
	if g := clock.writeGrace(); g != runlimit.Grace {
		t.Errorf("-timeout alone: grace %v, want %v", g, runlimit.Grace)
	}
	o := withRun(analyzeOpts{})
	o.memStop = &memoryStop{Bytes: 1 << 40}
	o.memStop.check(o.memStop.Bytes)
	if g := o.writeGrace(); g != runlimit.MemoryGrace {
		t.Errorf("after the memory line: grace %v, want %v", g, runlimit.MemoryGrace)
	}

	o.memWriteGrace = -time.Second // over before the first finding
	res := &report.QueryResult{Findings: []*taint.Finding{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	var out bytes.Buffer
	if err := o.writeResult(&out, res); err != nil {
		t.Fatal(err)
	}
	var got report.QueryResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out.Bytes())
	}
	want := "3 of 3 findings were not written into the report"
	if len(got.Findings) != 0 || !got.Incomplete || !slices.Equal(got.IncompleteReasons, []string{report.ReasonMemory}) ||
		!slices.ContainsFunc(got.Notes, func(n string) bool { return strings.Contains(n, want) }) {
		t.Errorf("findings %d, incomplete %v %v, notes %q", len(got.Findings), got.Incomplete, got.IncompleteReasons, got.Notes)
	}

	rep := &report.Report{Findings: res.Findings}
	rep.Summary.Program.ByKind, rep.Summary.Program.ByAttribution = map[string]int{}, map[string]int{}
	if err := o.writeResult(io.Discard, rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Uncertainties) != 1 || rep.Uncertainties[0].Kind != taint.KindDepthLimit || !strings.Contains(rep.Uncertainties[0].Detail, want) {
		t.Errorf("uncertainties %+v", rep.Uncertainties)
	}
}

// A line of -stop-memory that the first sample of the writing's own monitor finds was reached before the writing: it has
// the short grace.
func TestWritingThatFindsTheMemoryLineHasTheShorterGrace(t *testing.T) {
	t.Parallel()
	o := withRun(analyzeOpts{memWriteGrace: -time.Second})
	o.memStop = &memoryStop{Bytes: 1}
	var out bytes.Buffer
	if err := o.writeResult(&out, &report.QueryResult{Findings: []*taint.Finding{{ID: "a"}, {ID: "b"}}}); err != nil {
		t.Fatal(err)
	}
	var got report.QueryResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out.Bytes())
	}
	if len(got.Findings) != 0 || !got.Incomplete {
		t.Errorf("findings %d, incomplete %v, notes %q", len(got.Findings), got.Incomplete, got.Notes)
	}
}

// However much of the minute of the last guard the building and the writing before took, the report is still written:
// the graph file has its findings no later than a time counted from the line of -stop-memory, the report later than that,
// and a writing that comes too late leaves its findings out and says so.
func TestWritingsEndAtTheirTimeAfterTheMemoryLine(t *testing.T) {
	t.Parallel()
	dir := threeFlows(t)
	db := filepath.Join(t.TempDir(), "g.db")
	if r := runPartial(t, dir, nil, "-db", db, "./..."); r.code != 0 {
		t.Fatalf("exit %d\n%s", r.code, r.stderr)
	}
	stoppedAgo := func(ago time.Duration) *analyzeOpts {
		o := withRun(analyzeOpts{graphPath: db})
		o.memStop = &memoryStop{Bytes: 1 << 40}
		o.memStop.check(o.memStop.Bytes)
		at := time.Now().Add(-ago)
		o.memStop.lineAt.Store(&at)
		return o
	}
	newReport := func() *report.Report {
		rep := &report.Report{Findings: []*taint.Finding{{ID: "a"}, {ID: "b"}}}
		rep.Summary.Program.ByKind, rep.Summary.Program.ByAttribution = map[string]int{}, map[string]int{}
		return rep
	}
	for _, c := range []struct {
		ago              time.Duration
		stored, reported int
	}{
		{ago: 0, stored: 2, reported: 2},
		{ago: runlimit.StoreWithin + time.Second, stored: 0, reported: 2},
		{ago: runlimit.ReportWithin + time.Second, stored: 0, reported: 0},
	} {
		o := stoppedAgo(c.ago)
		rep := newReport()
		if err := o.writeFindings(rep); err != nil {
			t.Fatal(err)
		}
		if got := 2 - o.unstored; got != c.stored {
			t.Errorf("%v after the line: %d findings in the graph file, want %d", c.ago, got, c.stored)
		}
		var out bytes.Buffer
		if err := o.writeResult(&out, newReport()); err != nil {
			t.Fatal(err)
		}
		var got report.Report
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("output is not JSON: %v\n%s", err, out.Bytes())
		}
		if len(got.Findings) != c.reported || got.Summary.Incomplete != (c.reported < 2) {
			t.Errorf("%v after the line: %d findings in the report (incomplete %v), want %d", c.ago, len(got.Findings), got.Summary.Incomplete, c.reported)
		}
	}
}

// savedAnswer is what the graph file db holds of the findings.
func savedAnswer(t *testing.T, dir, db string) report.QueryResult {
	t.Helper()
	cmd := exec.Command(binary, "query", "-db", db, "-sink", "os/exec.Command")
	cmd.Stdin, cmd.Dir, cmd.Env = noInput(), dir, os.Environ()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	var res report.QueryResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	return res
}
