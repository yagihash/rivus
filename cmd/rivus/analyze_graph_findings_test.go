package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/report"
)

// checkFindingsInGraph runs analyze -graph and compares what the file holds of the findings (id, rule, the sites, each step's kind, position
// and description) and of the uncertainties with the report of the same run. It reads nothing but the report on stdout and the graph file.
func checkFindingsInGraph(t *testing.T, dir string, args ...string) {
	t.Helper()
	db := filepath.Join(t.TempDir(), "g.db")
	out := runIn(t, binary, dir, nil, append([]string{"analyze", "-graph", db}, args...)...)
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("the report is not JSON: %v", err)
	}
	if len(rep.Findings) == 0 {
		t.Fatal("the fixture has no finding: the test compares nothing")
	}
	d, err := graphdb.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if !d.HasFindings() {
		t.Fatal("the file does not say that the findings were written")
	}
	got, err := d.Findings()
	if err != nil {
		t.Fatal(err)
	}
	type step struct {
		Path, Seq int
		Pos       ir.Position
		Desc      string
	}
	type fnd struct {
		ID, Rule, Source, Sink string
		Steps                  []step
	}
	var want, have []fnd
	for _, f := range rep.Findings {
		w := fnd{ID: f.ID, Rule: f.Category, Source: f.Source.ID, Sink: f.Sink.ID}
		for pi := range f.Paths {
			for i, s := range f.Paths[pi].StepList() {
				p := s.Position
				p.Offset = 0
				w.Steps = append(w.Steps, step{pi, i, p, s.Desc})
			}
		}
		want = append(want, w)
	}
	for _, f := range got {
		h := fnd{ID: f.ID, Rule: f.Rule, Source: f.SourceSite, Sink: f.SinkSite}
		for _, s := range f.Steps {
			h.Steps = append(h.Steps, step{s.Path, s.Seq, s.Pos, s.Desc})
		}
		have = append(have, h)
	}
	sortBy := func(x []fnd) {
		for i := range x {
			for j := i + 1; j < len(x); j++ {
				if x[j].ID < x[i].ID {
					x[i], x[j] = x[j], x[i]
				}
			}
		}
	}
	sortBy(want)
	sortBy(have)
	if !reflect.DeepEqual(want, have) {
		t.Errorf("findings of the file differ from the report:\nreport: %+v\nfile:   %+v", want, have)
	}

	// the file keeps the file, the line and the column of a position, not its byte offset
	type unc struct {
		Kind, Finding string
		Pos           ir.Position
	}
	noOff := func(p ir.Position) ir.Position { p.Offset = 0; return p }
	count := map[unc]int{}
	for _, u := range rep.Uncertainties {
		count[unc{u.Kind, "", noOff(u.Position)}]++
	}
	for _, f := range rep.Findings {
		for _, u := range f.Uncertainties {
			count[unc{u.Kind, f.ID, noOff(u.Position)}]++
		}
	}
	us, err := d.Uncertainties()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range us {
		count[unc{u.Kind, u.Finding, noOff(u.Pos)}]--
	}
	for k, n := range count {
		if n != 0 {
			t.Errorf("uncertainty %+v: the report has %d more than the file", k, n)
		}
	}

	// writing them again leaves the same rows
	if err := graphdb.WriteFindings(db, &graphdb.Findings{Findings: rep.Findings, Uncertainties: rep.Uncertainties}); err != nil {
		t.Fatal(err)
	}
	d2, err := graphdb.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	again, err := d2.Findings()
	if err != nil {
		t.Fatal(err)
	}
	us2, err := d2.Uncertainties()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, again) || !reflect.DeepEqual(us, us2) {
		t.Error("a second WriteFindings changed the rows")
	}
}

func TestFindingsInGraphGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
)

func h(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", r.URL.Query().Get("c")).Run()
}

func main() { http.HandleFunc("/", h); http.ListenAndServe(":0", nil) }
`)
	checkFindingsInGraph(t, dir, "./...")
}

func TestFindingsInGraphDart(t *testing.T) {
	t.Parallel()
	stream := dartSampleStream(t)
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	os.WriteFile(irFile, stream, 0o644)
	rules, _ := filepath.Abs("../../extractor/dart/test/sample/rules.yaml")
	checkFindingsInGraph(t, dir, "-ir", irFile, "-rules", rules, "-no-project-rules")
}

func TestFindingsInGraphRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	root, _ := filepath.Abs("../../extractor/rust/test/sample")
	stream, err := exec.Command(bin, root).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	os.WriteFile(irFile, stream, 0o644)
	rules, _ := filepath.Abs("../../extractor/rust/test/sample/rules.yaml")
	checkFindingsInGraph(t, dir, "-ir", irFile, "-rules", rules, "-no-project-rules")
}
