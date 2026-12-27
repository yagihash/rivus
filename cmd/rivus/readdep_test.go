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

// readDepReport is what the tests of -own-packages-only and -read-dep look at in the output of analyze.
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
		{"no dependency", []string{"-own-packages-only"}, []int{throughA, throughB, throughC}, []string{"package:a", "package:b", "package:c"}},
		// what a named dependency imports is not read
		{"one name", []string{"-own-packages-only", "-read-dep", "package:a"}, []int{throughB, throughC}, []string{"package:b", "package:c"}},
		{"two names", []string{"-own-packages-only", "-read-dep", "package:b", "-read-dep", "package:a"}, []int{throughC}, []string{"package:c"}},
		{"-body-replaced wins", []string{"-own-packages-only", "-read-dep", "package:a", "-read-dep", "package:c", "-body-replaced", "package:c"}, []int{throughB, throughC}, []string{"package:b"}},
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

// b is reached only through a, which is not named: it is read all the same. The app calls passB, which a exports and b
// declares, so a finding says that b's body was not read.
func TestDartReadDepReadsADependencyBehindAnUnnamedOne(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	cache := filepath.Join(filepath.Dir(app), "cache")
	writeTestFile(t, filepath.Join(cache, "a", "lib", "a.dart"), "export 'package:b/b.dart';\n")
	writeTestFile(t, filepath.Join(app, "lib", "app.dart"), `import 'dart:io';
import 'package:a/a.dart';

void handle(HttpRequest r) {
  var v = r.uri.queryParameters['x']!;
  Process.runSync(passB(v), []);
}
`)
	for _, c := range []struct {
		name    string
		args    []string
		sinks   []int
		notRead []string
	}{
		{"no name", nil, []int{6}, []string{"package:a", "package:b"}},
		{"b", []string{"-read-dep", "package:b"}, nil, []string{"package:a"}},
	} {
		r, stderr, err := runReadDep(t, env, append(c.args, "-own-packages-only", "-C", app)...)
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, stderr)
		}
		if got := r.sinks(); !slices.Equal(got, c.sinks) {
			t.Errorf("%s: sinks %v, want %v", c.name, got, c.sinks)
		}
		if got := r.Summary.DependenciesNotRead; !slices.Equal(got, c.notRead) {
			t.Errorf("%s: not read %v, want %v", c.name, got, c.notRead)
		}
	}
}

// addDependency adds a package to the package_config.json of app, at rootURI as the file writes it.
func addDependency(t *testing.T, app, name, rootURI string) {
	t.Helper()
	path := filepath.Join(app, ".dart_tool", "package_config.json")
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := `{"name":"` + name + `","rootUri":"` + rootURI + `","packageUri":"lib/"},`
	writeTestFile(t, path, strings.Replace(string(old), `"packages":[`, `"packages":[`+entry, 1))
}

// A package under -allow-deps-under is project code: it is read under -own-packages-only.
func TestDartReadDepReadsTheAllowedPackages(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	other := filepath.Join(filepath.Dir(app), "other")
	writeTestFile(t, filepath.Join(other, "d", "pubspec.yaml"), "name: d\nenvironment:\n  sdk: ^3.8.0\n")
	writeTestFile(t, filepath.Join(other, "d", "lib", "d.dart"), "String passD(String v) => 'd';\n")
	addDependency(t, app, "d", "../../other/d")
	writeTestFile(t, filepath.Join(app, "lib", "app.dart"), `import 'dart:io';
import 'package:d/d.dart';

void handle(HttpRequest r) {
  var v = r.uri.queryParameters['x']!;
  Process.runSync(passD(v), []);
}
`)
	r, stderr, err := runReadDep(t, env, "-own-packages-only", "-allow-deps-under", other, "-C", app)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got := r.sinks(); len(got) != 0 {
		t.Errorf("sinks %v: the function of d that drops the value was not read", got)
	}
	if got := r.Summary.DependenciesNotRead; slices.Contains(got, "package:d") {
		t.Errorf("not read %v", got)
	}
}

