package main

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

const dartUnmodeledPack = `model: rivus/dart/tele-replace
language: dart
library: {module: tele}
bodies:
  default: replaced_by_rows
  packages: ["package:tele"]
  reason: the rows stand for tele
checked: [{package: tele, versions: ">=1.0.0 <2.0.0", checked_with: 1.2.0, how: compared_with_bodies, "on": "2026-01-01"}]
entries:
  - function: "package:tele/tele.dart#tagged"
    moves: [{from: arg0, to: result}]
  - function: "package:tele/tele.dart#Box.shown"
    moves: [{from: recv, to: result}]
  - function: "package:tele/tele.dart#Box.put"
    moves: [{from: arg0, to: recv}]
  - function: "package:tele/tele.dart#Made.new"
    moves: [{from: arg0, to: result}]
  - function: "package:tele/tele.dart#fixed"
    moves: [{from: arg0, to: result}]
  - function: "package:tele/tele.dart#moved"
    moves: [{from: arg0, to: result}]
`

// Each function of the library drops what it is given, unless its name or comment says otherwise: a finding through one
// says that it was assumed to pass it, and its body was not read.
const dartUnmodeledLib = `export 'src/moved.dart';

String tagged(String s) => '';
String bare(String s) => '';
String fixed(String s) => '';

class Box {
  String _v = '';
  String get shown => '';
  String get blank => '';
  String get held => _v;
  set put(String v) {}
  set lose(String v) {}
  set keep(String v) {
    _v = v;
  }
}

class Made {
  Made(String s) : v = '';
  Made.lost(String s) : v = '';
  Made.kept(this.v);
  final String v;
}

class Op {
  String operator +(String s) => '';
  String later(String s) => (() => '')();
}

extension Cut on String {
  String cut() => '';
}

// The result is b.
String pick({required String a, required String b}) => b;

external String outside(String s);

class Far {
  external Far(String s);
  external factory Far.make(String s);
  external String get near;
  external String back(String s);
  external String field;
  String v = '';
}

class Sub extends Far {
  Sub(super.s);
}
`

// writeDartUnmodeledProject makes a package of a hand-made pub cache that the application reads as a dependency.
func writeDartUnmodeledProject(t *testing.T, body string) (dir, cache string) {
	t.Helper()
	root := t.TempDir()
	cache = filepath.Join(root, "pubcache")
	dep := filepath.Join(cache, "hosted", "pub.dev", "tele-1.2.0")
	writeTree(t, root, map[string]string{
		"pubcache/hosted/pub.dev/tele-1.2.0/pubspec.yaml":  "name: tele\nversion: 1.2.0\nenvironment:\n  sdk: ^3.10.0\n",
		"pubcache/hosted/pub.dev/tele-1.2.0/lib/tele.dart": dartUnmodeledLib,
		// declared here, named by the rows as the library exports it
		"pubcache/hosted/pub.dev/tele-1.2.0/lib/src/moved.dart": "String moved(String s) => '';\n",
		"app/pubspec.yaml": "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  tele: ^1.0.0\n",
		"app/pubspec.lock": "packages:\n  tele:\n    dependency: \"direct main\"\n    source: hosted\n    version: \"1.2.0\"\n",
		"app/.dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"tele","rootUri":"file://` + filepath.ToSlash(dep) +
			`","packageUri":"lib/","languageVersion":"3.10"},{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`,
		"app/rules.yaml": `model: t/app
language: dart
entries:
  - function: package:app/lib.dart#source
    value_from: [{at: result, label: http.request}]
  - function: package:app/lib.dart#sink
    used_as: [{label: process.program, at: arg0}]
`,
		"app/lib/lib.dart": `import 'package:tele/tele.dart';
String source() => 'x';
void sink(Object o) {}
void main() {
  final q = source();
  ` + body + `
}
`,
	})
	return filepath.Join(root, "app"), cache
}

