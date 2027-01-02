package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The file of the per-function sizes adds up to the totals of stats, the most work first, and asking for it changes nothing of the report.
func TestFuncSizesAddUpToTheStats(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "funcs.json")
	run := func(env ...string) []byte {
		cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-detail", "summary", "./...")
		cmd.Stdin = noInput()
		cmd.Dir = filepath.Join(testutil.Testdata(), "..", "scc")
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	with := run(funcSizesEnv + "=" + path)
	if without, got := stable(t, run()), stable(t, with); !bytes.Equal(without, got) {
		t.Errorf("the report changed:\n%s", firstDifference(without, got))
	}
	var rep struct {
		Stats struct {
			Adds  int64 `json:"adds_total"`
			Elems int   `json:"summary_elems"`
			Sinks int   `json:"summary_sink_reaches"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(with, &rep); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Functions []struct {
			Func  string `json:"func"`
			Adds  int64  `json:"adds"`
			Elems int    `json:"summary_elems"`
			Sinks int    `json:"summary_sink_reaches"`
		} `json:"functions"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	var adds int64
	elems, sinks := 0, 0
	seen := map[string]bool{}
	for i, f := range file.Functions {
		if f.Func == "" || seen[f.Func] {
			t.Errorf("row %d: the name %q is empty or twice", i, f.Func)
		}
		seen[f.Func] = true
		if i > 0 && f.Adds > file.Functions[i-1].Adds {
			t.Errorf("row %d: not the most work first", i)
		}
		adds, elems, sinks = adds+f.Adds, elems+f.Elems, sinks+f.Sinks
	}
	if adds == 0 || elems == 0 || sinks == 0 {
		t.Fatalf("nothing to check: adds %d, elems %d, sink reaches %d", adds, elems, sinks)
	}
	if adds != rep.Stats.Adds || elems != rep.Stats.Elems || sinks != rep.Stats.Sinks {
		t.Errorf("the rows add up to %d/%d/%d, stats has %d/%d/%d", adds, elems, sinks, rep.Stats.Adds, rep.Stats.Elems, rep.Stats.Sinks)
	}
}
