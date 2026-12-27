package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// shapeFiles writes the model file and the rule file of a shape test in dir, for the functions of language named with
// prefix: source, sink, and the two whose rows stand for their bodies and let nothing through.
func shapeFiles(t *testing.T, dir, language, prefix string) []string {
	t.Helper()
	q := func(name string) string { return `"` + prefix + name + `"` }
	model := "model: test/shapes\nlanguage: " + language + "\nlabels:\n  used_as: [{name: test/sink.shapes, means: the sink of the shapes}]\nentries:\n" +
		"- {function: " + q("source") + ", value_from: [{label: http.request, at: result}]}\n" +
		"- {function: " + q("sink") + ", used_as: [{label: test/sink.shapes, at: args}]}\n" +
		"- {function: " + q("human") + ", moves: none}\n- {function: " + q("humanNumber") + ", moves: none}\n" +
		"bodies:\n  reason: the rows stand for the bodies\n  replaced_by_rows: [{function: " + q("human") + "}, {function: " + q("humanNumber") + "}]\n"
	write(t, filepath.Join(dir, "model.yaml"), model)
	write(t, filepath.Join(dir, "rules.yaml"), "rules:\n- rule: shapes\n  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.shapes}]}]\n")
	return []string{"-rules", filepath.Join(dir, "model.yaml"), "-rules", filepath.Join(dir, "rules.yaml")}
}

func runShapes(t *testing.T, cmd *exec.Cmd) []string {
	t.Helper()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("analyze: %v\n%s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return suppressedIn(rep)
}

// TestSuppressionsOfEveryOrigin for Dart.
func TestSuppressionsOfEveryOriginDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "pubspec.yaml"), "name: shapes\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	rules := shapeFiles(t, dir, "dart", "package:shapes/main.dart#")
	write(t, filepath.Join(dir, "lib", "main.dart"), `String source() => '';
void sink(Object? s) {}
String human(String s) => '';
int humanNumber(String s) => 0;

void pureString() { sink(String.fromEnvironment(source())); }
void pureBool() { sink(source().startsWith('a')); }
void pureUnused() { String.fromEnvironment(source()); }
void pureConst() { sink(String.fromEnvironment('a')); }
void pureParam(String x) { sink(String.fromEnvironment(x)); }

void flowString() { sink('a'.replaceAll(source(), 'b')); }
void flowUnused() { 'a'.replaceAll(source(), 'b'); }
void flowConst() { sink('a'.replaceAll('b', 'c')); }
void flowParam(String x) { sink('a'.replaceAll(x, 'b')); }

void humanString() { sink(human(source())); }
void humanNumberResult() { sink(humanNumber(source())); }
void humanUnused() { human(source()); }
void humanParam(String x) { sink(human(x)); }
`)
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, append(append([]string{"analyze", "-lang", "dart"}, rules...), "./...")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	want := []string{
		"flowString dart:core#String.replaceAll builtin",
		"flowUnused dart:core#String.replaceAll builtin",
		"humanString package:shapes/main.dart#human human",
		"humanUnused package:shapes/main.dart#human human",
		"pureString dart:core#String.fromEnvironment builtin",
		"pureUnused dart:core#String.fromEnvironment builtin",
	}
	if got := runShapes(t, cmd); !reflect.DeepEqual(got, want) {
		t.Errorf("suppressions = %q\nwant %q", got, want)
	}
}

// TestSuppressionsOfEveryOrigin for Rust.
func TestSuppressionsOfEveryOriginRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"shapes\"\nversion = \"0.0.0\"\nedition = \"2021\"\n\n[workspace]\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 3\n\n[[package]]\nname = \"shapes\"\nversion = \"0.0.0\"\n")
	rules := shapeFiles(t, t.TempDir(), "rust", "shapes::")
	write(t, filepath.Join(dir, "src", "lib.rs"), `#![allow(non_snake_case, unused_must_use)]
pub fn source() -> String { String::new() }
pub fn sink<T>(_s: T) {}
pub fn human(_s: String) -> String { String::new() }
pub fn humanNumber(_s: String) -> usize { 0 }

pub fn pureString() { sink(std::env::var(source())); }
pub fn pureBool() { sink(source().starts_with("a")); }
pub fn pureUnused() { std::env::var(source()); }
pub fn pureConst() { sink(std::env::var("a")); }
pub fn pureParam(x: String) { sink(std::env::var(x)); }

pub fn flowString() { sink("a".replace(source().as_str(), "b")); }
pub fn flowUnused() { "a".replace(source().as_str(), "b"); }
pub fn flowConst() { sink("a".replace("b", "c")); }
pub fn flowParam(x: String) { sink("a".replace(x.as_str(), "b")); }

pub fn humanString() { sink(human(source())); }
pub fn humanNumberResult() { sink(humanNumber(source())); }
pub fn humanUnused() { human(source()); }
pub fn humanParam(x: String) { sink(human(x)); }
`)
	args := []string{"analyze", "-lang", "rust", "-C", dir, "-no-project-rules", "-yes", "-rust-extractor", bin}
	args = append(args, rules...)
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
	want := []string{
		"flowString std::str::replace builtin",
		"flowUnused std::str::replace builtin",
		"humanString shapes::human human",
		"humanUnused shapes::human human",
		"pureString std::env::var builtin",
		"pureUnused std::env::var builtin",
	}
	if got := runShapes(t, cmd); !reflect.DeepEqual(got, want) {
		t.Errorf("suppressions = %q\nwant %q", got, want)
	}
}