func analyzeDartReading(t *testing.T, dir string, read bool, flags ...string) *report.Report {
	t.Helper()
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	o.readUnmodeled = read
	args := append([]string{"-C", dir, "-lang", "dart"}, flags...)
	if rules := filepath.Join(dir, "rules.yaml"); fileExists(rules) {
		args = append(args, "-rules", rules)
	}
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// useShippedEnds gives the source and the sink of the project to what rivus ships and takes the user's rule file away. A
// test that sets on a pack's rule set what no file can say needs it: a user's file makes the run read the pack's file.
func useShippedEnds(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "lib", "lib.dart")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ends := strings.NewReplacer(
		"import 'package:tele/tele.dart';", "import 'dart:io';\nimport 'package:tele/tele.dart';",
		"String source() => 'x';", "String source() => stdin.readLineSync()!;",
		"void sink(Object o) {}", "void sink(Object o) {\n  Process.run(o as String, []);\n}")
	writeTree(t, dir, map[string]string{"lib/lib.dart": ends.Replace(string(src))})
	if err := os.Remove(filepath.Join(dir, "rules.yaml")); err != nil {
		t.Fatal(err)
	}
}

// dartReadingEnv points the analysis at the extractor of the tree and at the pub cache of the project.
func dartReadingEnv(t *testing.T, cache string) {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("RIVUS_DART_EXTRACTOR", dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	t.Setenv("PUB_CACHE", cache)
}

func TestReadUnmodeledDart(t *testing.T) {
	for _, c := range []struct {
		name string
		body string
		// findings and left are what the option gives; offFindings is what there is without it.
		findings, left, offFindings int
		// unread is a call with no body to read: the option keeps the findings and the notes that there are without it.
		unread bool
		// step is a step of a path that the option gives: a call with no body to read, under one that is read.
		step string
	}{
		{name: "function with a row", body: "sink(tagged(q));", findings: 1, offFindings: 1},
		{name: "function with no row", body: "sink(bare(q));", findings: 0, offFindings: 1},
		{name: "getter with a row", body: "final b = Box()..put = q; sink(b.shown);", findings: 1, offFindings: 1},
		{name: "getter with no row", body: "final b = Box()..put = q; sink(b.blank);", findings: 0, offFindings: 1},
		{name: "setter with a row", body: "final b = Box(); b.put = q; sink(b.shown);", findings: 1, offFindings: 1},
		{name: "setter with no row that drops", body: "final b = Box(); b.lose = q; sink(b.held);", findings: 0, offFindings: 0},
		{name: "setter with no row that keeps", body: "final b = Box(); b.keep = q; sink(b.held);", findings: 1, offFindings: 0},
		{name: "constructor with a row", body: "sink(Made(q));", findings: 1, offFindings: 1},
		{name: "constructor with no row that drops", body: "sink(Made.lost(q).v);", findings: 0, offFindings: 1},
		{name: "constructor with no row that keeps", body: "sink(Made.kept(q).v);", findings: 1, offFindings: 1},
		{name: "named argument that is dropped", body: "sink(pick(b: 'y', a: q));", findings: 0, offFindings: 1},
		{name: "named argument that is returned", body: "sink(pick(b: q, a: 'y'));", findings: 1, offFindings: 1},
		{name: "operator with no row", body: "sink(Op() + q);", findings: 0, offFindings: 1},
		{name: "closure with no row", body: "sink(Op().later(q));", findings: 0, offFindings: 1},
		{name: "extension method with no row", body: "sink(q.cut());", findings: 0, offFindings: 1},
		{name: "external function", body: "sink(outside(q));", findings: 1, offFindings: 1, unread: true},
		{name: "external constructor", body: "sink(Far(q));", findings: 1, offFindings: 1, unread: true},
		{name: "external constructor called by a subclass", body: "sink(Sub(q));", findings: 1, offFindings: 1, step: "call package:tele/tele.dart#Far.new (unmodeled)"},
		{name: "external getter", body: "sink(Far(q).near);", findings: 1, offFindings: 1, unread: true},
		{name: "external field", body: "final f = Far(''); f.field = q; sink(f.field);", findings: 1, offFindings: 1, unread: true},
		{name: "external factory", body: "sink(Far.make(q));", findings: 1, offFindings: 1, unread: true},
		{name: "external method", body: "sink(Far('').back(q));", findings: 1, offFindings: 1, unread: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			shipPacks(t, dartUnmodeledPack)
			dir, cache := writeDartUnmodeledProject(t, c.body)
			dartReadingEnv(t, cache)
			rep := analyzeDartReading(t, dir, true)
			if got := len(rep.Findings); got != c.findings {
				t.Errorf("with the option: %d findings, want %d", got, c.findings)
			}
			if b, err := json.Marshal(rep.Findings); err != nil || !strings.Contains(string(b), c.step) {
				t.Errorf("no path has the step %q: %s (%v)", c.step, b, err)
			}
			off := analyzeDartReading(t, dir, false)
			if got := len(off.Findings); got != c.offFindings {
				t.Errorf("without the option: %d findings, want %d", got, c.offFindings)
			}
			if got, want := dartNotes(rep), dartNotes(off); c.unread && !slices.Equal(got, want) {
				t.Errorf("notes %v, want the ones without the option: %v", got, want)
			}
		})
	}
}

