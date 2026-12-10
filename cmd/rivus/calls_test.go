package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type callLine struct {
	Schema     string `json:"schema"`
	Site       string `json:"site"`
	Caller     string `json:"caller"`
	Kind       string `json:"kind"`
	Candidates int    `json:"candidates"`
	Name       string `json:"name"`
	Callee     *struct {
		ID, Symbol, Decl string
	} `json:"callee"`
	Unresolved string                        `json:"unresolved"`
	Implicit   bool                          `json:"implicit"`
	Found      []struct{ ID, Symbol string } `json:"found"`
}

func parseCalls(t *testing.T, out []byte) []callLine {
	t.Helper()
	var ls []callLine
	for _, ln := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		var l callLine
		if err := json.Unmarshal(ln, &l); err != nil {
			t.Fatalf("%v: %s", err, ln)
		}
		if l.Schema != "rivus.calls/1" {
			t.Errorf("schema: %s", ln)
		}
		ls = append(ls, l)
	}
	return ls
}

var posRe = regexp.MustCompile(`^[^:]+:[1-9][0-9]*:[1-9][0-9]*$`)

// "rivus graph calls" of a Go program lists the static, interface and value edges with the positions, the calls that reach
// nothing as "unresolved", and it is the same on every run.
func TestGraphCallsGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "fixture.go"), `package main

type S interface{ Do() }
type A struct{}

func (A) Do() {}

type Lonely interface{ Never() }

func pick() int { return 1 }

func main() {
	_ = pick()
	var s S = A{}
	s.Do()
	f := pick
	f()
	var l Lonely
	l.Never()
	_ = len("x")
}

func size(s []int) int { return len(s) }
`)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-graph", db, "./...")
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
	if again := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db); !bytes.Equal(out, again) {
		t.Errorf("two runs differ:\n%s\n%s", out, again)
	}
	// the same file made again gives the same lines
	db2 := filepath.Join(dir, "g2.db")
	runIn(t, binary, dir, nil, "index", "-graph", db2, "./...")
	if again := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db2); !bytes.Equal(out, again) {
		t.Errorf("two indexes differ:\n%s\n%s", out, again)
	}
	got := map[string]callLine{}
	for _, l := range parseCalls(t, out) {
		if l.Site != "" && !posRe.MatchString(l.Site) {
			t.Errorf("site %q", l.Site)
		}
		if l.Callee != nil && l.Callee.Decl != "" && !posRe.MatchString(l.Callee.Decl) {
			t.Errorf("decl %q", l.Callee.Decl)
		}
		if l.Site != "" {
			got[l.Site+" "+l.Kind] = l
		}
	}
	find := func(line int, kind string) callLine {
		for k, l := range got {
			if strings.HasPrefix(k, "fixture.go:"+itoa(line)+":") && l.Kind == kind {
				return l
			}
		}
		t.Fatalf("no %s call on line %d in\n%s", kind, line, out)
		return callLine{}
	}
	if l := find(13, "static"); l.Callee == nil || l.Callee.Symbol != "example.com/c.pick" || l.Callee.Decl != "fixture.go:10:6" {
		t.Errorf("static: %+v", l)
	}
	if l := find(15, "interface"); l.Callee == nil || l.Callee.Decl != "fixture.go:6:10" || l.Candidates != 1 {
		t.Errorf("interface: %+v", l)
	}
	if l := find(17, "value"); l.Callee == nil || l.Callee.Symbol != "example.com/c.pick" {
		t.Errorf("value: %+v", l)
	}
	if l := find(19, "interface"); l.Callee != nil || l.Unresolved != "no_candidates" || l.Name != "(example.com/c.Lonely).Never" {
		t.Errorf("unresolved: %+v", l)
	}
	// a builtin has neither a callee nor an "unresolved" reason: G6 relies on this shape. len("x") (line 20) has a constant
	// argument, which the builder folds away, so it has no line at all; the len of a variable (line 23) is the one that shows.
	if l := find(23, "builtin"); l.Callee != nil || l.Unresolved != "" {
		t.Errorf("builtin: %+v", l)
	}
}

// The same for a Dart program (the sample of the extractor): every call has a position of the form file:line:col counted from 1,
// and two runs give the same lines.
func TestGraphCallsDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	extractor, _ := filepath.Abs("../../extractor/dart")
	words := strings.Fields(dart)
	cmd := exec.Command(words[0], append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")...)
	cmd.Dir = extractor
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	os.WriteFile(irFile, stream, 0o644)
	rules, _ := filepath.Abs("../../extractor/dart/test/sample/rules.yaml")
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
	if again := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db); !bytes.Equal(out, again) {
		t.Errorf("two runs differ")
	}
	edges := 0
	for _, l := range parseCalls(t, out) {
		if l.Site != "" && !posRe.MatchString(l.Site) {
			t.Errorf("site %q", l.Site)
		}
		if l.Callee != nil {
			edges++
		}
	}
	if edges == 0 {
		t.Errorf("no edge:\n%s", out)
	}
}
