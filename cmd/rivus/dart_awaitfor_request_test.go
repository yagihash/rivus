package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// What an `await for` or a member of a Stream (`first`, `toList`) receives of a type that a param_type rule names is a
// source, as a parameter of that type is
// (testdata/dart/cases/awaitforrequest, the real Dart extractor and the built-in dart:io rules).
func TestDartAwaitForRequest(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "awaitforrequest"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(binary, "analyze", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Sink struct{ Func string } `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, f := range r.Findings {
		found[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
	}
	for _, fn := range []string{"t_final", "t_typed", "t_bind", "t_identifier", "t_element", "t_dynamic",
		"t_identifier_dynamic", "t_element_dynamic", "t_toplevel_dynamic",
		"t_first",
		"t_last",
		"t_single",
		"t_first_where",
		"t_last_where",
		"t_single_where",
		"t_element_at",
		"t_reduce",
		"t_to_list",
		"t_to_set",
		"t_in_place",
		"t_later",
		"t_bound",
		"t_bound_stream",
		"t_bound_first"} {
		if !found[fn] {
			t.Errorf("no finding in %s\n%s", fn, out)
		}
	}
	for _, fn := range []string{"q_strings", "q_first", "q_to_list", "q_bound", "q_length", "q_port", "q_tear"} {
		if found[fn] {
			t.Errorf("finding in %s: nothing there comes from a request\n%s", fn, out)
		}
	}
}
