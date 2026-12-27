package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The callback of Stream.listen of a controller that is made with `sync: true` is called by its add
// (testdata/dart/cases/synclisten): the add has an edge of the flow layer (context) to it, and the listen has no edge of a call: it
// registers the callback, which is a reference (a ref edge, with "via_callee" Stream.listen), as in any other shape. This holds for a local
// controller, a copy of it, a broadcast controller, more than one listener (the add calls all of them) and a listen and an add
// in a loop. In every other shape (the default controller, `sync: false` or a variable, a controller that a parameter holds, a
// callback of onCancel, an add before the listen, a pause or onData on the subscription, a listen on a map of the stream, an
// add through the sink) the add has no edge. A cancel is not looked at (the add keeps the
// edge). A pause that goes through a phi, a field or another function is not tied to its listen, and the add has the edge
// (the over side). A controller held in a field is read the same way when every store of the field makes a sync controller,
// with the listen and the add in other methods (the add then says that it may call more); one constructor that makes it not
// sync, or a controller that is given from outside, gives the add no edge. Both runs (with and without -numeric-taint)
// must give the same graph, which also shows that analysing a function again does not change what is recorded.
// syncListenGraph is the call graph of a case and the lines of its source, with the lookups the tests share.
type syncListenGraph struct {
	t     *testing.T
	out   []byte
	calls []callLine
	lines []string
	// refs is `graph callees --refs` of localSyncF (the case synclisten only): where the registration of the listen is.
	refs string
}

// lineIn is the line of the first call of what (a name) in the function fn, and lineInClass the same in the class cls.
func (g *syncListenGraph) lineIn(fn, what string) int { return g.lineOf("void "+fn+"(", what) }

func (g *syncListenGraph) lineInClass(cls, what string) int { return g.lineOf("class "+cls+" ", what) }

func (g *syncListenGraph) lineOf(start, what string) int {
	in := false
	for i, l := range g.lines {
		if strings.HasPrefix(l, start) {
			in = true
		} else if in && strings.HasPrefix(l, "}") {
			break
		} else if in && strings.Contains(l, what) {
			return i + 1
		}
	}
	g.t.Fatalf("%s: no %q", start, what)
	return 0
}

