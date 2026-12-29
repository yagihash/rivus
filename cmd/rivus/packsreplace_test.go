package main

import (
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
)

const telePack = `model: rivus/go/tele-replace
language: go
library: {module: example.com/tele}
bodies:
  default: replaced_by_rows
  packages: [example.com/tele/...]
  reason: the rows stand for tele
checked: [{package: example.com/tele, versions: ">=1.0.0 <2.0.0", checked_with: v1.2.0, how: compared_with_bodies, "on": "2026-01-01"}]
entries:
  - function: "example.com/tele.Tag"
    moves: [{from: arg0, to: result}]
`

const teleRulesFile = `rule_set: rivus/default
rules:
  - rule: command_injection
    pairs:
      - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: process.program}]}
`

// shipPacks puts a pack of the test in place of the shipped ones; the test must not be parallel.
func shipPacks(t *testing.T, of ...string) {
	t.Helper()
	load := loadShippedPacks
	t.Cleanup(func() { loadShippedPacks = load })
	shipped, err := load(builtin.All)
	if err != nil {
		t.Fatal(err)
	}
	// a rule of the sinks that the rows of a test say
	files := fstest.MapFS{"rules.yaml": {Data: []byte(teleRulesFile)}}
	for i, pack := range of {
		files[strconv.Itoa(i)+".yaml"] = &fstest.MapFile{Data: []byte(pack)}
	}
	extra, err := packs.LoadFS(files)
	if err != nil {
		t.Fatal(err)
	}
	loadShippedPacks = func(builtin.Scope) ([]*packs.Pack, error) { return append(extra, shipped...), nil }
}

// writeTeleProject is a program that vendors example.com/tele at the version: a vendor directory gives a version without the
// network.
func writeTeleProject(t *testing.T, version string) string {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"go.mod":             "module example.com/app\n\ngo 1.21\n\nrequire example.com/tele " + version + "\n",
		"vendor/modules.txt": "# example.com/tele " + version + "\n## explicit; go 1.21\nexample.com/tele\n",
		"vendor/example.com/tele/tele.go": `package tele

type Options struct{ Before func(string) string }

func Tag(s string) string { return helper(s) }

func helper(s string) string { return s }

func Init(o Options) {}
`,
		"main.go": `package main

import (
	"net/http"
	"os/exec"

	"example.com/tele"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		exec.Command(tele.Tag(r.URL.Query().Get("q"))).Run()
	})
}
`,
	})
	return root
}

func analyzeAt(t *testing.T, dir string, args ...string) *report.Report {
	t.Helper()
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	if err := fs.Parse(append([]string{"-C", dir}, args...)); err != nil {
		t.Fatal(err)
	}
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func packOf(rep *report.Report, ref string) (loaded *packs.Loaded, not *packs.NotLoaded) {
	s := rep.Summary.Packs
	for i := range s.Loaded {
		if s.Loaded[i].Pack == ref {
			loaded = &s.Loaded[i]
		}
	}
	for i := range s.NotLoaded {
		if s.NotLoaded[i].Pack == ref {
			not = &s.NotLoaded[i]
		}
	}
	return loaded, not
}

func TestReplacementPack(t *testing.T) {
	shipPacks(t, telePack)
	inRange := writeTeleProject(t, "v1.2.0")
	rows := filepath.Join(t.TempDir(), "reads.yaml")
	writeTree(t, filepath.Dir(rows), map[string]string{"reads.yaml": "model: t/reads\nlanguage: go\nbodies:\n  read_anyway: [{function: example.com/tele.Tag}]\nentries:\n  - function: example.com/tele.Tag\n    moves: [{from: arg0, to: result}]\n"})
	const ref = "go/tele-replace"
	for _, c := range []struct {
		name     string
		dir      string
		args     []string
		replaced bool
		reason   string
	}{
		{name: "in range", dir: inRange, replaced: true},
		{name: "outside the range", dir: writeTeleProject(t, "v0.9.0"), reason: packs.VersionOutsideVerified},
		{name: "excluded", dir: inRange, args: []string{"-rules-exclude", "builtin:tele-replace"}, reason: packs.Excluded},
		{name: "read-declared-bodies", dir: inRange, args: []string{"-read-declared-bodies"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			rep := analyzeAt(t, c.dir, c.args...)
			if len(rep.Findings) == 0 {
				t.Error("no finding: the flow through tele.Tag is lost")
			}
			got := len(rep.Summary.BodyReplacedPackages) > 0
			if got != c.replaced {
				t.Errorf("bodies replaced = %v, want %v: %+v", got, c.replaced, rep.Summary.BodyReplacedPackages)
			}
			l, not := packOf(rep, ref)
			if c.replaced && (l == nil || l.BodiesReplaced == 0) {
				t.Errorf("loaded = %+v, want the number of functions it left out", l)
			}
			if c.reason != "" && (l != nil || not == nil || not.Reason != c.reason) {
				t.Errorf("loaded = %+v, not loaded = %+v, want reason %s", l, not, c.reason)
			}
		})
	}
	t.Run("reads_body row", func(t *testing.T) {
		rep := analyzeAt(t, inRange, "-rules", rows)
		for _, p := range rep.Summary.BodyReplacedPackages {
			if p.Functions+p.FunctionsDeclared >= 3 {
				t.Errorf("tele.Tag was not read: %+v", p)
			}
		}
	})
}

// A function value that the package which is not read gets inside an options struct is not called by any row: the call is told.
func TestReplacementPackNotesHeldFunc(t *testing.T) {
	shipPacks(t, telePack)
	for name, call := range map[string]string{
		"composite literal": `tele.Init(tele.Options{Before: before})`,
		"field assigned":    "var o tele.Options\n\to.Before = func(s string) string { return s }\n\ttele.Init(o)",
		"no function":       `tele.Init(tele.Options{})`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeTeleProject(t, "v1.2.0")
			writeTree(t, dir, map[string]string{"main.go": "package main\n\nimport \"example.com/tele\"\n\nfunc before(s string) string { return s }\n\nfunc main() {\n\t_ = before\n\t" + call + "\n}\n"})
			n := 0
			for _, u := range analyzeAt(t, dir).Uncertainties {
				if u.Kind == "func_value_into_dependency" {
					n++
				}
			}
			if want := name != "no function"; (n > 0) != want {
				t.Errorf("notes = %d, want a note: %v", n, want)
			}
		})
	}
}

