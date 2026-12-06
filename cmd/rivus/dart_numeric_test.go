package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The model of num.toInt (dart-misc.yaml: the result is made of the receiver) carries a flow when numbers are followed
// (-numeric-taint): testdata/dart/numeric holds the flow and a clean control with annotations, and the run with the flag
// must find exactly what they say. (testdata/dart-curated runs without the flag and holds that the call is a known one.)
func TestDartNumToIntFlowWithNumericTaint(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "numeric"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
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
	c := checkCuratedIROpts(t, dir, stream, ".dart", annotOpts{extraArgs: []string{"-numeric-taint"}})
	if c.detect != 1 || c.quiet != 1 {
		t.Errorf("want one flow to find and one sink to keep quiet, got %+v", c)
	}
}
