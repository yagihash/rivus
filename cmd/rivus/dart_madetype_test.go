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

// A call through an interface reaches the implementation of the class that the receiver was made as (testdata/dart/cases/madetype,
// the real Dart extractor): what a constructor makes, and what a function returns when every return of it gives one type. Where the
// type is not decided (two types, a body that is not read, a method that is overridden), or `this` of a constructor may be of a
// subclass, the flow stays.
func TestDartMadeType(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "madetype"))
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
	rules := modelAndRules(t, `model: test/dart_madetype
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:madetype/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:madetype/main.dart#sink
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
	// the values that reach: the implementation that they run is reported
	for _, w := range []string{
		"reaches -> Disk.w",
		"factories -> Db.replay",
		"factorySubclass -> Loud.w",
		"factoryEither -> Loud.w",
		"twoReturns -> Disk.w",
		"recursive -> Disk.w",
		"bodyNotRead -> Disk.w",
		"overridden -> Disk.w",
		"Hooked.new -> LoudHooked.w",
		"Called.new -> LoudCalled.w",
		"Mid.new -> LoudMid.w",
		"awaitedDisk -> Disk.w",
		"superOfMixin -> Disk.w",
		"superOfMixinResult -> Disk.w",
		"superSetter -> Held.x=",
		"superOperator -> Num.unary-",
		"superCall -> Caller.call",
	} {
		if !slices.Contains(got, w) {
			t.Errorf("no finding %s:\n%s", w, strings.Join(got, "\n"))
		}
	}
	// the type is decided: no other implementation runs
	for _, g := range got {
		from, to, _ := strings.Cut(g, " -> ")
		switch {
		case from == "made", from == "madeTwoDeep", from == "awaitedNop", from == "awaitedDisk" && to != "Disk.w", from == "factoryRedirect",
			from == "factories" && to != "Db.replay", from == "factorySubclass" && to != "Loud.w", from == "reaches" && to != "Disk.w":
			t.Errorf("a finding through a class that the value is not of: %s", g)
		}
	}
}
