package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The callback of Stream.listen of a controller that is made with `sync: true` is called by its add
// (testdata/dart/cases/synclisten): the edge of the call graph is at the add, and the listen has none. This holds for a local
// controller, a copy of it, a broadcast controller, more than one listener (the add calls all of them) and a listen and an add
// in a loop. In every other shape (the default controller, `sync: false` or a variable, a controller that a parameter holds, a
// callback of onCancel, an add before the listen, a pause or onData on the subscription, a listen on a map of the stream, an
// add through the sink) the edge stays at the listen and the add has none. A cancel is not looked at (the add keeps the
// edge). A pause that goes through a phi, a field or another function is not tied to its listen, and the edge stays at the add
// (the over side). A controller held in a field is read the same way when every store of the field makes a sync controller,
// with the listen and the add in other methods (the add then says that it may call more); one constructor that makes it not
// sync, or a controller that is given from outside, keeps the edge at the listen. Both runs (with and without -numeric-taint)
// must give the same graph, which also shows that analysing a function again does not change what is recorded.
func syncListenCalls(t *testing.T, name string) (out []byte, calls []callLine, lines []string) {
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", name))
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
	irFile := filepath.Join(tmp, name+".jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(tmp, "rules.yaml")
	if err := os.WriteFile(rules, []byte("ruleset: t/"+name+"@1\nsources:\n  - symbol: package:"+name+"/main.dart#nothing\n    labels: [user_input]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// the edges that the taint analysis finds are written by analyze (index has no analysis)
	var outs [][]byte
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		db := filepath.Join(tmp, "g"+strconv.Itoa(len(outs))+".db")
		args := append([]string{"analyze", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", db}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = tmp
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v\n%s", flags, err, out)
		}
		outs = append(outs, runIn(t, binary, tmp, nil, "graph", "calls", "-graph", db))
	}
	if string(outs[0]) != string(outs[1]) {
		t.Errorf("the call graph depends on -numeric-taint")
	}
	out = outs[0]
	calls = parseCalls(t, out)

	src, err := os.ReadFile(filepath.Join(dir, "lib", "main.dart"))
	if err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(string(src), "\n")
	return out, calls, lines
}

func TestDartGraphCallsSyncListen(t *testing.T) {
	t.Parallel()
	out, calls, lines := syncListenCalls(t, "synclisten")
	// the line of the first call of what (a name) in the function fn
	lineIn := func(fn, what string) int {
		in := false
		for i, l := range lines {
			if strings.HasPrefix(l, "void "+fn+"(") {
				in = true
			} else if in && strings.HasPrefix(l, "}") {
				break
			} else if in && strings.Contains(l, what) {
				return i + 1
			}
		}
		t.Fatalf("%s: no %q", fn, what)
		return 0
	}
	// the line of the first call of what in the class cls
	lineInClass := func(cls, what string) int {
		in := false
		for i, l := range lines {
			if strings.HasPrefix(l, "class "+cls+" ") {
				in = true
			} else if in && strings.HasPrefix(l, "}") {
				break
			} else if in && strings.Contains(l, what) {
				return i + 1
			}
		}
		t.Fatalf("%s: no %q", cls, what)
		return 0
	}
	// the callee ids (short) of the call of the name at the line
	calleesAt := func(line int, name string) (ids []string, found bool) {
		for _, l := range calls {
			if !strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") || !strings.HasSuffix(l.Name, name) {
				continue
			}
			found = true
			if l.Callee != nil {
				ids = append(ids, l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:])
			}
		}
		return ids, found
	}
	for _, c := range []struct{ fn, callee string }{
		{"localSyncF", "localSyncF$1"},
		{"copySyncF", "copySyncF$1"},
		{"lamRefF", "handle"},
		{"bcastSyncF", "bcastSyncF$1"},
		{"cancelF", "cancelF$1"},
	} {
		if ids, found := calleesAt(lineIn(c.fn, ".add("), "StreamController.add"); !found || len(ids) != 1 || ids[0] != c.callee {
			t.Errorf("%s: the add calls %v (found %v), want %s\n%s", c.fn, ids, found, c.callee, out)
		}
		if ids, found := calleesAt(lineIn(c.fn, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen keeps the edge: %v (found %v)\n%s", c.fn, ids, found, out)
		}
	}
	// two listeners: the add calls both
	for _, c := range []struct {
		fn      string
		callees []string
	}{
		{"twoListenersF", []string{"twoListenersF$1", "twoListenersF$2"}},
		{"inLoopF", []string{"inLoopF$1"}},
	} {
		ids, found := calleesAt(lineIn(c.fn, ".add("), "StreamController.add")
		sort.Strings(ids)
		if !found || strings.Join(ids, ",") != strings.Join(c.callees, ",") {
			t.Errorf("%s: the add calls %v (found %v), want %v\n%s", c.fn, ids, found, c.callees, out)
		}
		if ids, found := calleesAt(lineIn(c.fn, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen keeps the edge: %v (found %v)\n%s", c.fn, ids, found, out)
		}
	}
	// a controller held in a field: the listen and the add are in other methods; the add calls the callback, and the call
	// says that it may call more (the order of the methods is not known)
	for _, c := range []struct{ cls, callee string }{{"Holder", "start$1"}, {"CtorHolder", "new$1"}} {
		line := lineInClass(c.cls, ".add(")
		ids, found := calleesAt(line, "StreamController.add")
		if !found || len(ids) != 1 || ids[0] != c.cls+"."+c.callee {
			t.Errorf("%s: the add calls %v (found %v), want %s\n%s", c.cls, ids, found, c.callee, out)
		}
		if ids, found := calleesAt(lineInClass(c.cls, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen keeps the edge: %v (found %v)\n%s", c.cls, ids, found, out)
		}
	}
	for _, cls := range []string{"Mixed", "SlowHolder", "GivenHolder"} {
		if ids, found := calleesAt(lineInClass(cls, ".add("), "StreamController.add"); !found || len(ids) != 0 {
			t.Errorf("%s: the add has an edge: %v (found %v)\n%s", cls, ids, found, out)
		}
		if ids, found := calleesAt(lineInClass(cls, ".listen("), "Stream.listen"); !found || len(ids) != 1 {
			t.Errorf("%s: the listen lost its edge: %v (found %v)\n%s", cls, ids, found, out)
		}
	}
	for _, fn := range []string{"defaultC", "syncFalseC", "syncVarC", "paramC", "callbackC", "addBeforeC",
		"bcastAddBeforeC", "pauseC", "onDataC", "mapC", "sinkC", "unknownClosureC"} {
		addName := "StreamController.add"
		if fn == "sinkC" {
			addName = "EventSink.add"
		}
		if ids, found := calleesAt(lineIn(fn, ".add("), addName); !found || len(ids) != 0 {
			t.Errorf("%s: the add has an edge: %v (found %v)\n%s", fn, ids, found, out)
		}
		want := 1
		if fn == "unknownClosureC" {
			want = 0 // the callback is not known: the listen has no edge either
		}
		if ids, found := calleesAt(lineIn(fn, ".listen("), "Stream.listen"); !found || len(ids) != want {
			t.Errorf("%s: the listen lost its edge: %v (found %v)\n%s", fn, ids, found, out)
		}
	}
}

// A pause on a subscription that goes through a phi, a field or another function is not tied to its listen (and turns off every
// controller held in a field, so these are in a package of their own): the edge stays moved to the add. That is more than what
// runs, and the case fixes it as it is (testdata/dart/cases/synclisten_pause).
func TestDartGraphCallsSyncListenUnboundPause(t *testing.T) {
	t.Parallel()
	out, calls, lines := syncListenCalls(t, "synclisten_pause")
	lineIn := func(fn, what string) int {
		in := false
		for i, l := range lines {
			if strings.HasPrefix(l, "void "+fn+"(") {
				in = true
			} else if in && strings.HasPrefix(l, "}") {
				break
			} else if in && strings.Contains(l, what) {
				return i + 1
			}
		}
		t.Fatalf("%s: no %q", fn, what)
		return 0
	}
	at := func(line int, name string) (ids []string) {
		for _, l := range calls {
			if strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, name) && l.Callee != nil {
				ids = append(ids, l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:])
			}
		}
		return ids
	}
	for _, fn := range []string{"phiPauseF", "otherFnPauseF", "fieldPauseF"} {
		if ids := at(lineIn(fn, ".add("), "StreamController.add"); len(ids) != 1 || ids[0] != fn+"$1" {
			t.Errorf("%s: the add calls %v, want %s$1\n%s", fn, ids, fn, out)
		}
		if ids := at(lineIn(fn, "c.stream.listen("), "Stream.listen"); len(ids) != 0 {
			t.Errorf("%s: the listen keeps the edge: %v", fn, ids)
		}
	}
}

// A controller that a subclass stores in a field its base class declares is one field: the edge is at the add when every store
// of the field (in the base and in the subclasses) makes a sync controller, and stays at the listen when one does not
// (testdata/dart/cases/synclisten_inherit).
func TestDartGraphCallsSyncListenInherited(t *testing.T) {
	t.Parallel()
	out, calls, lines := syncListenCalls(t, "synclisten_inherit")
	lineInClass := func(cls, what string) int {
		in := false
		for i, l := range lines {
			if strings.HasPrefix(l, "class "+cls+" ") {
				in = true
			} else if in && strings.HasPrefix(l, "}") {
				break
			} else if in && strings.Contains(l, what) {
				return i + 1
			}
		}
		t.Fatalf("%s: no %q", cls, what)
		return 0
	}
	at := func(line int, name string) (n int) {
		for _, l := range calls {
			if strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, name) && l.Callee != nil {
				n++
			}
		}
		return n
	}
	for _, c := range []struct {
		listenIn, addIn string
		moved           bool
	}{
		{"BaseA", "BaseA", true},
		{"BaseB", "BaseB", false},
		{"BaseC", "BaseC", false},
		{"SubD", "BaseD", true},
	} {
		add, listen := at(lineInClass(c.addIn, ".add("), "StreamController.add"), at(lineInClass(c.listenIn, ".listen("), "Stream.listen")
		if c.moved && (add != 1 || listen != 0) || !c.moved && (add != 0 || listen != 1) {
			t.Errorf("%s/%s: the add has %d edges and the listen %d, moved=%v\n%s", c.listenIn, c.addIn, add, listen, c.moved, out)
		}
	}
}

// What a receiver refers to is found while the analysis runs: the call of listen and the call of add that were noted before a
// callee added a controller to it (or one that is made in another function) must not move the edge
// (testdata/dart/cases/synclisten_grow).
func TestDartGraphCallsSyncListenGrowing(t *testing.T) {
	t.Parallel()
	out, calls, lines := syncListenCalls(t, "synclisten_grow")
	lineIn := func(fn, what string) int {
		in := false
		for i, l := range lines {
			if strings.HasPrefix(l, "void "+fn+"(") {
				in = true
			} else if in && strings.HasPrefix(l, "}") {
				break
			} else if in && strings.Contains(l, what) {
				return i + 1
			}
		}
		t.Fatalf("%s: no %q", fn, what)
		return 0
	}
	at := func(line int, name string) (n int) {
		for _, l := range calls {
			if strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, name) && l.Callee != nil {
				n++
			}
		}
		return n
	}
	for _, c := range []struct {
		fn    string
		moved bool
	}{{"growF", false}, {"foreignF", false}, {"cycleF", false}} {
		add, listen := at(lineIn(c.fn, ".add("), "StreamController.add"), at(lineIn(c.fn, ".listen("), "Stream.listen")
		if c.moved && (add != 1 || listen != 0) || !c.moved && (add != 0 || listen != 1) {
			t.Errorf("%s: the add has %d edges and the listen %d, moved=%v\n%s", c.fn, add, listen, c.moved, out)
		}
	}
}
