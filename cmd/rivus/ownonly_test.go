package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The projects of these tests have the shape of readDepProject: an app that uses the dependencies a and c, where a uses b,
// each of them outside the directory of the app. The app also calls a function of b that it reaches through a only. No
// function of a dependency gives back what it got, so a finding at a line says that the function that drops the value was
// not read.

type ownOnlyCase struct {
	name    string
	args    []string
	sinks   []int
	notRead []string
}

// ownOnlyRules makes the functions source and sink of the app (prefix says how its symbols start) a source and a sink,
// and returns the -rules flags.
func ownOnlyRules(t *testing.T, lang, prefix string) []string {
	t.Helper()
	return modelAndRules(t, "model: test/ownonly\nlanguage: "+lang+`
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: "`+prefix+`source"
  value_from: [{at: result, label: http.request}]
- function: "`+prefix+`sink"
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
}

// runOwnOnly runs the cases of one project: analyze with common and the arguments of the case.
func runOwnOnly(t *testing.T, env, common, patterns []string, cases []ownOnlyCase) {
	t.Helper()
	for _, c := range cases {
		cmd := exec.Command(binary, slices.Concat([]string{"analyze"}, common, c.args, patterns)...)
		cmd.Env = append(os.Environ(), env...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		b, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, stderr.String())
		}
		var r readDepReport
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		if got := r.sinks(); !slices.Equal(got, c.sinks) {
			t.Errorf("%s: sinks %v, want %v", c.name, got, c.sinks)
		}
		if got := r.Summary.DependenciesNotRead; !slices.Equal(got, c.notRead) {
			t.Errorf("%s: not read %v, want %v", c.name, got, c.notRead)
		}
	}
}

func TestOwnPackagesOnlyOfGo(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	app := filepath.Join(root, "app")
	lib := func(name, imports, text string) {
		writeTestFile(t, filepath.Join(root, name, "go.mod"), "module example.com/"+name+"\n\ngo 1.27\n")
		writeTestFile(t, filepath.Join(root, name, name+".go"), "package "+name+"\n\n"+imports+text)
	}
	lib("a", "import \"example.com/b\"\n\n", "func Pass(v string) string { return \"a\" }\n\nfunc Via(v string) string { return b.Pass(v) }\n\nfunc NewB() b.T { return b.T{} }\n")
	lib("b", "", "type T struct{}\n\nfunc (T) Drop(v string) string { return \"b\" }\n\nfunc Pass(v string) string { return \"b\" }\n")
	lib("c", "", "func Pass(v string) string { return \"c\" }\n")
	mod := "module example.com/app\n\ngo 1.27\n\n"
	for _, n := range []string{"a", "b", "c"} {
		mod += "require example.com/" + n + " v0.0.0\n\nreplace example.com/" + n + " => ../" + n + "\n\n"
	}
	writeTestFile(t, filepath.Join(app, "go.mod"), mod)
	writeTestFile(t, filepath.Join(app, "main.go"), `package main

import (
	"example.com/a"
	"example.com/c"
)

func source() string { return "x" }
func sink(string)    {}

func main() {
	v := source()
	sink(a.Pass(v))
	sink(a.Via(v))
	sink(c.Pass(v))
	sink(a.NewB().Drop(v))
	sink(v)
}
`)
	rules := ownOnlyRules(t, "go", "example.com/app.")
	const passA, viaA, passC, passB, own = 13, 14, 15, 16, 17
	all := []int{passA, viaA, passC, passB, own}
	common := append([]string{"-lang", "go", "-C", app, "-no-project-rules"}, rules...)
	runOwnOnly(t, nil, common, []string{"./..."}, []ownOnlyCase{
		{"without the flag", nil, []int{own}, nil},
		{"no dependency", []string{"-own-packages-only"}, all, []string{"example.com/a", "example.com/b", "example.com/c"}},
		{"one name", []string{"-own-packages-only", "-read-dep", "example.com/a"}, []int{viaA, passC, passB, own}, []string{"example.com/b", "example.com/c"}},
		{"behind an unnamed one", []string{"-own-packages-only", "-read-dep", "example.com/b"}, []int{passA, viaA, passC, own}, []string{"example.com/a", "example.com/c"}},
		{"allowed", []string{"-own-packages-only", "-allow-deps-under", filepath.Join(root, "c")}, []int{passA, viaA, passB, own}, []string{"example.com/a", "example.com/b"}},
		{"-body-replaced wins", []string{"-own-packages-only", "-read-dep", "example.com/a", "-read-dep", "example.com/c", "-body-replaced", "example.com/c"}, []int{viaA, passC, passB, own}, []string{"example.com/b"}},
	})
	out, err := exec.Command(binary, "analyze", "-lang", "go", "-C", app, "-own-packages-only", "-read-dep", "example.com/no_such", "./...").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "no package of that name") {
		t.Errorf("unknown name: err %v\n%s", err, out)
	}
}

// With -tests, q, which the patterns name, is built a second time for the external test of p, which it imports and which
// imports it: a package that the patterns name is read all the same, though it is not under -C.
func TestOwnPackagesOnlyOfGoReadsWhatThePatternsName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/m\n\ngo 1.27\n")
	writeTestFile(t, filepath.Join(root, "sub", "sub.go"), "package sub\n")
	writeTestFile(t, filepath.Join(root, "p", "p.go"), "package p\n\nfunc P() {}\n")
	writeTestFile(t, filepath.Join(root, "p", "p_test.go"), "package p\n\nimport \"testing\"\n\nfunc TestIn(*testing.T) { P() }\n")
	writeTestFile(t, filepath.Join(root, "p", "ext_test.go"), "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/q\"\n)\n\nfunc TestExt(*testing.T) { q.Run() }\n")
	writeTestFile(t, filepath.Join(root, "q", "q.go"), `package q

import "example.com/m/p"

func source() string { return "x" }
func sink(string)    {}

func Run() {
	p.P()
	sink(source())
}
`)
	rules := ownOnlyRules(t, "go", "example.com/m/q.")
	common := append([]string{"-lang", "go", "-C", filepath.Join(root, "sub"), "-no-project-rules"}, rules...)
	runOwnOnly(t, nil, common, []string{"example.com/m/..."}, []ownOnlyCase{
		{"tests", []string{"-tests"}, []int{10}, nil},
		{"own packages", []string{"-own-packages-only"}, []int{10}, nil},
		{"tests and own packages", []string{"-tests", "-own-packages-only"}, []int{10}, nil},
	})
}

// It needs the extractor (RIVUS_RUST). The project has no build script and no macro, so where there is no sandbox it is
// run on the machine, as the other tests of the extractor do.
func TestOwnPackagesOnlyOfRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	app := filepath.Join(root, "app")
	lib := func(name, dep, text string) {
		writeTestFile(t, filepath.Join(root, name, "Cargo.toml"), "[package]\nname = \""+name+"\"\nversion = \"0.0.0\"\nedition = \"2021\"\n\n[dependencies]\n"+dep)
		writeTestFile(t, filepath.Join(root, name, "src", "lib.rs"), text)
	}
	lib("a", "b = { path = \"../b\" }\n", "pub fn pass(_v: &str) -> String { String::from(\"a\") }\npub fn via(v: &str) -> String { b::pass(v) }\npub use b::pass as pass_b;\n")
	lib("b", "", "pub fn pass(_v: &str) -> String { String::from(\"b\") }\n")
	lib("c", "", "pub fn pass(_v: &str) -> String { String::from(\"c\") }\n")
	writeTestFile(t, filepath.Join(app, "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.0.0\"\nedition = \"2021\"\n\n[dependencies]\na = { path = \"../a\" }\nc = { path = \"../c\" }\n\n[workspace]\n")
	lock := "version = 4\n"
	for _, p := range []struct {
		name string
		deps []string
	}{{"a", []string{"b"}}, {"app", []string{"a", "c"}}, {"b", nil}, {"c", nil}} {
		lock += "\n[[package]]\nname = \"" + p.name + "\"\nversion = \"0.0.0\"\n"
		if len(p.deps) > 0 {
			lock += "dependencies = [\n \"" + strings.Join(p.deps, "\",\n \"") + "\",\n]\n"
		}
	}
	writeTestFile(t, filepath.Join(app, "Cargo.lock"), lock)
	writeTestFile(t, filepath.Join(app, "src", "main.rs"), `fn source() -> String { String::from("x") }
fn sink(_v: &str) {}

fn main() {
    let v = source();
    sink(&a::pass(&v));
    sink(&a::via(&v));
    sink(&c::pass(&v));
    sink(&a::pass_b(&v));
    sink(&v);
}
`)
	rules := ownOnlyRules(t, "rust", "app::")
	const passA, viaA, passC, passB, own = 6, 7, 8, 9, 10
	all := []int{passA, viaA, passC, passB, own}
	common := append([]string{"-lang", "rust", "-C", app, "-no-project-rules", "-yes", "-rust-extractor", bin}, rules...)
	if runtime.GOOS != "darwin" {
		common = append(common, "-unsafe-host-exec")
	}
	runOwnOnly(t, []string{"RIVUS_RUST_EXTRACTOR=" + bin}, common, nil, []ownOnlyCase{
		{"without the flag", nil, []int{own}, nil},
		{"no dependency", []string{"-own-packages-only"}, all, []string{"a", "b", "c"}},
		{"one name", []string{"-own-packages-only", "-read-dep", "a"}, []int{viaA, passC, passB, own}, []string{"b", "c"}},
		{"behind an unnamed one", []string{"-own-packages-only", "-read-dep", "b"}, []int{passA, viaA, passC, own}, []string{"a", "c"}},
		{"allowed", []string{"-own-packages-only", "-allow-deps-under", filepath.Join(root, "c")}, []int{passA, viaA, passB, own}, []string{"a", "b"}},
		{"-body-replaced wins", []string{"-own-packages-only", "-read-dep", "a", "-read-dep", "c", "-body-replaced", "c"}, []int{viaA, passC, passB, own}, []string{"b"}},
	})
}