const dartTelePack = `model: rivus/dart/tele-replace
language: dart
library: {module: tele}
bodies:
  default: replaced_by_rows
  packages: ["package:tele"]
  reason: the rows stand for tele
checked: [{package: tele, versions: ">=1.0.0 <2.0.0", checked_with: 1.2.0, how: compared_with_bodies, "on": "2026-01-01"}]
entries:
  - function: "package:tele/tele.dart#tag"
    moves: [{from: arg0, to: result}]
`

// Dart: the version is that of pubspec.lock, known before the extractor runs. In the range, the package is not read and a
// function held by an object that is given to it is told; out of the range it is read.
func TestReplacementPackOfDart(t *testing.T) {
	if os.Getenv("RIVUS_DART_EXTRACTOR") == "" {
		dart := os.Getenv("RIVUS_DART")
		if dart == "" {
			skipOrFail(t, "RIVUS_DART")
		}
		extractor, err := filepath.Abs("../../extractor/dart/bin/rivus_dart.dart")
		if err != nil {
			t.Fatal(err)
		}
		dartTreeIR(t, dart, "monorepo/app", "monorepo/app", "monorepo/shared") // resolves the extractor's own packages
		t.Setenv("RIVUS_DART_EXTRACTOR", dart+" run "+extractor)
	}
	shipPacks(t, dartTelePack)
	for version, replaced := range map[string]bool{"1.2.0": true, "2.0.0": false} {
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			dep := filepath.ToSlash(filepath.Join(root, "tele"))
			writeTree(t, root, map[string]string{
				"tele/pubspec.yaml":                  "name: tele\nversion: " + version + "\nenvironment:\n  sdk: ^3.10.0\n",
				"tele/lib/tele.dart":                 "String tag(String s) => s;\n\nclass Options {\n  Options({this.before});\n  final String Function(String)? before;\n}\n\nvoid init(Options o) {}\n",
				"app/pubspec.yaml":                   "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  tele: any\n",
				"app/pubspec.lock":                   "packages:\n  tele:\n    dependency: \"direct main\"\n    description:\n      name: tele\n      url: \"https://pub.dev\"\n    source: hosted\n    version: \"" + version + "\"\nsdks:\n  dart: \">=3.10.0 <4.0.0\"\n",
				"app/.dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"tele","rootUri":"file://` + dep + `","packageUri":"lib/","languageVersion":"3.10"},{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`,
				"app/bin/main.dart":                  "import 'dart:io';\nimport 'package:tele/tele.dart';\n\nString before(String s) => s;\n\nFuture<void> main(List<String> args) async {\n  init(Options(before: before));\n  await Process.run(tag(stdin.readLineSync()!), []);\n}\n",
			})
			rep := analyzeAt(t, filepath.Join(root, "app"), "-lang", "dart", "-allow-deps-under", root)
			if len(rep.Findings) == 0 {
				t.Error("no finding: the flow through tag is lost")
			}
			if got := len(rep.Summary.BodyReplacedPackages) > 0; got != replaced {
				t.Errorf("bodies replaced = %v, want %v: %+v", got, replaced, rep.Summary.BodyReplacedPackages)
			}
			l, not := packOf(rep, "dart/tele-replace")
			if replaced && (l == nil || l.BodiesReplaced == 0) {
				t.Errorf("loaded = %+v, want the number of functions it left out", l)
			}
			if !replaced && (not == nil || not.Reason != packs.VersionOutsideVerified) {
				t.Errorf("not loaded = %+v", not)
			}
			noted := false
			for _, u := range rep.Uncertainties {
				noted = noted || u.Kind == "func_value_into_dependency"
			}
			if replaced && !noted {
				t.Error("no note for the function held by the object given to init")
			}
		})
	}
}