// calleesAt is the callee ids (short) of the call of the name at the line, and whether the call is in the graph at all.
func (g *syncListenGraph) calleesAt(line int, name string) (ids []string, found bool) {
	for _, l := range g.calls {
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

// edgesAt is how many callees the call of the name at the line has. A call that is not in the graph fails the test, so that
// an expected 0 is not met by a call that has gone.
func (g *syncListenGraph) edgesAt(line int, name string) int {
	g.t.Helper()
	ids, found := g.calleesAt(line, name)
	if !found {
		g.t.Fatalf("the call of %s is not in the graph at line %d\n%s", name, line, g.out)
	}
	return len(ids)
}

// Several tests read the graph of the same case, so each case is extracted and analysed once for the run of the tests; the
// graph (out, calls, lines) is only read. A run that failed is told to every test that wanted it.
var syncListenShared struct {
	mu   sync.Mutex
	runs map[string]*syncListenRun
}

type syncListenRun struct {
	once     sync.Once
	g        *syncListenGraph
	mismatch bool
}

func syncListenCalls(t *testing.T, name string) *syncListenGraph {
	t.Helper()
	if os.Getenv("RIVUS_DART") == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	syncListenShared.mu.Lock()
	if syncListenShared.runs == nil {
		syncListenShared.runs = map[string]*syncListenRun{}
	}
	r := syncListenShared.runs[name]
	if r == nil {
		r = &syncListenRun{}
		syncListenShared.runs[name] = r
	}
	syncListenShared.mu.Unlock()
	// a Fatal inside Do ends the first test's goroutine, and Do counts it as done, so g is set only when the run finished
	r.once.Do(func() {
		g, mismatch := syncListenExtract(t, name)
		r.g, r.mismatch = g, mismatch
	})
	if r.g == nil {
		t.Fatalf("the run of %s failed in the test that made it first", name)
	}
	if r.mismatch {
		t.Errorf("the call graph depends on -numeric-taint")
	}
	return &syncListenGraph{t: t, out: r.g.out, calls: r.g.calls, lines: r.g.lines, refs: r.g.refs}
}

func syncListenExtract(t *testing.T, name string) (*syncListenGraph, bool) {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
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
	if err := os.WriteFile(rules, []byte("model: test/"+name+"\nlanguage: dart\nentries:\n- function: package:"+name+"/main.dart#nothing\n  value_from: [{at: result, label: http.request}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// the edges that the taint analysis finds are written by analyze (index has no analysis)
	var outs [][]byte
	var refs string
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		db := filepath.Join(tmp, "g"+strconv.Itoa(len(outs))+".db")
		args := append([]string{"analyze", "-ir", irFile, "-rules", rules, "-no-project-rules", "-db", db}, flags...)
		c := exec.Command(binary, args...)
		c.Stdin = noInput()
		c.Dir = tmp
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v\n%s", flags, err, out)
		}
		outs = append(outs, runIn(t, binary, tmp, nil, "graph", "calls", "-db", db))
		if name == "synclisten" && refs == "" {
			refs = string(runIn(t, binary, tmp, nil, "graph", "callees", "--refs", "-db", db, "package:synclisten/main.dart#localSyncF"))
		}
	}
	mismatch := string(outs[0]) != string(outs[1])
	out := outs[0]
	calls := parseCalls(t, out)

	src, err := os.ReadFile(filepath.Join(dir, "lib", "main.dart"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	return &syncListenGraph{t: t, out: out, calls: calls, lines: lines, refs: refs}, mismatch
}

func TestDartGraphCallsSyncListen(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten")
	out := g.out
	// the registration is a reference: the callback is given to Stream.listen, and the listen is not a call of it
	if !strings.Contains(g.refs, `"kind":"ref","ref_kind":"arg","via_callee":"dart:async#Stream.listen"`) {
		t.Errorf("the callback of the listen is not a ref of the listen\n%s", g.refs)
	}
	for _, c := range []struct{ fn, callee string }{
		{"localSyncF", "localSyncF$1"},
		{"copySyncF", "copySyncF$1"},
		{"lamRefF", "handle"},
		{"bcastSyncF", "bcastSyncF$1"},
		{"cancelF", "cancelF$1"},
	} {
		if ids, found := g.calleesAt(g.lineIn(c.fn, ".add("), "StreamController.add"); !found || len(ids) != 1 || ids[0] != c.callee {
			t.Errorf("%s: the add calls %v (found %v), want %s\n%s", c.fn, ids, found, c.callee, out)
		}
		if ids, found := g.calleesAt(g.lineIn(c.fn, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen has an edge: %v (found %v)\n%s", c.fn, ids, found, out)
		}
		g.checkAddEdges(c.fn)
	}
	// two listeners: the add calls both
	for _, c := range []struct {
		fn      string
		callees []string
	}{
		{"twoListenersF", []string{"twoListenersF$1", "twoListenersF$2"}},
		{"inLoopF", []string{"inLoopF$1"}},
	} {
		ids, found := g.calleesAt(g.lineIn(c.fn, ".add("), "StreamController.add")
		sort.Strings(ids)
		if !found || strings.Join(ids, ",") != strings.Join(c.callees, ",") {
			t.Errorf("%s: the add calls %v (found %v), want %v\n%s", c.fn, ids, found, c.callees, out)
		}
		if ids, found := g.calleesAt(g.lineIn(c.fn, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen has an edge: %v (found %v)\n%s", c.fn, ids, found, out)
		}
		g.checkAddEdges(c.fn)
	}
	// four listeners are named; with a fifth the add has no edge, and says that what it calls was not followed
	for _, c := range []struct {
		fn         string
		edges      int
		unresolved string
	}{{"fourListenersF", 4, ""}, {"fiveListenersF", 0, "implicit_callee_unknown"}} {
		line := g.lineIn(c.fn, ".add(")
		if n := g.edgesAt(line, "StreamController.add"); n != c.edges {
			t.Errorf("%s: the add has %d edges, want %d\n%s", c.fn, n, c.edges, out)
		}
		for _, l := range g.calls {
			if strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, "StreamController.add") && l.Unresolved != c.unresolved {
				t.Errorf("%s: the add says %q, want %q\n%s", c.fn, l.Unresolved, c.unresolved, out)
			}
		}
	}
	// a controller held in a field: the listen and the add are in other methods; the add calls the callback, and the call
	// says that it may call more (the order of the methods is not known)
	for _, c := range []struct{ cls, callee string }{{"Holder", "start$1"}, {"CtorHolder", "new$1"}} {
		ids, found := g.calleesAt(g.lineInClass(c.cls, ".add("), "StreamController.add")
		if !found || len(ids) != 1 || ids[0] != c.cls+"."+c.callee {
			t.Errorf("%s: the add calls %v (found %v), want %s\n%s", c.cls, ids, found, c.callee, out)
		}
		if ids, found := g.calleesAt(g.lineInClass(c.cls, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen has an edge: %v (found %v)\n%s", c.cls, ids, found, out)
		}
	}
	for _, cls := range []string{"Mixed", "SlowHolder", "GivenHolder"} {
		if ids, found := g.calleesAt(g.lineInClass(cls, ".add("), "StreamController.add"); !found || len(ids) != 0 {
			t.Errorf("%s: the add has an edge: %v (found %v)\n%s", cls, ids, found, out)
		}
		if ids, found := g.calleesAt(g.lineInClass(cls, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen has an edge: %v (found %v)\n%s", cls, ids, found, out)
		}
	}
	for _, fn := range []string{"defaultC", "syncFalseC", "syncVarC", "paramC", "callbackC", "addBeforeC",
		"bcastAddBeforeC", "pauseC", "onDataC", "onDataNewC", "mapC", "sinkC", "unknownClosureC"} {
		addName := "StreamController.add"
		if fn == "sinkC" {
			addName = "EventSink.add"
		}
		if ids, found := g.calleesAt(g.lineIn(fn, ".add("), addName); !found || len(ids) != 0 {
			t.Errorf("%s: the add has an edge: %v (found %v)\n%s", fn, ids, found, out)
		}
		if ids, found := g.calleesAt(g.lineIn(fn, ".listen("), "Stream.listen"); !found || len(ids) != 0 {
			t.Errorf("%s: the listen has an edge: %v (found %v)\n%s", fn, ids, found, out)
		}
	}
}

// checkAddEdges: every edge of the add in the function is of the flow layer (context).
func (g *syncListenGraph) checkAddEdges(fn string) {
	g.t.Helper()
	for _, what := range []string{".add("} {
		line := g.lineIn(fn, what)
		for _, l := range g.calls {
			if strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, "StreamController.add") && l.Callee != nil && !l.Context {
				g.t.Errorf("%s: the edge of the add is not of the flow layer: %+v", fn, l)
			}
		}
	}
}

// A pause on a subscription that goes through a phi, a field or another function is not tied to its listen (and turns off every
// controller held in a field, so these are in a package of their own): the edge stays moved to the add. That is more than what
// runs, and the case fixes it as it is (testdata/dart/cases/synclisten_pause).
func TestDartGraphCallsSyncListenUnboundPause(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten_pause")
	for _, fn := range []string{"phiPauseF", "otherFnPauseF", "fieldPauseF"} {
		if ids, _ := g.calleesAt(g.lineIn(fn, ".add("), "StreamController.add"); len(ids) != 1 || ids[0] != fn+"$1" {
			t.Errorf("%s: the add calls %v, want %s$1\n%s", fn, ids, fn, g.out)
		}
		if n := g.edgesAt(g.lineIn(fn, "c.stream.listen("), "Stream.listen"); n != 0 {
			t.Errorf("%s: the listen has an edge: %d", fn, n)
		}
	}
}

// A controller that a subclass stores in a field its base class declares is one field: the edge is at the add when every store
// of the field (in the base and in the subclasses) makes a sync controller, and stays at the listen when one does not
// (testdata/dart/cases/synclisten_inherit).
func TestDartGraphCallsSyncListenInherited(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten_inherit")
	for _, c := range []struct {
		listenIn, addIn string
		moved           bool
	}{
		{"BaseA", "BaseA", true},
		{"BaseB", "BaseB", false},
		{"BaseC", "BaseC", false},
		{"SubD", "BaseD", true},
	} {
		add := g.edgesAt(g.lineInClass(c.addIn, ".add("), "StreamController.add")
		listen := g.edgesAt(g.lineInClass(c.listenIn, ".listen("), "Stream.listen")
		if c.moved && (add != 1 || listen != 0) || !c.moved && (add != 0 || listen != 0) {
			t.Errorf("%s/%s: the add has %d edges and the listen %d, moved=%v\n%s", c.listenIn, c.addIn, add, listen, c.moved, g.out)
		}
	}
}

// What a receiver refers to is found while the analysis runs: the call of listen and the call of add that were noted before a
// callee added a controller to it (or one that is made in another function) must not move the edge
// (testdata/dart/cases/synclisten_grow).
func TestDartGraphCallsSyncListenGrowing(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten_grow")
	for _, fn := range []string{"growF", "foreignF", "cycleF"} {
		add, listen := g.edgesAt(g.lineIn(fn, ".add("), "StreamController.add"), g.edgesAt(g.lineIn(fn, ".listen("), "Stream.listen")
		if add != 0 || listen != 0 {
			t.Errorf("%s: the add has %d edges and the listen %d, want 0 and 0\n%s", fn, add, listen, g.out)
		}
	}
}

// A handler that is given to onData has an edge from the call of onData (the model has a row of calls for it, like the listen):
// the call is resolved to the handler, and the handler's own call of handle is in the graph (testdata/dart/cases/synclisten, onDataNewC).
func TestDartGraphCallsSyncListenOnDataHandler(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten")
	line := g.lineIn("onDataNewC", ".onData(")
	var onData, handle int
	for _, l := range g.calls {
		switch {
		case strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") && strings.HasSuffix(l.Name, "StreamSubscription.onData"):
			onData++
			if l.Callee == nil || l.Unresolved != "" || !strings.HasSuffix(l.Callee.ID, "#onDataNewC$2") {
				t.Errorf("the onData call has no edge to the new handler: %+v", l)
			}
		case strings.HasSuffix(l.Caller, "#onDataNewC$2") && l.Callee != nil && strings.HasSuffix(l.Callee.ID, "#handle"):
			handle++
		}
	}
	if onData != 1 || handle != 1 {
		t.Errorf("the onData call is listed %d times and the handler's call of handle %d times, want 1 and 1\n%s", onData, handle, g.out)
	}
}

// Two classes that extend one base share the key of a field of the same name (fieldClassOf joins the family), though the field
// of each is its own: SharedSlow stores a controller that is not sync, so the add of SharedSync, whose own field is sync, stays
// without an edge and the listen keeps it. That is the safe side (the edge is not moved when it may not be at the add), but the
// move that could be made is missed (testdata/dart/cases/synclisten, SharedSync).
func TestDartGraphCallsSyncListenSharedFieldName(t *testing.T) {
	t.Parallel()
	g := syncListenCalls(t, "synclisten")
	add := g.edgesAt(g.lineInClass("SharedSync", ".add("), "StreamController.add")
	listen := g.edgesAt(g.lineInClass("SharedSync", ".listen("), "Stream.listen")
	if add != 0 || listen != 0 {
		t.Errorf("SharedSync: the add has %d edges and the listen %d, want 0 and 0\n%s", add, listen, g.out)
	}
}
