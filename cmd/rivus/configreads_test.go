package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The rows of config_reads of the Dart and Rust models (dart-config.yaml, rust-config.yaml) say that what a lookup of the
// environment returns carries no taint of what is given to it: testdata/{dart,rust}/cases/configreads. A case is a function with a
// source; its name ends in F (there must be a finding) or C (there must be none).
func TestDartConfigReads(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "configreads")
	checkConfigCases(t, fx.read(t, "configreads.dart"), `(?m)^void (\w+[FC])\(`, sourceFuncs(fx.analyze(t, nil)))
}

func TestRustConfigReads(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust", "cases", "configreads"))
	if err != nil {
		t.Fatal(err)
	}
	stream := runIn(t, bin, dir, nil, dir)
	ir := filepath.Join(t.TempDir(), "configreads.jsonl")
	if err := os.WriteFile(ir, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	out := runIn(t, binary, dir, nil, "analyze", "-ir", ir, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"), "-no-project-rules")
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		seen[f.Source.Func[strings.LastIndex(f.Source.Func, "::")+2:]] = true
	}
	checkConfigCases(t, string(src), `(?m)^pub fn (\w+_[fc])\(`, seen)
}

func checkConfigCases(t *testing.T, src, pattern string, seen map[string]bool) {
	t.Helper()
	cases := 0
	for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(src, -1) {
		cases++
		if want := strings.HasSuffix(strings.ToLower(m[1]), "f"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 2 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