// dartNotes is the kind and the function of each uncertainty, sorted.
func dartNotes(rep *report.Report) []string {
	var out []string
	for _, u := range rep.Uncertainties {
		out = append(out, u.Kind+" "+u.Symbol)
	}
	slices.Sort(out)
	return out
}

// A declaration of a type leaves the external constructor of the type assumed too.
func TestReadUnmodeledDartType(t *testing.T) {
	pack := strings.Replace(dartUnmodeledPack, `  default: replaced_by_rows
  packages: ["package:tele"]
`, `  replaced_by_rows: [{type: "package:tele/tele.dart#Far"}]
`, 1)
	shipPacks(t, pack)
	dir, cache := writeDartUnmodeledProject(t, "sink(Far(q));")
	dartReadingEnv(t, cache)
	rep, off := analyzeDartReading(t, dir, true), analyzeDartReading(t, dir, false)
	if len(rep.Findings) != 1 {
		t.Errorf("with the option: %d findings, want 1", len(rep.Findings))
	}
	if got, want := dartNotes(rep), dartNotes(off); !slices.Equal(got, want) || len(want) == 0 {
		t.Errorf("notes %v, want the ones without the option: %v", got, want)
	}
}

// Only the functions that a row stands for are left out, and not what the user declared; what the flags leave unread
// stays assumed.
func TestReadUnmodeledDartLeftOut(t *testing.T) {
	shipPacks(t, dartUnmodeledPack)
	dir, cache := writeDartUnmodeledProject(t,
		"sink(bare(q)); sink(tagged(q)); sink(fixed(q)); final b = Box()..put = q; sink(b.shown); sink(Made(q));")
	dartReadingEnv(t, cache)

	// the rows: tagged, fixed, Box.shown, Box.put (the setter), Made.new
	if got := bodiesLeftOut(analyzeDartReading(t, dir, true)); got != 5 {
		t.Errorf("bodies left out with the option: %d, want the 5 that have a row", got)
	}
	for name, flags := range map[string][]string{
		"-body-replaced":     {"-body-replaced", "package:tele"},
		"-own-packages-only": {"-own-packages-only"},
		"-no-deps":           {"-no-deps"},
	} {
		rep := analyzeDartReading(t, dir, true, flags...)
		if n := len(rep.Findings); n == 0 {
			t.Errorf("%s: %d findings, want some: the bodies are not read", name, n)
		}
		if !slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
			return u.Kind == "unmodeled_library_call" && strings.HasSuffix(u.Symbol, "#bare")
		}) {
			t.Errorf("%s: no note says that bare is assumed: %+v", name, rep.Uncertainties)
		}
	}
}

