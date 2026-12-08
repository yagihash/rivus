package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// An object that has `call` put into a variable of a function type (an implicit call reference) is the tear-off `o.call`
// (extractor/dart/lib/exprs.dart): testdata/dart/cases/implicitcallref. The call of the variable has an edge to the bound `call`, and
// that one to `call`; with two classes that have `call` the call has both. A function that ends in N has a finding, one that ends in C
// has none; no function has unresolved_callee, and the extractor says nothing is unsupported. Both without and with -numeric-taint.
func TestDartImplicitCallReference(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "implicitcallref"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "main.dart"))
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
	if strings.Contains(string(stream), `"op":"unsupported"`) {
		t.Errorf("the extractor said a construct is unsupported:\n%s", stream)
	}
	tmp := t.TempDir()
	irFile := filepath.Join(tmp, "implicitcallref.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(dir, "rules.yaml")

	// the edges: per caller (the name after #), the callees of its calls of a function value and of the bound functions
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, "index", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-graph", db)
	got := map[string][]string{}
	for _, l := range parseCalls(t, out) {
		// the bound function of a method of the SDK calls a method that has no body here: no candidate is expected (the model has it)
		if l.Unresolved != "" && l.Caller != "dart:core#String.trim$bound" {
			t.Errorf("an unresolved call: %+v", l)
		}
		caller := l.Caller[strings.LastIndex(l.Caller, "#")+1:]
		if l.Callee == nil || (l.Kind != "value" && !strings.HasSuffix(caller, "$bound")) {
			continue
		}
		got[caller] = append(got[caller], l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:])
	}
	for caller := range got {
		sort.Strings(got[caller])
	}
	want := map[string][]string{
		"echoN": {"Echo.call$bound"},
		"dropC": {"Drop.call$bound"},
		"apply": {"Drop.call$bound", "Echo.call$bound"},
		// two classes that have `call`: the variable may hold either
		"twoN":            {"Drop.call$bound", "Echo.call$bound"},
		"superN":          {"Fn.call$bound"},
		"Echo.call$bound": {"Echo.call"},
		"Drop.call$bound": {"Drop.call"},
		"Fn.call$bound":   {"DropFn.call", "EchoFn.call"},
		"farN":            {"Far.call$bound"},
		"Far.call$bound":  {"Far.call"},
	}
	for caller, w := range want {
		if !reflect.DeepEqual(got[caller], w) {
			t.Errorf("%s: callees %v, want %v\n%s", caller, got[caller], w, out)
		}
	}

	// the places of the bound function of a class of another file: the function, and its parameter, are at the `call` in far.dart
	// (not in the file of the tear-off), so that the places of one function are of one file
	if !boundIsAt(string(stream), "Far.call$bound", "far.dart") {
		t.Errorf("the places of Far.call$bound are not all in far.dart")
	}

	// the flows
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(string(src), -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", rules, "-no-project-rules"}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			for _, u := range f.Uncertainties {
				if u.Kind == taint.KindUnresolvedCallee {
					t.Errorf("%v: %s: unresolved_callee", flags, name)
				}
			}
		}
		for _, m := range cases {
			name := m[1]
			if want := name[len(name)-1] == 'N'; seen[name] != want {
				t.Errorf("%v: %s: finding %v, want %v", flags, name, seen[name], want)
			}
		}
	}
}

// boundIsAt reports whether the function with the id suffix [id] of the IR stream has its own place and the place of every
// parameter that has one (the captured receiver has none) in the file [file].
func boundIsAt(stream, id, file string) bool {
	found := false
	for _, line := range strings.Split(stream, "\n") {
		if !strings.Contains(line, `"`+"kind"+`":"func"`) || !strings.Contains(line, id+`"`) {
			continue
		}
		var m struct {
			Func struct {
				ID  string `json:"id"`
				Pos struct {
					File string `json:"file"`
				} `json:"pos"`
				Blocks []struct {
					Instrs []struct {
						Op  string `json:"op"`
						Pos struct {
							File string `json:"file"`
						} `json:"pos"`
					} `json:"instrs"`
				} `json:"blocks"`
			} `json:"func"`
		}
		if json.Unmarshal([]byte(line), &m) != nil || !strings.HasSuffix(m.Func.ID, id) {
			continue
		}
		found = true
		if !strings.HasSuffix(m.Func.Pos.File, file) {
			return false
		}
		for _, b := range m.Func.Blocks {
			for _, in := range b.Instrs {
				if in.Op == "param" && in.Pos.File != "" && !strings.HasSuffix(in.Pos.File, file) {
					return false
				}
			}
		}
	}
	return found
}
