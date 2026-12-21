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

// readDepReport is what the tests of -read-dep look at in the output of analyze.
type readDepReport struct {
	Findings []struct {
		Sink struct {
			Position struct {
				Line int `json:"line"`
			} `json:"position"`
		} `json:"sink"`
	} `json:"findings"`
	Summary struct {
		DependenciesNotRead []string `json:"dependencies_not_read"`
		BodyReplaced        []struct {
			Package string `json:"package"`
		} `json:"body_replaced_packages"`
		Packs *struct {
			Reading *struct {
				DependenciesNotRead int `json:"dependencies_not_read"`
			} `json:"reading"`
		} `json:"packs"`
	} `json:"summary"`
}

// The lines of the sinks of readDepProject. Each value goes through a function of a dependency that drops it, so a
// finding at a line says that the function that drops it was not read.
const (
	throughA = 7
	throughB = 8 // through a, which calls b
	throughC = 9
)

func (r *readDepReport) sinks() []int {
	var out []int
	for _, f := range r.Findings {
		out = append(out, f.Sink.Position.Line)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// readDepProject is an app that uses the dependencies a and c, where a uses b, and runs what they give back. None of them
// gives back what it got. The second
// value is the environment that makes their directory the pub cache.
func readDepProject(t *testing.T) (string, []string) {
	t.Helper()
	root := t.TempDir()
	app, cache := filepath.Join(root, "app"), filepath.Join(root, "cache")
	lib := func(name, text string) {
		writeTestFile(t, filepath.Join(cache, name, "pubspec.yaml"), "name: "+name+"\nenvironment:\n  sdk: ^3.8.0\n")
		writeTestFile(t, filepath.Join(cache, name, "lib", name+".dart"), text)
	}
	lib("a", "import 'package:b/b.dart';\nString passA(String v) => 'a';\nString viaA(String v) => passB(v);\n")
	lib("b", "String passB(String v) => 'b';\n")
	lib("c", "String passC(String v) => 'c';\n")
	writeTestFile(t, filepath.Join(app, "pubspec.yaml"), "name: app\nenvironment:\n  sdk: ^3.8.0\ndependencies:\n  a: any\n  c: any\n")
	writeTestFile(t, filepath.Join(app, "lib", "app.dart"), `import 'dart:io';
import 'package:a/a.dart';
import 'package:c/c.dart';

void handle(HttpRequest r) {
  var v = r.uri.queryParameters['x']!;
  Process.runSync(passA(v), []);
  Process.runSync(viaA(v), []);
  Process.runSync(passC(v), []);
}
`)
	var packages []string
	for _, n := range []string{"a", "b", "c"} {
		packages = append(packages, `{"name":"`+n+`","rootUri":"../../cache/`+n+`","packageUri":"lib/"}`)
	}
	packages = append(packages, `{"name":"app","rootUri":"../","packageUri":"lib/"}`)
	writeTestFile(t, filepath.Join(app, ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[`+strings.Join(packages, ",")+`]}`)

	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	return app, []string{"PUB_CACHE=" + cache, "RIVUS_DART_EXTRACTOR=" + dart + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runReadDep(t *testing.T, env []string, args ...string) (*readDepReport, string, error) {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-lang", "dart"}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, stderr.String(), err
	}
	var r readDepReport
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	return &r, stderr.String(), nil
}

func TestDartReadDepReadsTheNamedDependenciesOnly(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	for _, c := range []struct {
		name    string
		args    []string
		sinks   []int
		notRead []string
	}{
		{"without the flag", nil, nil, nil},
		{"-read-deps", []string{"-read-deps"}, nil, nil},
		// what a named dependency imports is not read
		{"one name", []string{"-read-dep", "package:a"}, []int{throughB, throughC}, []string{"package:b", "package:c"}},
		{"two names", []string{"-read-dep", "package:b", "-read-dep", "package:a"}, []int{throughC}, []string{"package:c"}},
		{"-body-replaced wins", []string{"-read-dep", "package:a", "-read-dep", "package:c", "-body-replaced", "package:c"}, []int{throughB, throughC}, []string{"package:b"}},
	} {
		r, stderr, err := runReadDep(t, env, append(c.args, "-C", app)...)
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, stderr)
		}
		if got := r.sinks(); !slices.Equal(got, c.sinks) {
			t.Errorf("%s: sinks %v, want %v", c.name, got, c.sinks)
		}
		if got := r.Summary.DependenciesNotRead; !slices.Equal(got, c.notRead) {
			t.Errorf("%s: not read %v, want %v", c.name, got, c.notRead)
		}
		reading := 0
		if p := r.Summary.Packs; p != nil && p.Reading != nil {
			reading = p.Reading.DependenciesNotRead
		}
		if r.Summary.Packs != nil && r.Summary.Packs.Reading != nil && reading != len(c.notRead) {
			t.Errorf("%s: packs.reading says %d were not read, want %d", c.name, reading, len(c.notRead))
		}
		if c.name == "-body-replaced wins" && (len(r.Summary.BodyReplaced) != 1 || r.Summary.BodyReplaced[0].Package != "package:c") {
			t.Errorf("%s: replaced %+v", c.name, r.Summary.BodyReplaced)
		}
	}
}

func TestDartReadDepUnknownName(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	_, stderr, err := runReadDep(t, env, "-read-dep", "package:no_such", "-C", app)
	if err == nil || !strings.Contains(stderr, "package:no_such is not in the package_config.json") {
		t.Errorf("err %v\n%s", err, stderr)
	}
}

// The flags that say two things, and a name that is not one, stop the run before the code is read.
func TestReadDepFlagsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		langs []string
		c     common
		want  string
	}{
		{[]string{"dart"}, common{noDeps: true, readDep: multiFlag{"package:a"}}, "-no-deps"},
		{[]string{"dart"}, common{noDeps: true, readAllDeps: true}, "-no-deps"},
		{[]string{"dart"}, common{readAllDeps: true, readDep: multiFlag{"package:a"}}, "-read-deps"},
		{[]string{"dart"}, common{readDep: multiFlag{"a"}}, "not the name"},
		{[]string{"dart"}, common{readDep: multiFlag{"package:a/..."}}, "not the name"},
		{[]string{"go"}, common{readDep: multiFlag{"package:a"}}, "no Dart code"},
		{[]string{"go", "dart"}, common{readDep: multiFlag{"package:a"}}, ""},
		{[]string{"go"}, common{readAllDeps: true}, ""},
	} {
		err := c.c.checkReadDeps(c.langs)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v %v noDeps=%v all=%v: %v, want %q", c.langs, c.c.readDep, c.c.noDeps, c.c.readAllDeps, err, c.want)
		}
	}
}

// An index made with -read-dep is another file than one made with other names, the same one however the names are
// ordered, and a question about it reads the code as it was made.
func TestDartReadDepInTheIndex(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, app, env, "index", "-lang", "dart", "-db", db, "-read-dep", "package:b", "-read-dep", "package:a")
	fresh := func(args ...string) bool {
		info := graphInfoOf(t, binary, app, env, append([]string{"-db", db, "-C", app}, args...)...)
		return info.Snapshot.Fresh != nil && *info.Snapshot.Fresh
	}
	if !fresh() {
		t.Error("a question without the flag does not take the names of the file")
	}
	if !fresh("-read-dep", "package:a", "-read-dep", "package:b", "-read-dep", "package:a") {
		t.Error("the same names in another order are not the same index")
	}
	if fresh("-read-dep", "package:a") || fresh("-read-deps") {
		t.Error("other names are the same index")
	}
}