// A row whose signature is not the function's is not used, so the body is read; one that names a function or a type to
// read anyway has its body read although the row stands for it. Without the option neither changes anything.
func TestReadUnmodeledDartSignaturesAndReadAnyway(t *testing.T) {
	const tagged, moved = "package:tele/tele.dart#tagged", "package:tele/tele.dart#moved"
	const shown, put, made = "package:tele/tele.dart#Box.shown", "package:tele/tele.dart#Box.put", "package:tele/tele.dart#Made.new"
	const boxBody = "final b = Box()..put = q; sink(b.shown);"
	for _, c := range []struct {
		name          string
		body          string
		signature     map[string]string
		anyway, types []string
		// later puts the rows with a signature in a pack that is added after the code is read
		later bool
		// left is how many bodies the rows stand for
		findings, left int
	}{
		{name: "signature of the version", body: "sink(tagged(q));", signature: map[string]string{tagged: "String Function(String)"}, findings: 1, left: 1},
		{name: "another signature", body: "sink(tagged(q));", signature: map[string]string{tagged: "String Function(int)"}, findings: 0, left: 0},
		{name: "signature that is no type", body: "sink(tagged(q));", signature: map[string]string{tagged: "not a type"}, findings: 0, left: 0},
		{name: "another signature, by the exported name", body: "sink(moved(q));", signature: map[string]string{moved: "String Function(int)"}, findings: 0, left: 0},
		{name: "signature of the version, by the exported name", body: "sink(moved(q));", signature: map[string]string{moved: "String Function(String)"}, findings: 1, left: 1},
		{name: "getter with another signature", body: boxBody, signature: map[string]string{shown: "int Function()"}, findings: 0, left: 1},
		{name: "getter and setter with their signatures", body: boxBody,
			signature: map[string]string{shown: "String Function()", put: "void Function(String)"}, findings: 1, left: 2},
		{name: "constructor with another signature", body: "sink(Made(q).v);", signature: map[string]string{made: "Made Function(int)"}, findings: 0, left: 0},
		{name: "another signature in a pack added after the read", body: "sink(bare(q));",
			signature: map[string]string{"package:tele/tele.dart#bare": "String Function(int)"}, later: true, findings: 0, left: 0},
		{name: "signature of the version in a pack added after the read", body: "sink(bare(q));",
			signature: map[string]string{"package:tele/tele.dart#bare": "String Function(String)"}, later: true, findings: 1, left: 1},
		{name: "function read anyway", body: "sink(tagged(q));", anyway: []string{tagged}, findings: 1, left: 0},
		{name: "type read anyway", body: boxBody, types: []string{"package:tele/tele.dart#Box"}, findings: 1, left: 0},
		{name: "external constructor of a type read anyway", body: "sink(Far(q));", types: []string{"package:tele/tele.dart#Far"}, findings: 1, left: 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			packs := []string{dartUnmodeledPack}
			if c.later {
				rows := "model: rivus/dart/tele-rows\nlanguage: dart\nlibrary: {module: tele}\n" +
					"checked: [{package: tele, versions: \">=1.0.0 <2.0.0\", checked_with: 1.2.0, how: snippets, \"on\": \"2026-01-01\"}]\nentries:\n"
				for sym := range c.signature {
					rows += "  - function: \"" + sym + "\"\n    moves: [{from: arg0, to: result}]\n"
				}
				packs = append(packs, rows)
			}
			shipPacks(t, packs...)
			all, err := loadShippedPacks(builtin.All)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range all {
				rs, err := p.RuleSet()
				if err != nil {
					t.Fatal(err)
				}
				for i := range rs.Propagators {
					rs.Propagators[i].Signature = c.signature[rs.Propagators[i].Symbol]
				}
				if rs.BodyReplaced != nil {
					rs.ReadAnyway, rs.ReadAnywayTypes = c.anyway, c.types
				}
			}
			dir, cache := writeDartUnmodeledProject(t, c.body)
			useShippedEnds(t, dir)
			dartReadingEnv(t, cache)
			rep := analyzeDartReading(t, dir, true)
			if got, left := len(rep.Findings), bodiesLeftOut(rep); got != c.findings || left != c.left {
				t.Errorf("with the option: %d findings and %d bodies left out, want %d and %d", got, left, c.findings, c.left)
			}
			// every row and every external function passes what it is given
			if got := len(analyzeDartReading(t, dir, false).Findings); got != 1 {
				t.Errorf("without the option: %d findings, want 1", got)
			}
		})
	}
}
