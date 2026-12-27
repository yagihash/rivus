package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A file of -rules is the user's whatever it is called: named like a rule file that rivus ships, or like what rivus calls the sets
// it makes itself (from -dep-depth, -body-replaced or a one-sided query). Its rows that met nothing and its declarations that
// named nothing are told as those of a user's file are.
func TestUserRuleFileIsUsersWhateverItsName(t *testing.T) {
	t.Parallel()
	ir, err := filepath.Abs("../../testdata/ir/rust_reexport.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	const rows = `model: test/mine
language: rust
library: {module: nothing_here}
bodies:
  default: replaced_by_rows
  packages: [nothing_here]
  reason: r
entries:
  - function: "lib::missing_sink"
    used_as: [{label: process.program, at: arg0}]
`
	for _, name := range []string{"rust-std.yaml", "-dep-depth", "-body-replaced", "query"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{name: rows})
			for _, cmdline := range [][]string{{"analyze"}, {"query", "-sink", "lib::queried_sink"}} {
				cmd := exec.Command(binary, append(cmdline, "-ir", ir, "-rules", name)...)
				cmd.Dir = dir
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Run(); err != nil {
					t.Fatalf("%v: %v\n%s", cmdline, err, stderr.String())
				}
				// both commands say it on stderr; "query" prints no summary
				log := stderr.String()
				if !strings.Contains(log, "warning: "+name+": body_replaced_packages nothing_here names no function") {
					t.Errorf("%v: stderr does not warn of the declaration:\n%s", cmdline, log)
				}
				// one rule: the queried name is not a rule of the user's
				if !strings.Contains(log, "1 rule(s) of your rule files met nothing") || !strings.Contains(log, "sink lib::missing_sink ("+name+")") {
					t.Errorf("%v: stderr does not name the one unmatched rule:\n%s", cmdline, log)
				}
				if cmdline[0] != "analyze" {
					continue
				}
				var rep report.Report
				if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
					t.Fatalf("%v: %v\n%s", cmdline, err, log)
				}
				var rules []string
				for _, u := range rep.Summary.UnmatchedRules {
					rules = append(rules, u.Symbol+" "+u.File)
				}
				if got, want := strings.Join(rules, ";"), "lib::missing_sink "+name; got != want {
					t.Errorf("unmatched_rules = %q, want %q", got, want)
				}
				want := report.UnmatchedDeclaration{Package: "nothing_here", DeclaredIn: name}
				if d := rep.Summary.BodyReplacedUnmatched; len(d) != 1 || d[0] != want {
					t.Errorf("body_replaced_unmatched = %+v, want %+v", d, want)
				}
			}
		})
	}
}
