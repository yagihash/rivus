package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What rivus says of a holdout program is read as totals only: no row of it, and nothing that tells one row from another (name, place, reason, mixed
// kind), is in the TSVs (the CI log lists rows from them), programs.json, the summary or the lines of the ratchet. A program that is not held out keeps all
// of it.
func TestProgramsHoldoutIsTotalsOnly(t *testing.T) {
	flow := func(name, id string, isFlow bool, c Class, reason string, mixed ...string) ProgRow {
		return ProgRow{Row: Row{Lang: "go", Truth: Truth{ID: id, Func: id + "_func", Source: Pos{id + "_source.go", 1, 1}, Sink: Pos{id + "_sink.go", 2, 2}, Flow: isFlow}, Class: c, Mixed: mixed}, Name: name, Reason: reason}
	}
	call := func(name, file string) ProgCallRow {
		return ProgCallRow{Name: name, CallRow: CallRow{Lang: "go", Site: Pos{file, 3, 3}, Callee: file + "_callee", Class: CallSilentMiss}}
	}
	results := func(held Class) []progResult {
		return []progResult{{Lang: "go", Holdout: []string{"sheet"},
			Rows: []ProgRow{
				flow("open", "open-row", true, SilentMiss, ""),
				flow("open", "open-control", false, FalsePositive, "other-field", "dynamic_dispatch@open.go:1:1"),
				flow("sheet", "held-row", true, held, ""),
				flow("sheet", "held-control", false, FalsePositive, "dead-branch", "container_element_imprecision@held.go:1:1"),
			},
			Calls: []ProgCallRow{call("open", "open.go"), call("sheet", "held.go")},
		}}
	}
	dir := t.TempDir()
	write := func(name string, held Class) (path string, outputs map[string]string) {
		r := results(held)
		j := countPrograms(r, true)
		outputs = map[string]string{}
		for n, f := range map[string]func(*bytes.Buffer) error{
			"tsv":       func(b *bytes.Buffer) error { return WriteProgTSV(b, r) },
			"calls-tsv": func(b *bytes.Buffer) error { return WriteProgCallsTSV(b, r) },
			"json":      func(b *bytes.Buffer) error { return WriteProgJSON(b, j) },
			"summary":   func(b *bytes.Buffer) error { return WriteProgSummary(b, j) },
		} {
			var b bytes.Buffer
			if err := f(&b); err != nil {
				t.Fatal(err)
			}
			outputs[n] = b.String()
		}
		path = filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(outputs["json"]), 0o644); err != nil {
			t.Fatal(err)
		}
		return path, outputs
	}
	before, outputs := write("before.json", Match)
	for n, out := range outputs {
		for _, secret := range []string{"held-", "held.go", "dead-branch", "container_element_imprecision"} {
			if strings.Contains(out, secret) {
				t.Errorf("%s holds %q of the holdout:\n%s", n, secret, out)
			}
		}
	}
	for n, want := range map[string]string{"tsv": "open-row", "calls-tsv": "open.go:3:3", "json": "other-field", "summary": "dynamic_dispatch"} {
		if !strings.Contains(outputs[n], want) {
			t.Errorf("%s lacks %q of the program that is not held out:\n%s", n, want, outputs[n])
		}
	}

	baseline := filepath.Join(dir, "baseline")
	ratchet := func(counts string, more ...string) (string, int) {
		var out, errOut bytes.Buffer
		code := programsRatchetMain(append([]string{"-counts", counts, "-baseline", baseline}, more...), &out, &errOut)
		return out.String() + errOut.String(), code
	}
	if out, code := ratchet(before, "-update"); code != 0 {
		t.Fatalf("-update: exit %d\n%s", code, out)
	}
	after, _ := write("after.json", SilentMiss)
	out, code := ratchet(after, "-langs", "go")
	if code == 0 || !strings.Contains(out, "go/sheet flow: silent_miss 0 -> 1 (worse)") {
		t.Errorf("exit %d, want the count of the holdout that got worse:\n%s", code, out)
	}
	for _, secret := range []string{"held-", "held.go", "dead-branch"} {
		if strings.Contains(out, secret) {
			t.Errorf("the ratchet prints %q of the holdout:\n%s", secret, out)
		}
	}
}
