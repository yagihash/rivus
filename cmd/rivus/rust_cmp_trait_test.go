package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A comparison reads self as it reads the other operand, however it is called: directly on a String, through a type parameter
// or through a `dyn`. eq and lt give a bool, which is followed only with -numeric-taint; the Ordering of partial_cmp and cmp is
// followed with the default flags too. A user's row for one of the functions adds to the bundled one.
func TestRustComparisonThroughATraitReadsSelf(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-cmp-trait"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(t.TempDir(), "cmp.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	// the user's row says what the bundled one says of the other operand, and no more: self still arrives by the bundled row
	userRow := filepath.Join(t.TempDir(), "user.yaml")
	if err := os.WriteFile(userRow, []byte(`model: test/rust-cmp-trait-user
language: rust
entries:
  - extend: std::cmp::Ord::cmp
    add:
      moves: [{from: arg1, to: result}]
`), 0o644); err != nil {
		t.Fatal(err)
	}

	var all []string
	for _, f := range []string{"partial_cmp", "cmp", "eq", "lt"} {
		ways := []string{"direct", "generic", "dyn"}
		if f == "cmp" {
			ways = ways[:2] // Ord has no dyn form
		}
		for _, way := range ways {
			for _, place := range []string{"self", "other", "neither"} {
				all = append(all, f+"_"+way+"_"+place)
			}
		}
	}
	for _, tc := range []struct {
		name    string
		extra   []string
		numeric bool
	}{
		{name: "default flags"},
		{name: "-numeric-taint", extra: []string{"-numeric-taint"}, numeric: true},
		{name: "a user's row", extra: []string{"-rules", userRow}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := append(append([]string{"analyze"}, heavyLimits("-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))...), tc.extra...)
			cmd := exec.Command(binary, args...)
			cmd.Stdin = noInput()
			out, err := cmd.Output()
			if err = notFailedIf(err, false); err != nil {
				t.Fatalf("analyze: %v", err)
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range rep.Findings {
				got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, "::")+2:])
			}
			slices.Sort(got)
			got = slices.Compact(got)
			var want []string
			for _, c := range all {
				ordering := strings.HasPrefix(c, "partial_cmp_") || strings.HasPrefix(c, "cmp_")
				if !strings.HasSuffix(c, "_neither") && (tc.numeric || ordering) {
					want = append(want, c)
				}
			}
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("sinks reached:\n got %v\nwant %v", got, want)
			}
		})
	}
}
