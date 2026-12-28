package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// A value that a function is given, put by a model under a constant key (`to: recv[arg0]`) and read back by the same key
// (`from: recv[arg0]`), is found as a local value is; a read of another key is not. A function whose name ends in F has a
// finding, one that ends in C has none.
func TestParameterThroughReceiverCell(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module ex\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "kv", "kv.go"), `package kv

type M struct{ x any }

func (m *M) Put(k, v string)     { panic("replaced") }
func (m *M) Get(k string) string { panic("replaced") }
`)
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"ex/kv"
)

func sameKeyF(v string)  { m := &kv.M{}; m.Put("a", v); exec.Command(m.Get("a")).Run() }
func otherKeyC(v string) { m := &kv.M{}; m.Put("a", v); exec.Command(m.Get("b")).Run() }

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		sameKeyF(r.FormValue("a"))
		otherKeyC(r.FormValue("a"))
	})
}
`)
	rules := filepath.Join(t.TempDir(), "kv.yaml")
	write(t, rules, `model: test/kv
language: go
library: {module: ex}
bodies:
  default: replaced_by_rows
  packages: [ex/kv]
  reason: test
entries:
  - function: (*ex/kv.M).Put
    moves: [{from: arg1, to: "recv[arg0]"}]
  - function: (*ex/kv.M).Get
    moves: [{from: "recv[arg0]", to: result}]
`)
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-rules", rules, "./...")
	var r struct {
		Findings []struct {
			Sink struct {
				Func string `json:"func"`
			} `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got []string
	for _, f := range r.Findings {
		got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:])
	}
	sort.Strings(got)
	if !slices.Equal(got, []string{"sameKeyF"}) {
		t.Errorf("sinks with a finding: %v, want sameKeyF alone", got)
	}
}
