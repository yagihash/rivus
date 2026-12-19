package packs

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const ginPack = `ruleset: rivus/go/gin@1
pack:
  name: gin
  lang: go
  dependencies: [github.com/gin-gonic/gin]
verified_versions:
  - package: github.com/gin-gonic/gin
    versions: ">=1.9.0 <2.0.0"
    checked: 2026-12-18
sinks:
  - symbol: (*github.com/gin-gonic/gin.Context).Data
    category: xss
    args: [2]
`

const dioPack = `ruleset: rivus/dart/dio@1
pack:
  name: dio
  lang: dart
  dependencies: [dio]
verified_versions:
  - package: dio
    versions: ">=5.0.0 <6.0.0"
    checked: 2026-12-18
`

const axumPack = `ruleset: rivus/rust/axum@1
pack:
  name: axum
  lang: rust
  dependencies: [axum]
verified_versions:
  - package: axum
    versions: ">=0.7.0 <0.8.0"
    checked: 2026-12-18
`

// grpc exists for two languages: the name alone names both.
const grpcGo = `ruleset: rivus/go/grpc@1
pack:
  name: grpc
  lang: go
  dependencies: [google.golang.org/grpc]
verified_versions:
  - package: google.golang.org/grpc
    versions: ">=1.60.0 <2.0.0"
    checked: 2026-12-18
`
const grpcDart = `ruleset: rivus/dart/grpc@1
pack:
  name: grpc
  lang: dart
  dependencies: [grpc]
verified_versions:
  - package: grpc
    versions: ">=3.0.0 <5.0.0"
    checked: 2026-12-18
`

