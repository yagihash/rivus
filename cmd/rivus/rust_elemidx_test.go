package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The elements of a Rust array that a constant index names are told apart (the Index of an index_load and an index_store, from the
// extractor): testdata/rust/cases/elemidx. A function that ends in _f has a finding, one that ends in _c has none; `array_f` and
// `array_other` are the sinks of the two cases that pass the array to a function. The _f cases include the ones that must not be
// lost: an index that is not a constant, a local that is written twice, the rest of a slice pattern, an array that a sort, a
// reverse, a swap or a rotate moved. Both without and with -numeric-taint.
func TestRustElementIndex(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust", "cases", "elemidx"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, "--no-deps", dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(t.TempDir(), "elemidx.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml")}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "::")+2:]] = true
		}
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^pub fn (\w+_[fc])\(`).FindAllStringSubmatch(string(src), -1) {
			name := m[1]
			cases++
			switch name {
			case "pass_f":
				name = "array_f"
			case "pass_other_c":
				name = "array_other"
			}
			if want := strings.HasSuffix(m[1], "_f"); seen[name] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[name], want)
			}
		}
		if cases < 25 {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
}
