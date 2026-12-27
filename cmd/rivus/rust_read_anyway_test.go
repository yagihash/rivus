package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// TestReadAnywayReadsTheBodyOfADependency for Rust (testdata/rust-read-anyway: a path crate outside the project): the row
// of the function returns a, its body b.
func TestRustReadAnywayReadsTheBodyOfADependency(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copyTree(t, "../../testdata/rust-read-anyway", dir)
	rows, err := os.ReadFile(filepath.Join(dir, "rows.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	anyway := writeTemp(t, strings.Replace(string(rows), "entries:\n", "bodies: {read_anyway: [{function: \"dep::direct\"}]}\nentries:\n", 1))
	for name, c := range map[string]struct {
		args []string
		want []string // the functions that hold the sink of a finding
	}{
		"read_anyway, the dependency read":     {[]string{"-rules", anyway}, []string{"readanyway::pass_b"}},
		"read_anyway, the dependency not read": {[]string{"-rules", anyway, "-no-deps"}, []string{"readanyway::pass_a"}},
		"rows, the dependency read":            {[]string{"-rules", filepath.Join(dir, "rows.yaml")}, []string{"readanyway::pass_a"}},
	} {
		args := append([]string{"analyze", "-lang", "rust", "-C", filepath.Join(dir, "app"), "-rules", filepath.Join(dir, "rows.rules.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}, c.args...)
		if runtime.GOOS != "darwin" {
			args = append(args, "-unsafe-host-exec")
		}
		cmd := exec.Command(binary, args...)
		cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, stderr.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		var got []string
		for f := range sinkFuncs(rep) {
			got = append(got, f)
		}
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: findings in %v, want %v", name, got, c.want)
		}
	}
}