func testPacks(t *testing.T) []*Pack {
	t.Helper()
	all, err := LoadFS(fstest.MapFS{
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

func TestSelectGoDirectDependencyOnly(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", `module example.com/app

go 1.27

require github.com/gin-gonic/gin v1.9.1

require (
	google.golang.org/grpc v1.50.0 // indirect
	example.com/other v0.1.0
)
`)
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"go/gin:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v (grpc is only indirect)", got, want)
	}
	l := sel.Summary.Loaded[0]
	if l.OutsideVerifiedVersions || len(l.Dependencies) != 1 || l.Dependencies[0] != (Use{Name: "github.com/gin-gonic/gin", Version: "v1.9.1", Range: InRange}) {
		t.Fatalf("loaded: %+v", l)
	}
	if len(sel.Sets) != 1 || sel.Sets[0].Origin != "builtin:go-gin.yaml" {
		t.Fatalf("sets: %v", sel.Sets)
	}
}

func TestSelectOutsideRangeIsLoadedAndSaid(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module m\n\nrequire github.com/gin-gonic/gin v1.7.0\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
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
	dir := t.TempDir()
	write(t, dir, "go.mod", "module m\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	all := testPacks(t)

	sel, err := Select(all, Request{Auto: true, Dir: dir, Exclude: []string{"builtin:gin"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Sets) != 0 || !reflect.DeepEqual(sel.Summary.Excluded, []string{"go/gin"}) {
		t.Fatalf("exclude: sets %d, summary %+v", len(sel.Sets), sel.Summary)
	}

	// a pack the project does not depend on is not named as left out
	sel, err = Select(all, Request{Auto: true, Dir: dir, Exclude: []string{"builtin:dio"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Summary.Excluded) != 0 {
		t.Fatalf("excluded: %v", sel.Summary.Excluded)
	}

	// explicit: loaded without the dependency, and with no use listed
	sel, err = Select(all, Request{Dir: dir, Include: []string{"builtin:dart/dio"}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/dio:explicit"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	if len(sel.Summary.Loaded[0].Dependencies) != 0 {
		t.Fatalf("an explicit pack of a library the project does not use lists no dependency: %+v", sel.Summary.Loaded[0])
	}

	// the name without the language names the packs of every language
	sel, err = Select(all, Request{Dir: dir, Include: []string{"builtin:grpc"}})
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
		req.Dir = t.TempDir()
		if _, err := Select(all, req); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	_, err := Select(all, Request{Dir: t.TempDir(), Include: []string{"builtin:nope"}})
	if err == nil || !strings.Contains(err.Error(), "builtin:go/gin") {
		t.Errorf("the error lists the packs there are: %v", err)
	}
}

func TestSelectNothingToSayIsNoSummary(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module m\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary != nil || len(sel.Sets) != 0 {
		t.Fatalf("%+v", sel)
	}
	// no pack at all: no manifest is looked at, so a broken one is not a note
	write(t, dir, "go.mod", "module m\n\nrequire (\n")
	sel, err = Select(nil, Request{Auto: true, Dir: dir})
	if err != nil || sel.Summary != nil {
		t.Fatalf("%v %+v", err, sel)
	}
}

func TestSelectDartDirectDependenciesAndLock(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "pubspec.yaml", "name: app\ndependencies:\n  dio: ^5.0.0\ndev_dependencies:\n  grpc: ^3.0.0\n")
	write(t, dir, "pubspec.lock", "packages:\n  dio:\n    dependency: \"direct main\"\n    source: hosted\n    version: \"5.4.0\"\n  grpc:\n    dependency: \"direct dev\"\n    source: hosted\n    version: \"3.2.0\"\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/dio:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("without -tests: %v, want %v", got, want)
	}
	sel, err = Select(testPacks(t), Request{Auto: true, Dir: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"dart/dio:auto", "dart/grpc:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("with -tests: %v, want %v", got, want)
	}
}

func TestSelectRustWorkspaceAndRenamedCrate(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
	write(t, dir, "crates/web/Cargo.toml", "[package]\nname = \"web\"\n[dependencies]\nweb-framework = { package = \"axum\", version = \"0.7\" }\n")
	write(t, dir, "Cargo.lock", "[[package]]\nname = \"axum\"\nversion = \"0.7.5\"\nsource = \"registry+https://github.com/rust-lang/crates.io-index\"\n[[package]]\nname = \"axum\"\nversion = \"0.6.20\"\nsource = \"registry+https://github.com/rust-lang/crates.io-index\"\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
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
	// Cargo.lock is missing: the crate is known, its version is not
	write(t, dir, "Cargo.toml", "[dependencies]\naxum = \"0.7\"\n")
	// pubspec.yaml is broken
	write(t, dir, "pubspec.yaml", "dependencies: [\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := []Unread{
		{Lang: "dart", File: "pubspec.yaml", Reason: reasonInvalid},
		{Lang: "rust", File: "Cargo.lock", Reason: reasonNoLock},
	}
	if !reflect.DeepEqual(sel.Summary.DepsUnread, want) {
		t.Fatalf("unread: %+v", sel.Summary.DepsUnread)
	}
	l := sel.Summary.Loaded[0]
	if l.Pack != "rust/axum" || l.Dependencies[0].Range != UnknownVersion || l.OutsideVerifiedVersions {
		t.Fatalf("loaded: %+v", l)
	}
}

// A manifest without its lock file is noted only when a pack of that language was loaded: otherwise the note is noise (a Dart
// application or a Rust crate that does not commit its lock file, and no pack of it applies).
func TestSelectNoLockIsNotNotedWhenNoPackOfTheLanguageLoads(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "pubspec.yaml", "dependencies:\n  path: ^1.9.0\n")
	write(t, dir, "Cargo.toml", "[dependencies]\nserde = \"1\"\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary != nil {
		t.Fatalf("summary: %+v", sel.Summary)
	}
}

func TestPackFileIsChecked(t *testing.T) {
	for name, body := range map[string]string{
		"no pack block":         "ruleset: x@1\n",
		"a pattern":             strings.Replace(ginPack, "dependencies: [github.com/gin-gonic/gin]", "dependencies: [github.com/gin-gonic/*]", 1),
		"bad lang":              strings.Replace(ginPack, "lang: go", "lang: java", 1),
		"bad name":              strings.Replace(ginPack, "name: gin", "name: Gin!", 1),
		"no dependencies":       strings.Replace(ginPack, "dependencies: [github.com/gin-gonic/gin]", "dependencies: []", 1),
		"unknown key in a pack": strings.Replace(ginPack, "lang: go", "lang: go\n  extra: 1", 1),
	} {
		if _, err := LoadFS(fstest.MapFS{"go-x.yaml": {Data: []byte(body)}}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := LoadFS(fstest.MapFS{"go-a.yaml": {Data: []byte(ginPack)}, "go-b.yaml": {Data: []byte(ginPack)}}); err == nil {
		t.Error("two packs of the same name: no error")
	}
}

// A library whose range nobody wrote down (no record) loads the pack, and the version in use is outside the verified ones; a Go
// module with the major in its path is written with /v*.
func TestPackWithNoRecordAndMajorWildcard(t *testing.T) {
	body := `ruleset: rivus/go/x@1
pack:
  name: x
  lang: go
  dependencies: [example.com/x/v*]
`
	all, err := LoadFS(fstest.MapFS{"go-x.yaml": {Data: []byte(body)}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n\ngo 1.27\n\nrequire example.com/x/v3 v3.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sel, err := Select(all, Request{Auto: true, Dir: dir})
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
