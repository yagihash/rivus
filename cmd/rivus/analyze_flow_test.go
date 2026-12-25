package main

import (
	"path/filepath"
	"testing"
)

// The findings over one source and one sink share flow whatever their category, another place gives another number, and the
// number is the same in another run over a copy of the project in another directory.
func TestFindingFlow(t *testing.T) {
	t.Parallel()
	run := func() (flows map[string][]string, findings, total int) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
		write(t, filepath.Join(dir, "main.go"), `package main

import "net/http"

func first(a, b string)  {}
func second(a string) {}

func h(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query().Get("c")
	first(v, v)
	second(v)
}

func main() { http.HandleFunc("/", h); http.ListenAndServe(":0", nil) }
`)
		write(t, filepath.Join(dir, "rules.yaml"), `sinks:
  - symbol: example.com/c.first
    args: [0]
    category: command_injection
    accepts: [user_input]
  - symbol: example.com/c.first
    args: [1]
    category: path_traversal
    accepts: [user_input]
  - symbol: example.com/c.second
    args: [0]
    category: command_injection
    accepts: [user_input]
`)
		rep := checkFindingsInGraph(t, dir, "-rules", "rules.yaml", "./...")
		flows = map[string][]string{}
		for _, f := range rep.Findings {
			flows[f.Flow] = append(flows[f.Flow], f.Sink.Symbol+" "+f.Category)
		}
		return flows, rep.Summary.Findings, rep.Summary.Flows
	}
	flows, findings, total := run()
	if findings != 3 || total != 2 || len(flows) != 2 {
		t.Fatalf("findings %d, flows %d, by flow %v: want 3 findings in 2 flows", findings, total, flows)
	}
	for id, f := range flows {
		if len(id) == 0 || (len(f) == 2 && f[0] == f[1]) {
			t.Errorf("flow %q holds %v", id, f)
		}
	}
	again, _, _ := run()
	for id := range flows {
		if len(again[id]) != len(flows[id]) {
			t.Errorf("flow %q is not the same in another run: %v, then %v", id, flows, again)
		}
	}
}
