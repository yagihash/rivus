package packs

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const ginPack = `model: rivus/go/gin
language: go
library: {module: github.com/gin-gonic/gin}
checked: [{package: github.com/gin-gonic/gin, versions: ">=1.9.0 <2.0.0", checked_with: 1.9.0, how: snippets, "on": "2026-12-18"}]
entries:
  - function: (*github.com/gin-gonic/gin.Context).Data
    used_as: [{label: html.markup, at: arg2}]
`

const dioPack = `model: rivus/dart/dio
language: dart
library: {module: dio}
checked: [{package: dio, versions: ">=5.0.0 <6.0.0", checked_with: 5.0.0, how: snippets, "on": "2026-12-18"}]
entries: []
`

const axumPack = `model: rivus/rust/axum
language: rust
library: {module: axum}
checked: [{package: axum, versions: ">=0.7.0 <0.8.0", checked_with: 0.7.0, how: snippets, "on": "2026-12-18"}]
entries: []
`

// grpc exists for two languages: the name alone names both.
const grpcGo = `model: rivus/go/grpc
language: go
library: {module: google.golang.org/grpc}
checked: [{package: google.golang.org/grpc, versions: ">=1.60.0 <2.0.0", checked_with: 1.60.0, how: snippets, "on": "2026-12-18"}]
entries: []
`
const grpcDart = `model: rivus/dart/grpc
language: dart
library: {module: grpc}
checked: [{package: grpc, versions: ">=3.0.0 <5.0.0", checked_with: 3.0.0, how: snippets, "on": "2026-12-18"}]
entries: []
`

// rulesFile is the rule file that makes sinks of the uses of the packs of a test.
const rulesFile = `rule_set: rivus/default
rules:
  - rule: xss
    pairs:
      - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: html.markup}]}
  - rule: command_injection
    pairs:
      - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: process.program}]}
`

func testPacks(t *testing.T) []*Pack {
	t.Helper()
	all, err := LoadFS(fstest.MapFS{
		"rules.yaml":     {Data: []byte(rulesFile)},
		"go-gin.yaml":    {Data: []byte(ginPack)},
		"dart-dio.yaml":  {Data: []byte(dioPack)},
		"rust-axum.yaml": {Data: []byte(axumPack)},
		"go-grpc.yaml":   {Data: []byte(grpcGo)},
		"dart-grpc.yaml": {Data: []byte(grpcDart)},
		"notes.txt":      {Data: []byte("not a pack")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func loadedRefs(s *Selection) []string {
	var out []string
	if s.Summary != nil {
		for _, l := range s.Summary.Loaded {
			out = append(out, l.Pack+":"+l.How)
		}
	}
	return out
}

func TestEmbeddedPacksAreValid(t *testing.T) {
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	if _, err := Hash(); err != nil {
		t.Fatal(err)
	}
}

func goLibs(modules map[string]string, versions map[string]string, pkgs ...string) *Deps {
	var units []Unit
	for _, p := range pkgs {
		units = append(units, Unit{"go", p})
	}
	return Libraries("", units, &GoBuild{PackageModules: modules, ModuleVersions: versions})
}

// A Go library is used when a package of its module is in the program, whether the project or a dependency reaches it: the
// requirement may be indirect, and a library that is required and not used loads nothing.
func TestSelectGoByUse(t *testing.T) {
	libs := goLibs(
		map[string]string{
			"github.com/gin-gonic/gin":        "github.com/gin-gonic/gin",
			"github.com/gin-gonic/gin/render": "github.com/gin-gonic/gin",
			"google.golang.org/grpc/codes":    "google.golang.org/grpc",
			"example.com/other":               "example.com/other",
		},
		map[string]string{"github.com/gin-gonic/gin": "v1.9.1", "google.golang.org/grpc": "v1.50.0", "example.com/other": "v0.1.0"},
		"github.com/gin-gonic/gin", "github.com/gin-gonic/gin/render", "example.com/other", "net/http")
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: libs})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"go/gin:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v (grpc is required and not used)", got, want)
	}
	l := sel.Summary.Loaded[0]
	if l.OutsideVerifiedVersions || len(l.Dependencies) != 1 || l.Dependencies[0] != (Use{Name: "github.com/gin-gonic/gin", Version: "v1.9.1", Range: InRange}) {
		t.Fatalf("loaded: %+v", l)
	}
	if len(sel.Sets) != 1 || sel.Sets[0].Origin != "builtin:go-gin.yaml" {
		t.Fatalf("sets: %v", sel.Sets)
	}
}

