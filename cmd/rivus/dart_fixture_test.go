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

// dartFix is a fixture of testdata/dart/cases whose IR the Dart extractor has made: the body that the tests of a fixed case share
// (pub get, the extraction, `rivus analyze`, and the names of the functions that have a finding), so that each test keeps only the
// rule for which function names must have a finding.
type dartFix struct {
	dir    string // the fixture's directory
	stream []byte // the extractor's output
	ir     string // the file the stream was written to
}

// dartFixture runs the Dart extractor on testdata/dart/cases/[name], with [extractorFlags] before the directory. The test is skipped (or fails, see skipOrFail) without RIVUS_DART.
func dartFixture(t *testing.T, name string, extractorFlags ...string) dartFix {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	return dartPackage(t, dart, dir, extractorFlags...)
}

// dartPackage is dartFixture for the package in dir.
func dartPackage(t *testing.T, dart, dir string, extractorFlags ...string) dartFix {
	t.Helper()
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// pub resolves it without the network: the package has no dependency, or CI resolved it before the tests (scripts/ci/test.sh)
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	target := append(append([]string{}, extractorFlags...), dir)
	cmd := exec.Command(words[0], append(append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart"), target...)...)
	cmd.Dir = extractor
	// a built extractor (the one rivus finds itself) where `dart run` cannot write the pub cache
	if bw := strings.Fields(os.Getenv("RIVUS_DART_EXTRACTOR")); len(bw) > 0 {
		cmd = exec.Command(bw[0], append(bw[1:], target...)...)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	ir := filepath.Join(t.TempDir(), filepath.Base(dir)+".jsonl")
	if err := os.WriteFile(ir, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	return dartFix{dir: dir, stream: stream, ir: ir}
}

// read returns the concatenated source of the files of the fixture's lib directory, or of bin/ for a file that is not
// there: a program that nothing imports.
func (f dartFix) read(t *testing.T, files ...string) string {
	t.Helper()
	var src []byte
	for _, name := range files {
		b, err := os.ReadFile(filepath.Join(f.dir, "lib", name))
		if os.IsNotExist(err) {
			b, err = os.ReadFile(filepath.Join(f.dir, "bin", name))
		}
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, b...)
	}
	return string(src)
}

// analyze runs `rivus analyze` on the IR with the fixture's rules, [extra] and then [flags].
func (f dartFix) analyze(t *testing.T, flags []string, extra ...string) report.Report {
	t.Helper()
	args := append([]string{"analyze", "-ir", f.ir}, ruleFlags("", filepath.Join(f.dir, "rules.yaml"))...)
	args = append(args, extra...)
	c := exec.Command(binary, append(args, flags...)...)
	c.Stdin = noInput()
	c.Dir = f.dir
	out, err := c.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("analyze %v: %v", flags, err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

// sinkFuncs is the set of the names (after the last #) of the functions that hold the sink of a finding.
func sinkFuncs(rep report.Report) map[string]bool {
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
	}
	return seen
}

// sourceFuncs is the same for the function that holds the source.
func sourceFuncs(rep report.Report) map[string]bool {
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		seen[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
	}
	return seen
}
