package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// taint.TestOwnResultsDoNotTakeTheReceiverLabels, the way Rust writes it: a call of a method does not say which operand is
// the receiver, so the first one is it where it has the type of the method.
func TestRustOwnResultsDoNotTakeTheReceiverLabels(t *testing.T) {
	t.Parallel()
	const src = `pub struct Req { pub v: String }
pub struct Other { pub v: String }
pub trait Tr {
    fn tget(&self) -> String;
    fn assoc(o: &Req) -> String where Self: Sized;
}

impl Tr for Req {
    fn tget(&self) -> String { self.v.clone() }
    fn assoc(o: &Req) -> String { o.v.clone() }
}

pub fn input() -> String { String::new() }
pub fn out(_s: &str) {}

impl Req {
    pub fn none(&self) -> String { self.v.clone() }
    pub fn add(&self, s: String) -> String { s }
    pub fn kept(&self) -> String { self.v.clone() }
    pub fn join(o: &Other) -> String { o.v.clone() }
    pub fn merge(o: &Req) -> String { o.v.clone() }
    pub fn mov(&self, _o: &Req) -> String { String::new() }
}

fn ret(r: &Req) -> String { r.none() }

pub fn direct(r: &Req) { out(&r.none()); }
pub fn returned(r: &Req) { out(&ret(r)); }

pub fn kept_row(r: &Req) { out(&r.kept()); }
pub fn kept_arg(r: &Req) { out(&r.add(input())); }
pub fn kept_field(r: &Req) { out(&r.v); }
// no receiver: what is passed is an argument
pub fn kept_associated(o: &Other) { out(&Req::join(o)); }
// nor where the argument has the type of the impl: the parameter is not self
pub fn kept_merge(r: &Req) { out(&Req::merge(r)); }
pub fn kept_trait_associated(r: &Req) { out(&<Req as Tr>::assoc(r)); }

// an argument that is the receiver's own value is an argument
pub fn kept_same(r: &Req) { out(&r.mov(r)); }

pub fn of_trait(r: &Req) { out(&r.tget()); }
pub fn of_dyn(r: &Req) {
    let d: &dyn Tr = r;
    out(&d.tget());
}
`
	const file = `model: a/b
language: rust
entries:
- function: zz::input
  value_from: [{label: http.request, at: result0}]
- type: "&zz::Req"
  value_from: [{label: http.request, as: parameter}]
- type: "&zz::Other"
  value_from: [{label: http.request, as: parameter}]
- function: zz::Req::none
  value_from: none
- function: zz::Req::add
  value_from: none
- function: zz::Req::join
  value_from: none
- function: zz::Req::merge
  value_from: none
- function: zz::Req::mov
  value_from: none
  moves: [{from: arg1, to: result}]
- function: zz::Tr::tget
  value_from: none
- function: zz::Tr::assoc
  value_from: none
`
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"Cargo.toml": "[package]\nname = \"zz\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"src/lib.rs": src,
	})
	got := wholeSourceFindings(t, zooRustStream(t, dir), src, "fn ", file,
		"ruleset: t/sink\nsinks: [{symbol: \"zz::out\", args: [0], category: injection, accepts: [user_input]}]\n")
	if want := []string{"kept_arg", "kept_associated", "kept_field", "kept_merge", "kept_row", "kept_same", "kept_trait_associated"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}

// taint.TestOwnResultsDoNotTakeTheReceiverLabels, the way Dart writes it.
func TestDartOwnResultsDoNotTakeTheReceiverLabels(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	const src = `String input() => 'x';
class Req {
  String v = '';
  String none() => v;
  String add(String s) => v + s;
  String kept() => v;
}
void out(Object o) {}

String ret(Req r) => r.none();

void direct(Req r) { out(r.none()); }
void returned(Req r) { out(ret(r)); }

void keptRow(Req r) { out(r.kept()); }
void keptArg(Req r) { out(r.add(input())); }
void keptField(Req r) { out(r.v); }
`
	const file = `model: a/b
language: dart
entries:
- function: package:zz/lib.dart#input
  value_from: [{label: http.request, at: result0}]
- type: package:zz/lib.dart#Req
  value_from: [{label: http.request, as: parameter}]
- function: package:zz/lib.dart#Req.none
  value_from: none
- function: package:zz/lib.dart#Req.add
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
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	got := wholeSourceFindings(t, stream, src, "void ", file,
		"ruleset: t/sink\nsinks: [{symbol: \"package:zz/lib.dart#out\", args: [0], category: injection, accepts: [user_input]}]\n")
	if want := []string{"keptArg", "keptField", "keptRow"}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
