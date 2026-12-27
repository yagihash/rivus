package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type placesOut struct {
	Bundles []struct {
		N        int `json:"n"`
		Function struct {
			ID string `json:"id"`
		} `json:"function"`
		Places []struct {
			InputLine int `json:"input_line"`
			Calls     []struct {
				At     string `json:"at"`
				Callee string `json:"callee"`
			} `json:"calls"`
		} `json:"places"`
		Code *struct {
			StartLine int    `json:"start_line"`
			Text      string `json:"text"`
		} `json:"code"`
		CodeOmitted string `json:"code_omitted"`
	} `json:"bundles"`
	NotFound []struct {
		InputLine int    `json:"input_line"`
		Reason    string `json:"reason"`
	} `json:"not_found"`
	Warnings []string `json:"warnings"`
}

// summary is a bundle as "function: input lines (calls of each)".
func (o *placesOut) summary() []string {
	var out []string
	for i, b := range o.Bundles {
		if b.N != i+1 {
			out = append(out, fmt.Sprintf("bad number %d", b.N))
		}
		id := b.Function.ID[strings.LastIndex(b.Function.ID, "/")+1:]
		s := id + ":"
		for _, p := range b.Places {
			s += fmt.Sprintf(" %d(%d)", p.InputLine, len(p.Calls))
		}
		out = append(out, s)
	}
	for _, n := range o.NotFound {
		out = append(out, fmt.Sprintf("lost %d", n.InputLine))
	}
	return out
}

func runPlaces(t *testing.T, dir, input string, args ...string) (placesOut, string, error) {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"graph", "places"}, append(args, "-")...)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var out placesOut
	if err == nil {
		if e := json.Unmarshal([]byte(stdout.String()), &out); e != nil {
			t.Fatalf("%v: %s", e, stdout.String())
		}
	}
	return out, stderr.String(), err
}

func TestGraphPlacesGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module places\n\ngo 1.24\n",
		"main.go": `package main

import "strings"

func run(s string) {
	_ = strings.ToUpper(strings.ToLower(s))
	_ = strings.Repeat(s, 2)
}

func main() {
	f := func() {
		run("in")
	}
	f()
}

var x = 1

func two() { run("2") }; func three() { run("3") }
`,
		"other.go": "package main\n\nfunc later() {\n\trun(\"a\")\n}\n",
		"gone.go":  "package main\n\nfunc gone() {\n\trun(\"g\")\n}\n",
	})
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-no-project-rules", "-db", db, "./...")
	// the files that change after the index
	write(t, filepath.Join(dir, "other.go"), "package main\n\n// moved\nfunc later() {\n\trun(\"b\")\n}\n")
	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}

	input := strings.Join([]string{
		"main.go:6:99",                        // 1: a column that no call begins at; two calls on the line
		"./main.go:7",                         // 2: the same function
		"",                                    // 3
		filepath.Join(dir, "main.go") + ":12", // 4: in a closure
		"main.go:17",                          // 5: outside any function
		"main.go:900",                         // 6: past the end
		"nowhere.go:1",                        // 7
		"other.go:4",                          // 8: changed file
		"gone.go:4",                           // 9: deleted file
		"main.go:19",                          // 10: two functions on a line
		"main.go:7",                           // 11: a place again
		"main.go:11",                          // 12: the line where a closure begins
		"main.go:19:" + fmt.Sprint(len("func two() { run(")), // 13: the column of the call of two
	}, "\r\n") + "\r\n"
	// an old graph is refused without -stale, as by the other graph commands
	if _, stderr, err := runPlaces(t, dir, input, "-db", db); err == nil || !strings.Contains(stderr, "stale") {
		t.Fatalf("an old graph: %v %s", err, stderr)
	}
	out, stderr, err := runPlaces(t, dir, input, "-db", db, "-stale")
	if err != nil {
		t.Fatalf("%v: %s", err, stderr)
	}
	want := []string{
		"places.run: 1(2) 2(1) 11(1)",
		"places.main$1: 4(1) 12(0)",
		"places.later: 8(1)",
		"places.gone: 9(1)",
		"places.two: 10(1) 13(1)",
		"places.three: 10(1)",
		"places.main: 12(0)",
		"lost 5", "lost 6", "lost 7",
	}
	got := out.summary()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
	for _, b := range out.Bundles {
		switch {
		case strings.HasSuffix(b.Function.ID, ".run"):
			var names []string
			for _, c := range b.Places[0].Calls {
				names = append(names, c.At+" "+c.Callee)
			}
			slices.Sort(names)
			if want := []string{"main.go:6:21 strings.ToUpper", "main.go:6:37 strings.ToLower"}; !slices.Equal(names, want) {
				t.Errorf("calls of the line: %q, want %q", names, want)
			}
			if b.Code == nil || b.Code.StartLine != 5 || !strings.HasPrefix(b.Code.Text, "func run(s string) {\n") || !strings.HasSuffix(b.Code.Text, "2)\n}") {
				t.Errorf("run: %+v %q", b.Code, b.CodeOmitted)
			}
		case strings.HasSuffix(b.Function.ID, ".later"):
			if b.Code != nil || !strings.Contains(b.CodeOmitted, "changed") {
				t.Errorf("later: %+v %q", b.Code, b.CodeOmitted)
			}
		case strings.HasSuffix(b.Function.ID, ".gone"):
			if b.Code != nil || !strings.Contains(b.CodeOmitted, "cannot be read") {
				t.Errorf("gone: %+v %q", b.Code, b.CodeOmitted)
			}
		}
	}
	if len(out.Warnings) == 0 {
		t.Error("no warning of a stale graph")
	}

	// without any change the graph answers with no -stale: a generic function is one bundle, and a call in the initializer
	// of a variable is in a function with no source of its own
	dir2 := t.TempDir()
	writeTree(t, dir2, map[string]string{
		"go.mod":  "module gen\n\ngo 1.24\n",
		"main.go": "package main\n\nimport \"fmt\"\n\nfunc gen[V any](v V) {\n\tfmt.Println(v) // \u202e\n}\n\nvar y = fmt.Sprint(\"a\")\n\nfunc main() {\n\tgen(1)\n\tgen(\"s\")\n}\n",
	})
	db2 := filepath.Join(dir2, "g.db")
	runIn(t, binary, dir2, nil, "index", "-no-project-rules", "-db", db2, "./...")
	out, stderr, err = runPlaces(t, dir2, "main.go:6\nmain.go:9\n", "-db", db2)
	if err != nil {
		t.Fatalf("%v: %s", err, stderr)
	}
	if got, want := out.summary(), []string{"gen.gen: 1(1)", "gen.init: 2(1)"}; !slices.Equal(got, want) || len(out.Warnings) != 0 {
		t.Fatalf("got %q %q, want %q", got, out.Warnings, want)
	}
	if c := out.Bundles[0].Code; c == nil || !strings.Contains(c.Text, `// \u202e`) {
		t.Errorf("the code is not made safe to show: %+v", c)
	}
	if b := out.Bundles[1]; b.Code != nil || b.CodeOmitted == "" {
		t.Errorf("init: %+v %q", b.Code, b.CodeOmitted)
	}

	// bad input names each bad line, and nothing is answered
	for input, want := range map[string][]string{
		"main.go:6\nmain.go\nmain.go:x\nmain.go:0\nmain.go:3:0\n": {"line 2:", "line 3:", "line 4:", "line 5:"},
		"":     {"no place"},
		"\n\n": {"no place"},
	} {
		_, stderr, err := runPlaces(t, dir, input, "-db", db, "-stale")
		for _, w := range want {
			if err == nil || !strings.Contains(stderr, w) {
				t.Errorf("%q: %v %s: no %q", input, err, stderr, w)
			}
		}
	}
}

func TestGraphPlacesDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"pubspec.yaml": "name: places\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"lib/lib.dart": `String up(String s) => s.toUpperCase();

void run(String s) {
  print(up(s));
  up(s);
}

const x = 1;

void start() {
  var f = () {
    run('in');
  };
  f();
}
`,
		"lib/other.dart": "void later() {\n  print('a');\n}\n",
	})
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	db := filepath.Join(dir, "g.db")
	env := []string{"RIVUS_DART_EXTRACTOR=" + dart + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	runIn(t, binary, dir, env, "index", "-lang", "dart", "-no-project-rules", "-db", db)
	write(t, filepath.Join(dir, "lib", "other.dart"), "// moved\nvoid later() {\n  print('b');\n}\n")

	input := "lib/lib.dart:4:99\nlib.dart:5\nlib.dart:12\nlib.dart:9\nlib.dart:900\nlib/other.dart:2\n"
	cmd := exec.Command(binary, "graph", "places", "-db", db, "-stale", "-")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = strings.NewReader(input)
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var out placesOut
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	got := out.summary()
	if len(got) != 5 {
		t.Fatalf("%q", got)
	}
	// run has two places; the closure one; later one with no code; the other two lines are in no function
	for i, want := range []string{"run: 1(2) 2(1)", "start$1: 3(1)", "later: 6(1)", "lost 4", "lost 5"} {
		if !strings.HasSuffix(got[i], want) {
			t.Errorf("%d: %q, want the end %q", i, got[i], want)
		}
	}
	if c := out.Bundles[0].Code; c == nil || c.StartLine != 3 || c.Text != "void run(String s) {\n  print(up(s));\n  up(s);\n}" {
		t.Errorf("run: %+v %q", c, out.Bundles[0].CodeOmitted)
	}
	if last := out.Bundles[2]; last.Code != nil || !strings.Contains(last.CodeOmitted, "changed") {
		t.Errorf("later: %+v %q", last.Code, last.CodeOmitted)
	}
}

// The callee of a static call is the function the call names, not one that a function with no body calls in its own code;
// and no text of the graph file reaches the output with a character that changes what a terminal shows.
func TestGraphPlacesCalleeAndNames(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const name = "a\u009b31m\u202eb.go" // the 8-bit CSI and a bidirectional control
	src := `package main

import (
	"fmt"
	"sort"
)

type T struct{ s string }

func (t T) String() string { return t.s }

func less(i, j int) bool { return i < j }

func main() {
	fmt.Println(T{})
	sort.Slice([]int{2, 1}, less)
}
`
	writeTree(t, dir, map[string]string{"go.mod": "module names\n\ngo 1.24\n", name: src})
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-no-project-rules", "-db", db, "./...")
	check := func(args ...string) placesOut {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"graph", "places", "-db", db}, append(args, "-")...)...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(name + ":15\n" + name + ":16\n")
		b, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		if i := strings.IndexAny(string(b), "\u009b\u202e"); i >= 0 {
			t.Errorf("a raw control character in the output: %q", b[max(0, i-80):])
		}
		var out placesOut
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := check()
	if len(out.Bundles) != 1 || len(out.Bundles[0].Places) != 2 {
		t.Fatalf("%q", out.summary())
	}
	for i, want := range []string{"fmt.Println", "sort.Slice"} {
		var got []string
		for _, c := range out.Bundles[0].Places[i].Calls {
			got = append(got, c.Callee)
		}
		if !slices.Contains(got, want) || slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "names.") || strings.HasPrefix(s, "(names.") }) {
			t.Errorf("callees of place %d: %q, want %s", i+1, got, want)
		}
	}
	// the warning of a stale graph names the file that changed
	write(t, filepath.Join(dir, name), src+"\n")
	if out := check("-stale"); len(out.Warnings) == 0 {
		t.Error("no warning of a stale graph")
	}
}
