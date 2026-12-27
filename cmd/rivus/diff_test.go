package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

const diffLib = `package lib

func Source() string        { return "" }
func Sink(s string)         {}
func Clean(s string) string { return s }
`

const diffMain = `package main

import "example.com/tmp/lib"

func main() {
	a := lib.Source()
	b := lib.Source()
	lib.Sink(lib.Clean(a) + b)
}
`

// analyzeTo writes the output of analyze to a file beside the workspace.
func (w *workspace) analyzeTo(name string, incomplete bool, args ...string) string {
	w.t.Helper()
	path := w.out(name)
	if err := os.WriteFile(path, w.runAllowing(incomplete, append([]string{"analyze"}, args...)...), 0o644); err != nil {
		w.t.Fatal(err)
	}
	return path
}

func (w *workspace) diff(old, cur string) *report.Diff {
	w.t.Helper()
	var d report.Diff
	if err := json.Unmarshal(w.run("diff", old, cur), &d); err != nil {
		w.t.Fatal(err)
	}
	return &d
}

func TestDiffAfterAModelCutsAFlow(t *testing.T) {
	w := newWorkspace(t)
	w.write("lib/lib.go", diffLib)
	w.write("main/main.go", diffMain)
	w.write("pure.yaml", "model: test/pure\nlanguage: go\nbodies:\n  replaced_by_rows: [{function: example.com/tmp/lib.Clean}]\nentries:\n  - function: example.com/tmp/lib.Clean\n    moves: none\n")
	for _, detail := range []string{"snippet", "summary"} {
		before := w.analyzeTo("before-"+detail+".json", false, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-detail", detail, "./main")
		after := w.analyzeTo("after-"+detail+".json", false, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-rules", "pure.yaml", "-detail", detail, "./main")

		d := w.diff(before, after)
		if d.Summary != (report.DiffSummary{Removed: 1, Unchanged: 1}) || len(d.Sinks) != 1 {
			t.Fatalf("%s: summary %+v, %d sinks", detail, d.Summary, len(d.Sinks))
		}
		s := d.Sinks[0]
		if len(s.Removed) != 1 || s.Removed[0].Position.Line != 6 || len(s.Remaining) != 1 || s.Remaining[0].Position.Line != 7 || s.Sink.Position.Line != 8 {
			t.Errorf("%s: want the source of line 6 gone and that of line 7 left at the sink of line 8: %+v %+v", detail, s.Removed, s.Remaining)
		}
		if back := w.diff(after, before); back.Summary != (report.DiffSummary{Added: 1, Unchanged: 1}) {
			t.Errorf("%s: the other way round: %+v", detail, back.Summary)
		}
		if same := w.diff(before, before); same.Summary != (report.DiffSummary{Unchanged: 2}) || len(same.Sinks) != 0 || len(same.Warnings) != 0 || same.Work.AddsTotal.Delta != 0 || same.Work.AddsTotal.Old == 0 {
			t.Errorf("%s: a result against itself: %+v %v %+v", detail, same.Summary, same.Warnings, same.Work.AddsTotal)
		}
	}
	// -detail summary against the full output of one run says the same findings
	if d := w.diff(w.out("before-snippet.json"), w.out("before-summary.json")); d.Summary.Unchanged != 2 || len(d.Sinks) != 0 {
		t.Errorf("full against summary: %+v", d.Summary)
	}

	// a package that does not build leaves the result incomplete: that is said first
	w.write("broken/broken.go", "package broken\n\nfunc F() { undefined() }\n")
	stopped := w.analyzeTo("stopped.json", true, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	d := w.diff(w.out("before-snippet.json"), stopped)
	if len(d.Warnings) == 0 || !strings.HasPrefix(d.Warnings[0], "the NEW result is incomplete (unread_package:") {
		t.Errorf("warnings: %v", d.Warnings)
	}
}

func TestDiffRefusesWhatIsNotAResult(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	const stats = `"stats":{"adds_total":1,"reanalyses":0,"summary_elems":1},"summary":{"incomplete":false,"incomplete_reasons":[]}`
	good := file("good.json", `{"schema_version":"rivus.result/40","findings":[],`+stats+`}`)
	const place = `{"symbol":"a","position":{"file":"a.go","line":1,"column":1}}`
	finding := func(source, sink, more string) string {
		return `{"schema_version":"rivus.result/40","findings":[{"source":` + source + `,"sink":` + sink + more + `}],` + stats + `}`
	}
	for name, c := range map[string]struct{ content, want string }{
		"empty":         {"", "unexpected end"},
		"cut":           {`{"schema_version":"rivus.result/40","findings":[`, "unexpected end"},
		"two":           {`{} {}`, "after top-level value"},
		"query":         {`{"schema_version":"rivus.query/1","findings":[],` + stats + `}`, "rivus.query/1"},
		"nofindings":    {`{"schema_version":"rivus.result/40",` + stats + `}`, "no findings"},
		"nostats":       {`{"schema_version":"rivus.result/40","findings":[]}`, "stats.adds_total"},
		"nosummary":     {`{"schema_version":"rivus.result/40","findings":[],"stats":{"adds_total":1,"reanalyses":0,"summary_elems":1}}`, "summary.incomplete"},
		"version":       {`{"schema_version":"rivus.result/garbage","findings":[],` + stats + `}`, "not rivus.result/N"},
		"newer":         {`{"schema_version":"rivus.result/999","findings":[],` + stats + `}`, "newer than"},
		"noposition":    {finding(`{"symbol":"a"}`, place, ""), "without a position"},
		"nullposition":  {finding(place, `{"symbol":"b","position":null}`, ""), "without a position"},
		"otherposition": {finding(place, place, `,"other_sources":[{"symbol":"c","pos":{}}]`), "without a position"},
		"nullfinding":   {`{"schema_version":"rivus.result/40","findings":[null],` + stats + `}`, "findings[0]"},
		"emptyfinding":  {`{"schema_version":"rivus.result/40","findings":[{}],` + stats + `}`, "findings[0]"},
		"nosymbol":      {finding(`{"position":{}}`, place, ""), "no source or no sink"},
	} {
		for _, args := range [][]string{{good, file(name, c.content)}, {file(name, c.content), good}} {
			out, err := exec.Command(binary, append([]string{"diff"}, args...)...).CombinedOutput()
			if err == nil || !strings.Contains(string(out), c.want) || !strings.Contains(string(out), name) {
				t.Errorf("%s: %v %s", name, err, out)
			}
		}
	}
	// an older format is read
	older := file("older.json", `{"schema_version":"rivus.result/1","findings":[],`+stats+`}`)
	if out, err := exec.Command(binary, "diff", older, good).CombinedOutput(); err != nil || !strings.Contains(string(out), "differ in schema_version") {
		t.Errorf("older: %v %s", err, out)
	}
	for _, args := range [][]string{{"diff"}, {"diff", good}, {"diff", good, good, good}} {
		err := exec.Command(binary, args...).Run()
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != exitUsage {
			t.Errorf("%v: %v", args, err)
		}
	}
}
