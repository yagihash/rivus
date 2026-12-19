package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// The packs are the models of single libraries, loaded by what the project depends on. No pack ships yet, so a run says nothing about
// packs, and a flag that names one that does not exist is refused (with the names there are) rather than ignored.
func TestPackFlags(t *testing.T) {
	t.Parallel()
	ir := "../../testdata/ir/rust_reexport.jsonl"
	run := func(args ...string) (string, string, error) {
		cmd := exec.Command(binary, append([]string{"analyze", "-ir", ir}, args...)...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		return stdout.String(), stderr.String(), err
	}
	out, _, _ := run()
	var raw struct {
		Summary map[string]json.RawMessage `json:"summary"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw.Summary["packs"]; ok {
		t.Errorf("summary.packs is there with no pack to say: %s", raw.Summary["packs"])
	}
	for _, args := range [][]string{{"-rules", "builtin:nope"}, {"-rules-exclude", "builtin:nope"}} {
		_, stderr, err := run(args...)
		if err == nil || !strings.Contains(stderr, "no such pack") {
			t.Errorf("%v: err %v, stderr %q", args, err, stderr)
		}
	}
}
