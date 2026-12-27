package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A Dart package that is pub-got, with a nested pubspec.yaml (example/) that `dart pub get` was not run in: the nested directory
// is said as not read (summary.unread names it, and the standard error says to run dart pub get), and the exit code is the
// one of the package itself: 0, and the finding of the package is there. (Only a package that is not pub-got makes the run
// incomplete: dart_nopubget_test.go.)
func TestDartNestedPubspecNotPubGotDoesNotMakeTheRunIncomplete(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	src, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "nestedpubspec"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	// a copy, so that the pub get of the test does not write into testdata
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline", "--no-example")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("pub get: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "example", ".dart_tool")); err == nil {
		t.Fatal("example/ was pub-got: the fixed case is the one where it was not")
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	var out, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &se
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("exit code %d: %v\n%s", code, err, strings.TrimSpace(out.String()))
	}
	if code != 0 || rep.Summary.Incomplete || len(rep.Summary.IncompleteReasons) != 0 {
		t.Errorf("exit code = %d, incomplete = %v %v; want 0, false", code, rep.Summary.Incomplete, rep.Summary.IncompleteReasons)
	}
	if len(rep.Findings) != 1 {
		t.Errorf("findings = %d, want 1 (the package itself is read as it is)", len(rep.Findings))
	}
	named := false
	if u := rep.Summary.Unread; u != nil {
		for _, p := range u.Top {
			named = named || p.Package == "example"
			if p.Package != "example" {
				t.Errorf("unread names %q: only example/ was not pub-got", p.Package)
			}
		}
	}
	if !named {
		t.Errorf("summary.unread does not name example/: %+v", rep.Summary.Unread)
	}
	if !strings.Contains(se.String(), "dart pub get") {
		t.Errorf("the standard error does not say to run dart pub get:\n%s", se.String())
	}
}
