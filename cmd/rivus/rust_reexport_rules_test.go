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

// The rules name a function by the path that its crate shows (`lib::source`, a `pub use` of `lib::inner::source`), and the extractor names
// it by where it is defined and writes the alias. The rules meet the program by the aliases (testdata/ir/rust_reexport.jsonl is made so):
// the flow is found. Without the aliases the names differ, as they did, and nothing is found.
func TestRulesThatNameTheReexportMeetTheDefinition(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		aliases bool
		want    int
	}{{"with aliases", true, 1}, {"without aliases", false, 0}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile("../../testdata/ir/rust_reexport.jsonl")
			if err != nil {
				t.Fatal(err)
			}
			text := string(src)
			if !c.aliases {
				var kept []string
				for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
					if !strings.Contains(l, `"type_alias"`) {
						kept = append(kept, l)
					}
				}
				text = strings.Join(kept, "\n") + "\n"
			}
			ir := filepath.Join(t.TempDir(), "p.jsonl")
			write(t, ir, text)
			out, err := exec.Command(binary, "analyze", "-ir", ir, "-rules", "../../testdata/ir/rust_reexport_rules.yaml", "-rules", "../../testdata/ir/rust_reexport_rules.rules.yaml").Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
					t.Fatalf("analyze: %v", err)
				}
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != c.want {
				t.Errorf("findings = %d, want %d", len(rep.Findings), c.want)
			}
		})
	}
}
