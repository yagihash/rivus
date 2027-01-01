package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A class that declares no such method runs the one it takes from a superclass or a mixin, and no other override
// (testdata/dart/cases/inheritedtype, the real Dart extractor). Where the class is not known, or nothing says what it
// runs, every implementation stays.
func TestDartInheritedType(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "inheritedtype"))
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
	rules := modelAndRules(t, `model: test/dart_inheritedtype
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:inheritedtype/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:inheritedtype/main.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	cmd := exec.Command(binary, append(append([]string{"analyze"}, rules...), "./...")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
			Sink   struct{ Func string } `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	short := func(f string) string { return f[strings.Index(f, "#")+1:] }
	var got []string
	for _, f := range r.Findings {
		got = append(got, short(f.Source.Func)+" -> "+short(f.Sink.Func))
	}
	slices.Sort(got)
	got = slices.Compact(got)
	// the whole list: a class that only inherits runs no override
	want := []string{
		"acrossQuiet -> Quiet.w",
		"boundHeirReaches -> Leak.w",
		"heirReaches -> Leak.w",
		"lastMixinReaches -> Loud.w",
		"privateAcross -> PrivateBase._w",
		// the Bag runs a member that is not read: every candidate stays
		"unreadMember -> Noisy.add",
	}
	// the class is not known, or nothing says what it runs: the implementations of every class stay
	for _, from := range []string{"either", "unknown", "answeredByNoSuchMethod"} {
		for _, to := range []string{"Leak.w", "Loud.w", "Loudest.w", "Quiet.w"} {
			want = append(want, from+" -> "+to)
		}
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
