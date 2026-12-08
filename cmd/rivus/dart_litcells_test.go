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
	"github.com/yagihash/rivus/internal/taint"
)

// The elements of a Dart list literal with an `if`, an `if case`, a `?x` or a `for` element are told apart when the list stays in the
// function that makes it (extractor/dart/lib/elemidx.dart; so are the keys of a map literal with constant integer keys: lib/mapcells.dart), and the read of a `for` over one of a few lists of at most one element has
// no note of the order (internal/taint/seqdart.go): testdata/dart/cases/litcells. A function that ends in N has the finding without
// container_element_imprecision, one that ends in U has it, one that ends in C has no finding. Both without and with -numeric-taint.
func TestDartLiteralCells(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "litcells"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	var src []byte
	for _, name := range []string{"litcells.dart", "mapcells.dart", "mapkv.dart"} {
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
	irFile := filepath.Join(t.TempDir(), "litcells.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := regexp.MustCompile(`(?m)^(?:void|Future<void>) (\w+[NUC])\(`).FindAllStringSubmatch(string(src), -1)
	if len(cases) < 10 {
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
		noted := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			for _, u := range f.Uncertainties {
				noted[name] = noted[name] || u.Kind == taint.KindContainerImprecision
			}
		}
		for _, m := range cases {
			name := m[1]
			switch name[len(name)-1] {
			case 'C':
				if seen[name] {
					t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
				}
			case 'N':
				if !seen[name] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
				} else if noted[name] {
					t.Errorf("%v: %s: container_element_imprecision on a flow whose elements are told apart", flags, name)
				}
			case 'U':
				if !seen[name] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
				} else if !noted[name] {
					t.Errorf("%v: %s: no container_element_imprecision on a flow whose elements are not told apart", flags, name)
				}
			}
		}
	}
}