const teleSinkPack = `model: rivus/go/tele
language: go
library: {module: example.com/tele}
entries:
  - function: example.com/tele.Tag
    used_as: [{label: process.program, at: arg0}]
    moves: [{from: arg0, to: result}]
`

// telePackFile is telePack as a user writes it in a rule file.
const telePackFile = `model: rivus/go/tele-replace
language: go
library: {module: example.com/tele}
bodies:
  default: replaced_by_rows
  packages: [example.com/tele/...]
  reason: the rows stand for tele
entries:
  - function: example.com/tele.Tag
    moves: [{from: arg0, to: result}]
`

// A pack with the sources and sinks of a library and the replacement pack of the same library are loaded together.
func TestReplacementPackWithThePackOfTheLibrary(t *testing.T) {
	shipPacks(t, telePack, teleSinkPack)
	// with a model file of the user, the rules of the packs are those that the layering reads of the same list
	mine := filepath.Join(t.TempDir(), "mine.yaml")
	writeTree(t, filepath.Dir(mine), map[string]string{"mine.yaml": "model: t/mine\nlanguage: go\nentries: []\n"})
	for name, args := range map[string][]string{"alone": nil, "with a user's file": {"-rules", mine}} {
		t.Run(name, func(t *testing.T) {
			rep := analyzeAt(t, writeTeleProject(t, "v1.2.0"), args...)
			for _, ref := range []string{"go/tele-replace", "go/tele"} {
				if l, not := packOf(rep, ref); l == nil {
					t.Errorf("%s is not loaded: %+v", ref, not)
				}
			}
			if len(rep.Summary.BodyReplacedPackages) == 0 || len(rep.Findings) < 2 {
				t.Errorf("bodies replaced = %+v, findings = %d, want the library's sink and the program's", rep.Summary.BodyReplacedPackages, len(rep.Findings))
			}
		})
	}
}

// A model file of the user may be an edited copy of a shipped pack: it is still the user's file. Its `bodies` setting
// stands over the pack's, so what it leaves out is named as the file's and is not counted as the shipped pack's.
func TestUserCopyOfAPackIsNotThePack(t *testing.T) {
	shipPacks(t, telePack)
	replaced := func(t *testing.T, dir string, args ...string) (ofPack int, declared map[string]int) {
		t.Helper()
		rep := analyzeAt(t, dir, args...)
		l, _ := packOf(rep, "go/tele-replace")
		if l == nil {
			t.Fatal("the pack is not loaded")
		}
		declared = map[string]int{}
		for _, p := range rep.Summary.BodyReplacedPackages {
			declared[filepath.Base(p.DeclaredIn)] += p.Functions + p.FunctionsDeclared
		}
		return l.BodiesReplaced, declared
	}
	want, _ := replaced(t, writeTeleProject(t, "v1.2.0"))
	if want == 0 {
		t.Fatal("the pack left nothing out")
	}
	check := func(t *testing.T, ofPack int, declared map[string]int) {
		t.Helper()
		if ofPack != 0 || declared["mine.yaml"] != want {
			t.Errorf("of the pack %d, declared %v, want none of the pack and %d of mine.yaml", ofPack, declared, want)
		}
	}
	t.Run("-rules", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "mine.yaml")
		writeTree(t, filepath.Dir(file), map[string]string{"mine.yaml": telePackFile})
		ofPack, declared := replaced(t, writeTeleProject(t, "v1.2.0"), "-rules", file)
		check(t, ofPack, declared)
	})
	t.Run("project rules", func(t *testing.T) {
		dir := writeTeleProject(t, "v1.2.0")
		writeTree(t, dir, map[string]string{".rivus/rules/mine.yaml": telePackFile})
		ofPack, declared := replaced(t, dir)
		check(t, ofPack, declared)
	})
}
