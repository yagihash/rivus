package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The version of a result does not go up for a field or a value of a kind that is added, so diff reads a result of its own version that has
// fields and values it does not know.
func TestDiffReadsWhatItDoesNotKnow(t *testing.T) {
	dir := t.TempDir()
	// X stands for the value of every enumeration; "later" is a key that no version has.
	const result = `{"schema_version":"VERSION","later":{"a":[1]},
"findings":[{"later":1,"reachability":"X","category":"c",
"source":{"symbol":"s","func":"f","position":{"file":"a.go","line":1,"column":1,"later":1},"later":1},
"sink":{"symbol":"k","func":"f","position":{"file":"a.go","line":2,"column":1}},
"paths":[{"later":1,"steps":[{"later":1,"func":"f","position":{"file":"a.go","line":1,"column":1},"model":{"symbol":"s","role":"X","origin":"X","later":1}}]}],
"uncertainties":[{"kind":"X","attributable_to":"X","later":1,"position":{"file":"a.go","line":1,"column":1}}],
"conditional_nodes":[{"kind":"X","later":1}]}],
"uncertainties":[{"kind":"X","attributable_to":"X","later":1}],
"stats":{"later":1,"adds_total":1,"reanalyses":0,"summary_elems":1},
"summary":{"later":{},"incomplete":true,"incomplete_reasons":["X"],"go_version":{"match":"X"},"extractor":[{"lang":"go","match":"X"}]}}`
	file := func(name, value string) string {
		content := strings.NewReplacer("VERSION", report.SchemaVersion, `"X"`, `"`+value+`"`).Replace(result)
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	old, cur := file("old.json", "value_one"), file("new.json", "value_two")
	out, err := exec.Command(binary, "diff", old, cur).Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	var d report.Diff
	if err := json.Unmarshal(out, &d); err != nil {
		t.Fatal(err)
	}
	// the values are read as they are: they are compared, and said in a warning
	if d.Summary.Changed != 1 || d.Summary.Added+d.Summary.Removed != 0 || len(d.Sinks) != 1 {
		t.Fatalf("%s", out)
	}
	if got := strings.Join(d.Sinks[0].Changed[0].Differs, ","); got != "conditional_nodes,notes,path,reachability" {
		t.Errorf("differs: %s", got)
	}
	if !strings.Contains(strings.Join(d.Warnings, "\n"), "value_two") {
		t.Errorf("warnings: %v", d.Warnings)
	}
}