func TestSelectNoProgramLoadsNothingAutomatically(t *testing.T) {
	sel, err := Select(testPacks(t), Request{Auto: true})
	if err != nil || sel.Summary != nil || len(sel.Sets) != 0 {
		t.Fatalf("%v %+v", err, sel)
	}
}

func TestSelectOutsideRangeIsLoadedAndSaid(t *testing.T) {
	libs := goLibs(map[string]string{"github.com/gin-gonic/gin": "github.com/gin-gonic/gin"}, map[string]string{"github.com/gin-gonic/gin": "v1.7.0"}, "github.com/gin-gonic/gin")
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: libs})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"go/gin:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	l := sel.Summary.Loaded[0]
	if !l.OutsideVerifiedVersions || l.Dependencies[0].Range != OutsideRange || l.VerifiedVersions[0] != "github.com/gin-gonic/gin >=1.9.0 <2.0.0" {
		t.Fatalf("loaded: %+v", l)
	}
}

func TestSelectExcludeAndExplicit(t *testing.T) {
	libs := goLibs(map[string]string{"github.com/gin-gonic/gin": "github.com/gin-gonic/gin"}, map[string]string{"github.com/gin-gonic/gin": "v1.9.1"}, "github.com/gin-gonic/gin")
	all := testPacks(t)

	sel, err := Select(all, Request{Auto: true, Libraries: libs, Exclude: []string{"builtin:gin"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Sets) != 0 || !reflect.DeepEqual(sel.Summary.Excluded, []string{"go/gin"}) {
		t.Fatalf("exclude: sets %d, summary %+v", len(sel.Sets), sel.Summary)
	}

	// a pack the program does not use is not named as left out
	sel, err = Select(all, Request{Auto: true, Libraries: libs, Exclude: []string{"builtin:dio"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Summary.Excluded) != 0 {
		t.Fatalf("excluded: %v", sel.Summary.Excluded)
	}

	// explicit: loaded without the library, and with no use listed
	sel, err = Select(all, Request{Libraries: libs, Include: []string{"builtin:dart/dio"}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/dio:explicit"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	if len(sel.Summary.Loaded[0].Dependencies) != 0 {
		t.Fatalf("an explicit pack of a library the program does not use lists no dependency: %+v", sel.Summary.Loaded[0])
	}

	// the name without the language names the packs of every language
	sel, err = Select(all, Request{Include: []string{"builtin:grpc"}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/grpc:explicit", "go/grpc:explicit"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
}

func TestSelectRefusesWhatItCannotMeet(t *testing.T) {
	all := testPacks(t)
	for name, req := range map[string]Request{
		"unknown include": {Include: []string{"builtin:nope"}},
		"unknown exclude": {Exclude: []string{"builtin:nope"}},
		"both":            {Include: []string{"builtin:gin"}, Exclude: []string{"builtin:go/gin"}},
	} {
		if _, err := Select(all, req); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	_, err := Select(all, Request{Include: []string{"builtin:nope"}})
	if err == nil || !strings.Contains(err.Error(), "builtin:go/gin") {
		t.Errorf("the error lists the packs there are: %v", err)
	}
}

func TestSelectNothingToSayIsNoSummary(t *testing.T) {
	libs := goLibs(map[string]string{"example.com/other": "example.com/other"}, nil, "example.com/other")
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: libs})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary != nil || len(sel.Sets) != 0 {
		t.Fatalf("%+v", sel)
	}
}

// Dart: the packages the program uses, the indirect ones too (pubspec.lock lists them), with the versions of the lock.
func TestSelectDartByUseAndLock(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "pubspec.lock", "packages:\n  dio:\n    dependency: transitive\n    source: hosted\n    version: \"5.4.0\"\n  grpc:\n    dependency: \"direct dev\"\n    source: hosted\n    version: \"3.2.0\"\n")
	libs := Libraries(dir, []Unit{{"dart", "dio"}}, nil)
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: libs})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/dio:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	if u := sel.Summary.Loaded[0].Dependencies; len(u) != 1 || u[0] != (Use{Name: "dio", Version: "5.4.0", Range: InRange}) {
		t.Fatalf("dependencies: %+v", u)
	}
}

// Rust: the versions of a crate come from Cargo.lock, all of them when it has several.
func TestSelectRustVersionsFromLock(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "Cargo.lock", "[[package]]\nname = \"axum\"\nversion = \"0.7.5\"\nsource = \"registry+https://github.com/rust-lang/crates.io-index\"\n[[package]]\nname = \"axum\"\nversion = \"0.6.20\"\nsource = \"registry+https://github.com/rust-lang/crates.io-index\"\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: Libraries(dir, []Unit{{"rust", "axum"}}, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"rust/axum:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	l := sel.Summary.Loaded[0]
	// both versions are listed: the 0.6 one is outside the range
	if len(l.Dependencies) != 2 || l.Dependencies[0].Version != "0.6.20" || l.Dependencies[0].Range != OutsideRange || l.Dependencies[1].Range != InRange || !l.OutsideVerifiedVersions {
		t.Fatalf("loaded: %+v", l)
	}
}

func TestSelectSaysWhatItCouldNotRead(t *testing.T) {
	dir := t.TempDir()
	// Cargo.lock is missing: the crate is used, its version is not known
	// pubspec.lock is broken
	write(t, dir, "pubspec.lock", "packages: [\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: Libraries(dir, []Unit{{"rust", "axum"}, {"dart", "dio"}}, nil)})
	if err != nil {
		t.Fatal(err)
	}
	want := []Unread{
		{Lang: "dart", File: "pubspec.lock", Reason: reasonInvalid},
		{Lang: "rust", File: "Cargo.lock", Reason: reasonNoLock},
	}
	if !reflect.DeepEqual(sel.Summary.DepsUnread, want) {
		t.Fatalf("unread: %+v", sel.Summary.DepsUnread)
	}
	for _, l := range sel.Summary.Loaded {
		if l.Dependencies[0].Range != UnknownVersion || l.OutsideVerifiedVersions {
			t.Fatalf("loaded: %+v", l)
		}
	}
}

// A lock file that is not there is noted only when a pack of that language was loaded: otherwise the note is noise (a Dart
// application or a Rust crate that does not commit its lock file, and no pack of it applies).
func TestSelectNoLockIsNotNotedWhenNoPackOfTheLanguageLoads(t *testing.T) {
	dir := t.TempDir()
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: Libraries(dir, []Unit{{"dart", "path"}, {"rust", "serde"}}, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary != nil {
		t.Fatalf("summary: %+v", sel.Summary)
	}
}

func TestPackFileIsChecked(t *testing.T) {
	load := func(files ...string) error {
		fsys := fstest.MapFS{"rules.yaml": {Data: []byte(rulesFile)}}
		for i, body := range files {
			fsys[fmt.Sprintf("go-%d.yaml", i)] = &fstest.MapFile{Data: []byte(body)}
		}
		_, err := LoadFS(fsys)
		return err
	}
	if err := load(ginPack); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"no library":               {"library: {module: github.com/gin-gonic/gin}\n", "", "has no library"},
		"a pattern":                {"library: {module: github.com/gin-gonic/gin}", "library: {module: github.com/gin-gonic/*}", "github.com/gin-gonic/*"},
		"bad lang":                 {"language: go", "language: java", "java"},
		"bad name":                 {"model: rivus/go/gin", "model: rivus/go/Gin!", "Gin!"},
		"no dependencies":          {"library: {module: github.com/gin-gonic/gin}", "library: {modules: []}", "modules"},
		"unknown key in a library": {"library: {module: github.com/gin-gonic/gin}", "library: {module: github.com/gin-gonic/gin, extra: 1}", "extra"},
	} {
		body := strings.Replace(ginPack, c.old, c.new, 1)
		if err := load(body); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error that says %q", name, err, c.want)
		}
	}
	if err := load(ginPack, ginPack); err == nil {
		t.Error("two packs of the same name: no error")
	}
}

// A library whose range nobody wrote down (no record) loads the pack, and the version in use is outside the verified ones; a Go
// module with the major in its path is written with /v*.
func TestPackWithNoRecordAndMajorWildcard(t *testing.T) {
	body := `model: rivus/go/x
language: go
library: {module: example.com/x/v*}
entries: []
`
	all, err := LoadFS(fstest.MapFS{"go-x.yaml": {Data: []byte(body)}})
	if err != nil {
		t.Fatal(err)
	}
	libs := goLibs(map[string]string{"example.com/x/v3/sub": "example.com/x/v3"}, map[string]string{"example.com/x/v3": "v3.1.0"}, "example.com/x/v3/sub")
	sel, err := Select(all, Request{Auto: true, Libraries: libs})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary == nil || len(sel.Summary.Loaded) != 1 {
		t.Fatalf("summary: %+v", sel.Summary)
	}
	l := sel.Summary.Loaded[0]
	if !l.OutsideVerifiedVersions || len(l.Dependencies) != 1 || l.Dependencies[0].Range != OutsideRange || l.Dependencies[0].Name != "example.com/x/v3" {
		t.Fatalf("loaded: %+v", l)
	}
}

func readDirs(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for n, b := range files {
		write(t, dir, n, b)
	}
	return dir
}

// shelf_router asks for shelf only as a library below it: with the bodies of the dependencies not read nothing uses shelf, and the
// pack of shelf (its Request is a source) is not loaded. The result says so: pubspec.lock names shelf, and nothing says that the body that
// was not read reaches it (a candidate).
func TestNotLoadedBeyondReadDepthDart(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"pubspec.yaml": "name: app\ndependencies:\n  shelf_router: ^1.1.0\n",
		"pubspec.lock": "packages:\n  shelf:\n    dependency: transitive\n    source: hosted\n    version: \"1.4.1\"\n  shelf_router:\n    dependency: \"direct main\"\n    source: hosted\n    version: \"1.1.4\"\n",
	})
	uses := []UnitUse{{Unit: Unit{"dart", "shelf_router"}, FromProject: true, Caller: "app"}}
	run := func(r Reading) *Summary {
		all, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		sel, err := Select(all, Request{Auto: true, Libraries: LibrariesFrom(dir, uses, nil), Manifest: ReadManifest(dir, nil), Reading: r})
		if err != nil {
			t.Fatal(err)
		}
		return sel.Summary
	}
	sum := run(Reading{NoDeps: true})
	if len(sum.Loaded) != 1 || sum.Loaded[0].Pack != "dart/shelf_router" || sum.Loaded[0].UsedIn != "project" || sum.Loaded[0].ExampleCaller != "app" {
		t.Fatalf("loaded: %+v", sum.Loaded)
	}
	want := []NotLoaded{{Pack: "dart/shelf", Library: "shelf", Reason: BeyondReadDepth, Candidate: true}}
	if !reflect.DeepEqual(sum.NotLoaded, want) || sum.Reading == nil || !sum.Reading.NoDeps {
		t.Fatalf("not loaded: %+v reading %+v", sum.NotLoaded, sum.Reading)
	}
	// with every body read, shelf is only a name in the lock: nothing of it is listed (it is not a direct dependency)
	if sum := run(Reading{}); len(sum.NotLoaded) != 0 {
		t.Fatalf("not loaded: %+v", sum.NotLoaded)
	}
}

// A direct dependency that nothing uses, with every body read: no_use_in_program. A manifest that cannot be read names nothing (no
// row, no failure: deps_unread says the lock file), and -rules-exclude says excluded whether or not the program uses the library.
func TestNotLoadedNoUseUnreadableAndExcluded(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"pubspec.yaml": "name: app\ndependencies:\n  dio: ^5.0.0\n",
		"Cargo.toml":   "[package\n",
		"pubspec.lock": "packages: [\n",
	})
	libs := LibrariesFrom(dir, []UnitUse{{Unit: Unit{"dart", "grpc"}}}, nil)
	sel, err := Select(testPacks(t), Request{Auto: true, Libraries: libs, Manifest: ReadManifest(dir, nil), Exclude: []string{"builtin:dart/grpc"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []NotLoaded{
		{Pack: "dart/dio", Library: "dio", Reason: NoUseInProgram},
		{Pack: "dart/grpc", Library: "grpc", Reason: Excluded},
	}
	if !reflect.DeepEqual(sel.Summary.NotLoaded, want) {
		t.Fatalf("not loaded: %+v", sel.Summary.NotLoaded)
	}
	if len(sel.Summary.DepsUnread) != 1 || sel.Summary.DepsUnread[0].File != "pubspec.lock" {
		t.Fatalf("unread: %+v", sel.Summary.DepsUnread)
	}
}

// go.work: the requirements of the modules it uses are the project's, though dir has no go.mod.
func TestManifestOfAGoWorkspace(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"go.work":    "go 1.21\n\nuse (\n\t./app\n)\n",
		"app/go.mod": "module example.com/app\n\ngo 1.21\n\nrequire github.com/gin-gonic/gin v1.9.1\nrequire example.com/x v1 // indirect\n",
	})
	m := ReadManifest(dir, nil)
	if !m.Direct["go"]["github.com/gin-gonic/gin"] || m.Direct["go"]["example.com/x"] {
		t.Fatalf("direct: %v", m.Direct)
	}
}
