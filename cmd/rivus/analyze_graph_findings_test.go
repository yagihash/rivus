package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
)

// checkFindingsInGraph runs analyze -db and compares what the file holds with the report of the same run, read from stdout: the
// findings (as JSON, whole), the uncertainties, and the state of the run. It reads nothing but the report and the graph file.
func checkFindingsInGraph(t *testing.T, dir string, args ...string) *report.Report {
	t.Helper()
	db := filepath.Join(t.TempDir(), "g.db")
	out := runIn(t, binary, dir, nil, append([]string{"analyze", "-sites", "-db", db}, args...)...)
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
	got, err := d.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	sameAsReport(t, &rep, got)
	sameAnswers(t, dir, &rep, out, db)

	// writing them again leaves the same rows
	if err := graphdb.WriteFindings(db, got); err != nil {
		t.Fatal(err)
	}
	d2, err := graphdb.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	again, err := d2.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	if asJSON(t, got) != asJSON(t, again) {
		t.Error("a second WriteFindings changed the rows")
	}
	return &rep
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

// A sink that several handlers reach has other sources: they come back from the file too.
func TestFindingsInGraphOtherSources(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
)

func run(c string) { exec.Command("sh", "-c", c).Run() }

func a(w http.ResponseWriter, r *http.Request) { run(r.URL.Query().Get("a")) }
func b(w http.ResponseWriter, r *http.Request) { run(r.URL.Query().Get("b")) }
func c(w http.ResponseWriter, r *http.Request) { run(r.FormValue("c")) }

func main() { http.HandleFunc("/a", a); http.HandleFunc("/b", b); http.HandleFunc("/c", c); http.ListenAndServe(":0", nil) }
`)
	rep := checkFindingsInGraph(t, dir, "./...")
	for _, f := range rep.Findings {
		if len(f.OtherSources) > 0 {
			return
		}
	}
	t.Error("no finding of the fixture has other sources: the test compares nothing of them")
}

// A path through an interface with several implementations, and through a call that no model covers, carries notes: on the finding and
// on its steps. They come back from the file as the report has them.
func TestFindingsInGraphNotes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
	"reflect"
)

type runner interface{ Run(c string) }
type a struct{}
type b struct{}

func (a) Run(c string) { exec.Command("sh", "-c", c).Run() }
func (b) Run(c string) {}

func h(w http.ResponseWriter, r *http.Request) {
	var x runner = a{}
	if r.URL.Path == "/b" {
		x = b{}
	}
	v := reflect.ValueOf(r.URL.Query().Get("c"))
	x.Run(v.String())
}

func main() { http.HandleFunc("/", h); http.ListenAndServe(":0", nil) }
`)
	rep := checkFindingsInGraph(t, dir, "./...")
	var onFinding, onStep int
	for _, f := range rep.Findings {
		onFinding += len(f.Uncertainties) + len(f.ReferenceNotes)
		for _, p := range f.Paths {
			for _, s := range p.StepList() {
				onStep += len(s.Notes) + len(s.ReferenceNotes)
			}
		}
	}
	if onFinding == 0 || onStep == 0 {
		t.Errorf("the fixture has %d notes on its findings and %d on its steps: the test compares nothing of them", onFinding, onStep)
	}
}

// A flow through a package variable has shared_state, and every finding has the models of its ends.
func TestFindingsInGraphSharedStateAndModels(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
)

var last string

func set(w http.ResponseWriter, r *http.Request) { last = r.URL.Query().Get("c") }
func use(w http.ResponseWriter, r *http.Request) { exec.Command("sh", "-c", last).Run() }

func main() { http.HandleFunc("/set", set); http.HandleFunc("/use", use); http.ListenAndServe(":0", nil) }
`)
	rep := checkFindingsInGraph(t, dir, "./...")
	var shared, models, stepModel bool
	for _, f := range rep.Findings {
		shared = shared || len(f.SharedState) > 0
		models = models || len(f.Models) > 0
		for _, p := range f.Paths {
			for _, s := range p.StepList() {
				stepModel = stepModel || s.Model != nil
			}
		}
	}
	if !shared || !models || !stepModel {
		t.Errorf("the fixture has shared_state: %v, models: %v, a model on a step: %v: the test compares nothing of them", shared, models, stepModel)
	}
}

// A call whose outcome depends on a value the caller passes has conditional nodes, with the tracing of the value (the case "guard" of the
// engine's tests).
func TestFindingsInGraphConditionalNodes(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.Abs("../../testdata/go")
	rules := filepath.Join(dir, "rules.yaml")
	rep := checkFindingsInGraph(t, dir, "-rules", rules, "-rules", rulesOf(rules), "-no-project-rules", "./cases/guard/...")
	var nodes, provenance bool
	for _, f := range rep.Findings {
		nodes = nodes || len(f.ConditionalNodes) > 0
		for _, c := range f.ConditionalNodes {
			provenance = provenance || c.Provenance != nil
		}
	}
	if !nodes || !provenance {
		t.Errorf("the case has conditional nodes: %v, with provenance: %v: the test compares nothing of them", nodes, provenance)
	}
}

func TestFindingsInGraphDart(t *testing.T) {
	t.Parallel()
	stream := dartSampleStream(t)
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules, _ := filepath.Abs("../../extractor/dart/test/sample/rules.yaml")
	checkFindingsInGraph(t, dir, "-ir", irFile, "-rules", rules, "-rules", rulesOf(rules), "-no-project-rules")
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
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules, _ := filepath.Abs("../../extractor/rust/test/sample/rules.yaml")
	checkFindingsInGraph(t, dir, "-ir", irFile, "-rules", rules, "-rules", rulesOf(rules), "-no-project-rules")
}

func TestFindingsInGraphGuardedBy(t *testing.T) {
	t.Parallel()
	rep := checkFindingsInGraph(t, filepath.Join("..", "..", "testdata", "go"), "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-no-project-rules", "./cases/guardedby")
	for _, f := range rep.Findings {
		if len(f.GuardedBy) > 0 {
			return
		}
	}
	t.Error("the fixture has no finding with a check: the test compares no guarded_by")
}
