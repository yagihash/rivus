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

// A `MapBase` subclass of the code that does not override `values` and a subclass that does: the static type of the spread
// (`{...o}`) and of `o.values` is the base, the value comes from the subclass. The getter of the static type is MapMixin's, which
// has no model, and the finding is still there (not a silent miss; extractor/dart/lib/exprs.dart `_spreadGetter` takes the override
// of a subclass as a candidate). testdata/dart/cases/basemapspread: a function that ends in F has the finding, one that ends in C has
// none. Both without and with -numeric-taint.
func TestDartBaseMapSpread(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "basemapspread"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	var src []byte
	for _, name := range []string{"basemapspread.dart"} {
		b, err := os.ReadFile(filepath.Join(dir, "lib", name))
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, b...)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(t.TempDir(), "basemapspread.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := regexp.MustCompile(`(?m)^(?:void|Future<void>) (\w+[FC])\(`).FindAllStringSubmatch(string(src), -1)
	if len(cases) < 4 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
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
			seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
		}
		for _, m := range cases {
			name := m[1]
			if name[len(name)-1] == 'C' && seen[name] {
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
			if name[len(name)-1] == 'F' && !seen[name] {
				t.Errorf("%v: %s: no finding (a silent miss): the case has a flow", flags, name)
			}
		}
	}
}
