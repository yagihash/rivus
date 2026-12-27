package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A Dart package that `dart pub get` was not run in (testdata/dart/cases/nopubget: no .dart_tool/package_config.json) is not read
// as it is: its imports do not resolve and the rules that name package:... do not match. The run is incomplete all the same
// (summary.incomplete, the reason with the package, and the exit code of an incomplete analysis), and has no finding.
func TestDartNoPackageConfigMakesTheRunIncomplete(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "nopubget"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err == nil {
		t.Fatalf("%s has a package_config.json: the fixed case is the one without it", dir)
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	var out bytes.Buffer
	cmd.Stdout = &out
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
	if code != exitIncomplete || !rep.Summary.Incomplete {
		t.Errorf("exit code = %d, incomplete = %v; want %d, true", code, rep.Summary.Incomplete, exitIncomplete)
	}
	if want := []string{"unread_package:.:package_config_missing"}; !reflect.DeepEqual(rep.Summary.IncompleteReasons, want) {
		t.Errorf("incomplete_reasons = %v, want %v", rep.Summary.IncompleteReasons, want)
	}
	if len(rep.Findings) != 0 {
		t.Errorf("findings = %d, want 0", len(rep.Findings))
	}
}
