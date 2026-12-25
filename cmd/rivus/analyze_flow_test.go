package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// The count of findings names the flows only when findings share one.
func TestFindingsCount(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		flows []string
		want  string
	}{
		{[]string{"fl:a", "fl:b"}, "2 findings"},
		{[]string{"fl:a", "fl:a"}, "2 findings (1 flows)"},
	} {
		var findings []*taint.Finding
		for _, id := range c.flows {
			findings = append(findings, &taint.Finding{Flow: id})
		}
		if got := findingsCount(findings); got != c.want {
			t.Errorf("findingsCount(%v) = %q, want %q", c.flows, got, c.want)
		}
	}
}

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
		code, _, stderr := runEmptyIn(t, dir, nil, "index", "-flow", "-rules", "rules.yaml", "-db", filepath.Join(t.TempDir(), "i.db"), "./...")
		if code != 0 || !strings.Contains(stderr, "wrote 3 findings (2 flows) and ") {
			t.Errorf("index -flow: exit code %d, stderr %s", code, stderr)
		}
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
