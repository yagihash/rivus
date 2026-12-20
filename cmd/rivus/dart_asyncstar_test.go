package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The body of an async* function runs where its Stream is listened to, not where the function is called
// (testdata/dart/cases/asyncstariter, the output of the real Dart extractor): the `await` of the loop has the edge to the
// function, whether it goes over the call itself, a typed local, or a parameter that a caller passes the Stream to, and the
// `yield*` of an async* generator has the edge to the one it hands on; the calls have none. A Stream that is given to a
// consumer of the SDK (toList) has the edge at that call, and one given to another function without a body (map) keeps the edge at the call, and a loop over a Stream that is not known keeps its call with
// no callee.
func TestDartGraphCallsAsyncStar(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "asyncstariter"))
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
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	tmp := t.TempDir()
	irFile := filepath.Join(tmp, "asyncstariter.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(tmp, "rules.yaml")
	if err := os.WriteFile(rules, []byte("ruleset: t/asyncstariter@1\nsources:\n  - symbol: package:asyncstariter/main.dart#nothing\n    labels: [user_input]\nsinks:\n  - symbol: package:asyncstariter/main.dart#nosink\n    category: test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, "index", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-graph", db)
	calls := parseCalls(t, out)

	src, err := os.ReadFile(filepath.Join(dir, "lib", "main.dart"))
	if err != nil {
		t.Fatal(err)
	}
	lineOf := func(s string) int {
		for i, l := range strings.Split(string(src), "\n") {
			if strings.Contains(l, s) {
				return i + 1
			}
		}
		t.Fatalf("%q is not in main.dart", s)
		return 0
	}
	at := func(l callLine, line int) bool {
		return strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":")
	}
	// the edges at the line to a function whose id ends with callee, and whether they are implicit
	edges := func(line int, callee string) (n int, implicit bool) {
		for _, l := range calls {
			if at(l, line) && l.Callee != nil && strings.HasSuffix(l.Callee.ID, callee) {
				n++
				implicit = l.Implicit
			}
		}
		return n, implicit
	}
	for _, e := range []struct {
		what, line, callee string
	}{
		{"the loop over the call", "in gen(a)", "#gen"},
		{"the loop over a typed local", "in kept)", "#gen"},
		{"the loop over a parameter", "in given)", "#gen"},
		{"the loop over a generator that hands on", "in outer(a)", "#outer"},
		{"the yield* of that generator", "yield* inner(v)", "#inner"},
	} {
		if n, implicit := edges(lineOf(e.line), e.callee); n == 0 || !implicit {
			t.Errorf("%s: no implicit edge to %s at %q (%d edges)\n%s", e.what, e.callee, e.line, n, out)
		}
	}
	// the place of the edge is the `await`, and the `yield*` (the line is not enough: the call is on it too)
	for _, e := range []struct {
		what, line, word string
	}{
		{"the loop over the call", "in gen(a)", "await"},
		{"the yield*", "yield* inner(v)", "yield*"},
	} {
		line := lineOf(e.line)
		col := strings.Index(strings.Split(string(src), "\n")[line-1], e.word) + 1
		found := false
		for _, l := range calls {
			if l.Callee != nil && l.Implicit && strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":"+strconv.Itoa(col)) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no implicit edge at the %s (column %d)\n%s", e.what, e.word, col, out)
		}
	}
	for _, e := range []struct {
		what, line, callee string
	}{
		{"the call whose Stream is kept in a local", "= gen(a);", "#gen"},
		{"the call whose Stream is passed", "consume(gen(a))", "#gen"},
		{"the call whose Stream is not listened to", "unused = gen(a)", "#gen"},
		{"the call that yield* hands on", "yield* inner(v)", "#inner"},
		{"the call that the loop is over", "in outer(a)", "#outer"},
	} {
		for _, l := range calls {
			if at(l, lineOf(e.line)) && l.Callee != nil && !l.Implicit && strings.HasSuffix(l.Callee.ID, e.callee) {
				t.Errorf("%s: a call at %q has an edge to %s, want none (the body does not run there)\n%s", e.what, e.line, e.callee, out)
			}
		}
	}
	if n, implicit := edges(lineOf("gen(a).toList()"), "#gen"); n == 0 || !implicit {
		t.Errorf("toList does not run the body: no implicit edge (%d edges, implicit %v)\n%s", n, implicit, out)
	}
	for _, l := range calls {
		if at(l, lineOf("gen(a).toList()")) && l.Callee != nil && !l.Implicit && strings.HasSuffix(l.Callee.ID, "#gen") {
			t.Errorf("the call that made the Stream has an edge to #gen, want none (toList runs it)\n%s", out)
		}
	}
	if n, implicit := edges(lineOf("gen(a).map("), "#gen"); n == 0 || implicit {
		t.Errorf("the call whose Stream map makes lazy lost its edge (%d edges, implicit %v)\n%s", n, implicit, out)
	}
	// the graph has no flow layer: it did not follow the value, which is not "followed and found no function"
	unresolvedAt := func(calls []callLine, want string) bool {
		for _, l := range calls {
			if at(l, lineOf("in s)")) && l.Unresolved == want && strings.HasSuffix(l.Name, "#Stream.await-for") {
				return true
			}
		}
		return false
	}
	if !unresolvedAt(calls, "implicit_callee_unknown") {
		t.Errorf("the loop over a value that is not known does not say that it was not followed\n%s", out)
	}
	// with the flow layer the value was followed, and there is none
	dbFlow := filepath.Join(tmp, "flow.db")
	runIn(t, binary, tmp, nil, "index", "-taint", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", dbFlow)
	outFlow := runIn(t, binary, tmp, nil, "graph", "calls", "-graph", dbFlow)
	if !unresolvedAt(parseCalls(t, outFlow), "no_candidates") {
		t.Errorf("with the flow layer, the loop over a value that is not known says nothing\n%s", outFlow)
	}
}
