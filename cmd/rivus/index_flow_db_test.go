package main

import (
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
)

// index -flow -db writes the same findings that the JSON index (-taint -o) holds for the same input, and the JSON is left alone.
func TestIndexFlowDBHoldsTheFindingsOfTheJSONIndex(t *testing.T) {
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
	tmp := t.TempDir()
	js := filepath.Join(tmp, "i.json")
	jdb := filepath.Join(tmp, "j.db")
	fdb := filepath.Join(tmp, "f.db")
	runIn(t, binary, dir, nil, "index", "-taint", "-o", js, "-graph", jdb, "./...")
	runIn(t, binary, dir, nil, "index", "-flow", "-db", fdb, "./...")

	rep, err := report.Load(js)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) == 0 {
		t.Fatal("the fixture has no finding: the test compares nothing")
	}
	var want []string
	for _, f := range rep.Findings {
		want = append(want, f.ID+" "+f.Category+" "+f.Source.ID+" "+f.Sink.ID)
	}
	d, err := graphdb.Open(fdb)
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
	var have []string
	for _, f := range got.Findings {
		have = append(have, f.ID+" "+f.Category+" "+f.Source.ID+" "+f.Sink.ID)
	}
	sort.Strings(want)
	sort.Strings(have)
	if !reflect.DeepEqual(want, have) {
		t.Errorf("findings differ:\njson: %v\ndb:   %v", want, have)
	}
}
