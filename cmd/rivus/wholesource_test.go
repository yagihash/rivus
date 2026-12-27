package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// wholeSourceFindings analyses the IR stream with the model file and the sink rules (the command does not read model
// files yet), and gives the names of the functions, found in src by head, that have a finding.
func wholeSourceFindings(t *testing.T, stream []byte, src, head, file, sinks string) []string {
	t.Helper()
	return modelFindings(t, stream, src, head, []modelfile.File{{Name: "m.yaml", Data: []byte(file)}}, sinks)
}

// modelFindings is wholeSourceFindings for several model files, which are layered.
func modelFindings(t *testing.T, stream []byte, src, head string, files []modelfile.File, sinks string) []string {
	t.Helper()
	files = append(slices.Clip(files), modelfile.File{Name: "sink.yaml", Data: []byte(sinks)})
	set, err := modelfile.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var sets []*model.RuleSet
	for _, f := range files {
		rs, err := layered.RuleSet(modelfile.FileID{Name: f.Name, Bundled: f.Bundled})
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	rules := model.Merge(sets...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	texts := ir.NewStreamTexts(prog)
	res := taint.New(g, texts, sites.Enumerate(ir.MemSource(prog), texts, rules), rules, taint.DefaultOptions()).Run()
	lines := strings.Split(src, "\n")
	var got []string
	for _, f := range res.Findings {
		for i := f.Sink.Position.Line - 1; i >= 0; i-- {
			if m := strings.Index(lines[i], head); m >= 0 {
				name, _, _ := strings.Cut(lines[i][m+len(head):], "(")
				got = append(got, name)
				break
			}
		}
	}
	slices.Sort(got)
	return slices.Compact(got)
}

// taint.TestWholeSourceDoesNotReachNamedFields, the way Dart writes it.
func TestDartWholeSourceDoesNotReachNamedFields(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	const src = `String input() => 'x';
class Url { String host = ''; }
class Req { String host = ''; Url url = Url(); String path = ''; }
class Box { Req r; Box(this.r); }
class Hooks { Url Function(Req)? f; }
Req get() => Req();
void out(Object o) {}

void direct() { out(get().host); }
void handler(Req r) { out(r.host); }
void read(Req r) { out(r.host); }
void passed() { read(get()); }
void boxed() { out(Box(get()).r.host); }
void alias() { final a = get(); final b = a; out(b.host); }

void keptUrl() { out(get().url.host); }
void keptPath() { out(get().path); }
void keptWritten() { final r = get(); r.host = input(); out(r.host); }
void keptCell() { final h = Hooks(); h.f = (x) => Url(); out(h.f!(get()).host); }
`
	const file = `model: a/b
language: dart
entries:
- function: package:zz/lib.dart#get
  value_from: [{label: http.request, at: result0}]
- function: package:zz/lib.dart#input
  value_from: [{label: http.request, at: result0}]
- type: package:zz/lib.dart#Req
  value_from: [{label: http.request, as: parameter}]
- field: package:zz/lib.dart#Req.host
  value_from: none
`
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"pubspec.yaml": "name: zz\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"lib/lib.dart": src,
	})
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", filepath.Join(extractor, "bin", "rivus_dart.dart"), dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	got := wholeSourceFindings(t, stream, src, "void ", file,
		`rules:
  - rule: injection
    pairs:
      - pair: input
        value_from: [{label: "http.*"}, {label: "rpc.*"}, {label: "cli.*"}, {label: "vcs.*"}, {label: archive.entry_name}, {label: validation.target}]
        used_as: [{function: "package:zz/lib.dart#out", at: arg0}]
`)
	if want := []string{"keptCell", "keptPath", "keptUrl", "keptWritten"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}

// taint.TestWholeSourceDoesNotReachNamedFields, the way Rust writes it.
func TestRustWholeSourceDoesNotReachNamedFields(t *testing.T) {
	t.Parallel()
	const src = `pub struct Url { pub host: String }
pub struct Req { pub host: String, pub url: Url, pub path: String }
pub struct Holder { pub r: Req }
pub fn input() -> String { String::new() }
pub fn get() -> Req { Req { host: String::new(), url: Url { host: String::new() }, path: String::new() } }
pub fn out(_s: &str) {}

pub fn direct() { out(&get().host); }
pub fn handler(r: &Req) { out(&r.host); }
pub fn read(r: &Req) { out(&r.host); }
pub fn passed() { read(&get()); }
pub fn boxed() { let h = Holder { r: get() }; out(&h.r.host); }
pub fn moved() { let a = get(); let b = a; out(&b.host); }

pub fn kept_url() { out(&get().url.host); }
pub fn kept_path() { out(&get().path); }
pub fn kept_written() { let mut r = get(); r.host = input(); out(&r.host); }
pub fn kept_opaque() { let r = std::hint::black_box(get()); out(&r.host); }
`
	const file = `model: a/b
language: rust
entries:
- function: zz::get
  value_from: [{label: http.request, at: result0}]
- function: zz::input
  value_from: [{label: http.request, at: result0}]
- type: "&zz::Req"
  value_from: [{label: http.request, as: parameter}]
- field: zz::Req.host
  value_from: none
`
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"Cargo.toml": "[package]\nname = \"zz\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"src/lib.rs": src,
	})
	got := wholeSourceFindings(t, zooRustStream(t, dir), src, "fn ", file,
		`rules:
  - rule: injection
    pairs:
      - pair: input
        value_from: [{label: "http.*"}, {label: "rpc.*"}, {label: "cli.*"}, {label: "vcs.*"}, {label: archive.entry_name}, {label: validation.target}]
        used_as: [{function: "zz::out", at: arg0}]
`)
	if want := []string{"kept_opaque", "kept_path", "kept_url", "kept_written"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
