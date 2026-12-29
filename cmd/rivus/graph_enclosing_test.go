package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
)

// The graph has where each function ends, as the extractor of the language wrote it: the function that a line is in is the
// innermost one that holds it, and a line between functions is in none. Each case is a line of the source above it, and
// the end of the ID of its function ("" for none).

type lineIn struct {
	line int
	want string
}

func checkEnclosing(t *testing.T, db, file string, cases []lineIn) {
	t.Helper()
	d, err := graphdb.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	path, _, err := d.ResolveFile(file)
	if err != nil || path == "" {
		t.Fatalf("no file %s in the graph: %v", file, err)
	}
	for _, c := range cases {
		f, err := d.EnclosingFunc(path, c.line)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if f != nil {
			got = f.FID
		}
		if c.want == "" && got != "" || c.want != "" && !strings.HasSuffix(got, c.want) {
			t.Errorf("%s:%d: in %q, want %q", file, c.line, got, c.want)
		}
	}
}

func TestGraphEnclosingFuncGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module enc\n\ngo 1.24\n",
		"main.go": `package main

func main() {
	f := func() {
		println("in")
	}
	f()
	use()
}

// between

func two() { println() }; func three() { println() }

type T struct{}

func (T) M() {
	println()
}

var n int

func use() {
	f := T{}.M
	f()
	two()
	three()
	_ = gen(1)
}

func gen[V any](v V) V {
	return v
}

func back() {
//line main.go:1
	println()
}
`})
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-no-project-rules", "-db", db, "./...")
	checkEnclosing(t, db, "main.go", []lineIn{
		{3, "enc.main"}, {5, "enc.main$1"}, {7, "enc.main"}, {9, "enc.main"},
		{10, ""}, {11, ""},
		{13, "enc.three"},
		{18, ".M"},
		{20, ""}, {21, ""}, // the method value T{}.M stands at the name of M
		{24, "enc.use"}, {30, ""},
		{32, "enc.gen"},
		{34, ""},
	})
	// a line with no call says which function it is in
	out, err := exec.Command(binary, "graph", "callers", "-db", db, filepath.Join(dir, "main.go")+":9").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "the function the line is in: enc.main (") {
		t.Errorf("%v %s", err, out)
	}
	d, err := graphdb.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	// the //line directive in back names an earlier line: the lines of the function are those of the file that holds it
	fs, err := d.FuncsNamed("enc.back")
	if err != nil || len(fs) != 1 || fs[0].EndLine != fs[0].Line+3 {
		t.Errorf("back: %+v %v", fs, err)
	}
}

func TestGraphEnclosingFuncDart(t *testing.T) {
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
		"pubspec.yaml": "name: enc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"lib/lib.dart": `class A {
  int n = 0;
  A(int v) {
    n = v;
  }
  int get twice =>
      n * 2;

  int arrow(int x) =>
      x + n;

  void run() {
    var f = () {
      print(n);
    };
    f();
    var g = arrow;
    g(1);
  }

}
class B {}

void two() {} void three() {}

void start() {
  A(1).run();
  B();
}
`})
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-db", db)
	checkEnclosing(t, db, "lib.dart", []lineIn{
		{4, "A.new"}, {6, "A.twice"}, {7, "A.twice"}, {8, ""},
		{10, "A.arrow"}, {11, ""},
		{14, "A.run$1"}, {16, "A.run"}, {19, "A.run"},
		{20, ""}, {23, ""}, // the tear-off and the constructor of B that was made have no end
		{24, "three"}, {25, ""},
		{27, "start"}, {30, ""},
	})
}

func TestGraphEnclosingFuncRust(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"Cargo.toml": "[package]\nname = \"enc\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"src/main.rs": `fn main() {
    let k = 1;
    let f = |x: i32| {
        x + k
    };
    f(1);
    two();
    three();
}

// between

fn two() {} fn three() {}
`})
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-db", db)
	checkEnclosing(t, db, "main.rs", []lineIn{
		{2, "::main"}, {4, "::main::{closure#0}"}, {6, "::main"}, {9, "::main"},
		{10, ""}, {11, ""},
		{13, "::three"}, {14, ""},
	})
}
