package main

import "testing"

// The sites of a function are numbered in the order of the names that //line directives give, so that their IDs do not
// depend on what is shown as their place: here the order of the names is the reverse of the order in the file.
func TestLineDirectivesKeepIDsAndShowTheFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"go.mod": "module ex/ids\n\ngo 1.22\n", "a.go": `package main

import (
	"net/http"
	"os/exec"
)

func h(w http.ResponseWriter, r *http.Request) {
//line z.y:10
	exec.Command(r.FormValue("a")).Run()
//line b.y:20
	exec.Command(r.FormValue("b")).Run()
}

func main() { http.HandleFunc("/", h) }
`})
	rep := analyzeBinary(t, dir, "./...")
	got := map[string]int{}
	for _, f := range rep.Findings {
		if f.Sink.Position.File != "a.go" {
			t.Errorf("%s: sink in %s", f.ID, f.Sink.Position.File)
		}
		got[f.ID] = f.Sink.Position.Line
	}
	// the IDs that the order of the directives' names gives
	want := map[string]int{"f1:fb759175315402d56696": 10, "f1:f3823fc4bc134de807e7": 12}
	if len(got) != len(want) {
		t.Fatalf("findings: %v", got)
	}
	for id, line := range want {
		if got[id] != line {
			t.Errorf("%s is at line %d, want %d (%v)", id, got[id], line, got)
		}
	}
}