// A dependency declared for development that the code imports is said to be read only when it is.
func TestDartReadDepDevDependencyNotRead(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	cache := filepath.Join(filepath.Dir(app), "cache")
	writeTestFile(t, filepath.Join(cache, "m", "pubspec.yaml"), "name: m\nenvironment:\n  sdk: ^3.8.0\n")
	writeTestFile(t, filepath.Join(cache, "m", "lib", "m.dart"), "String passM(String v) => 'm';\n")
	addDependency(t, app, "m", "../../cache/m")
	writeTestFile(t, filepath.Join(app, "pubspec.yaml"), "name: app\nenvironment:\n  sdk: ^3.8.0\ndependencies:\n  a: any\n  c: any\ndev_dependencies:\n  m: any\n")
	writeTestFile(t, filepath.Join(app, "lib", "dev.dart"), "import 'package:m/m.dart';\n\nString use(String v) => passM(v);\n")
	for _, c := range []struct {
		name string
		said bool
	}{{"package:a", false}, {"package:m", true}} {
		_, stderr, err := runReadDep(t, env, "-own-packages-only", "-read-dep", c.name, "-C", app)
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, stderr)
		}
		if got := strings.Contains(stderr, "declared for development (m): it is read"); got != c.said {
			t.Errorf("-read-dep %s: said that m is read: %v, want %v\n%s", c.name, got, c.said, stderr)
		}
	}
}

func TestDartReadDepUnknownName(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	_, stderr, err := runReadDep(t, env, "-own-packages-only", "-read-dep", "package:no_such", "-C", app)
	if err == nil || !strings.Contains(stderr, "package:no_such is not in the package_config.json") {
		t.Errorf("err %v\n%s", err, stderr)
	}
}

// The flags that say two things, a name that is not one, and a language that cannot do it stop the run before the code is
// read.
func TestReadDepFlagsRefused(t *testing.T) {
	t.Parallel()
	named := multiFlag{"package:a"}
	for _, c := range []struct {
		langs []string
		irm   bool
		c     common
		want  string
	}{
		{[]string{"dart"}, false, common{readDep: named}, "give both"},
		{[]string{"dart"}, false, common{ownPackagesOnly: true, noDeps: true}, "-no-deps"},
		{nil, true, common{ownPackagesOnly: true}, "-ir"},
		{[]string{"dart"}, false, common{ownPackagesOnly: true, readDep: multiFlag{"a"}}, "not the name"},
		{[]string{"dart"}, false, common{ownPackagesOnly: true, readDep: multiFlag{"package:a/..."}}, "not the name"},
		{[]string{"go"}, false, common{ownPackagesOnly: true, readDep: named}, "a Dart package, and there is no Dart code"},
		{[]string{"rust"}, false, common{ownPackagesOnly: true, readDep: multiFlag{"a/b"}}, "not the name of a Rust crate"},
		{[]string{"go"}, false, common{ownPackagesOnly: true, readDep: multiFlag{"a b"}}, "-read-dep"},
		{[]string{"go"}, false, common{ownPackagesOnly: true}, ""},
		{[]string{"go", "rust", "dart"}, false, common{ownPackagesOnly: true, readDep: multiFlag{"package:a", "serde", "example.com/a/..."}}, ""},
		{[]string{"dart"}, false, common{ownPackagesOnly: true, readDep: named}, ""},
		{[]string{"go"}, false, common{noDeps: true}, ""},
	} {
		err := withRead(c.c).checkOwnPackages(c.langs, c.irm)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v %v noDeps=%v own=%v: %v, want %q", c.langs, c.c.readDep, c.c.noDeps, c.c.ownPackagesOnly, err, c.want)
		}
	}
}

// An index made with -own-packages-only and -read-dep is another file than one made with other names, the same one however the names are
// ordered, and a question about it reads the code as it was made.
func TestDartReadDepInTheIndex(t *testing.T) {
	t.Parallel()
	app, env := readDepProject(t)
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, app, env, "index", "-lang", "dart", "-db", db, "-own-packages-only", "-read-dep", "package:b", "-read-dep", "package:a")
	fresh := func(args ...string) bool {
		info := graphInfoOf(t, binary, app, env, append([]string{"-db", db, "-C", app}, args...)...)
		return info.Snapshot.Fresh != nil && *info.Snapshot.Fresh
	}
	if !fresh() {
		t.Error("a question without the flag does not take the names of the file")
	}
	if !fresh("-own-packages-only", "-read-dep", "package:a", "-read-dep", "package:b", "-read-dep", "package:a") {
		t.Error("the same names in another order are not the same index")
	}
	if fresh("-own-packages-only", "-read-dep", "package:a") || fresh("-own-packages-only") || fresh("-no-deps") {
		t.Error("other names are the same index")
	}
}
