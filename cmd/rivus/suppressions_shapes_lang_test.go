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

// shapeRows are the rows of the rule file of a shape test, for the functions human, humanNumber, llm and llmNumber
// named with prefix.
func shapeRows(prefix string) string {
	out := "propagators:\n"
	for _, n := range []string{"human", "humanNumber"} {
		out += "  - {symbol: \"" + prefix + n + "\", pure: true, origin: human}\n"
	}
	for _, n := range []string{"llm", "llmNumber"} {
		out += "  - {symbol: \"" + prefix + n + "\", pure: true, origin: llm, rationale: r, model_version: m, decided_at: \"2026-01-01\"}\n"
	}
	return "replaces_bodies: true\n" + out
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
	write(t, filepath.Join(dir, "rules.yaml"), `ruleset: rivus/shapes@1
sources:
  - {symbol: "package:shapes/main.dart#source", labels: [user_input]}
sinks:
  - {symbol: "package:shapes/main.dart#sink", category: test}
`+shapeRows("package:shapes/main.dart#"))
	write(t, filepath.Join(dir, "lib", "main.dart"), `String source() => '';
void sink(Object? s) {}
String human(String s) => '';
int humanNumber(String s) => 0;
String llm(String s) => '';
int llmNumber(String s) => 0;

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

void llmString() { sink(llm(source())); }
void llmNumberResult() { sink(llmNumber(source())); }
void llmUnused() { llm(source()); }
void llmParam(String x) { sink(llm(x)); }
`)
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, "analyze", "-lang", "dart", "-rules", "rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	want := []string{
		"flowString dart:core#String.replaceAll builtin",
		"flowUnused dart:core#String.replaceAll builtin",
		"humanString package:shapes/main.dart#human human",
		"humanUnused package:shapes/main.dart#human human",
		"llmString package:shapes/main.dart#llm llm",
		"llmUnused package:shapes/main.dart#llm llm",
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
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	write(t, rules, `ruleset: rivus/shapes@1
sources:
  - {symbol: "shapes::source", labels: [user_input]}
sinks:
  - {symbol: "shapes::sink", category: test}
`+shapeRows("shapes::"))
	write(t, filepath.Join(dir, "src", "lib.rs"), `#![allow(non_snake_case, unused_must_use)]
pub fn source() -> String { String::new() }
pub fn sink<T>(_s: T) {}
pub fn human(_s: String) -> String { String::new() }
pub fn humanNumber(_s: String) -> usize { 0 }
pub fn llm(_s: String) -> String { String::new() }
pub fn llmNumber(_s: String) -> usize { 0 }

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

pub fn llmString() { sink(llm(source())); }
pub fn llmNumberResult() { sink(llmNumber(source())); }
pub fn llmUnused() { llm(source()); }
pub fn llmParam(x: String) { sink(llm(x)); }
`)
	args := []string{"analyze", "-lang", "rust", "-C", dir, "-no-project-rules", "-yes", "-rust-extractor", bin, "-rules", rules}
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
		"llmString shapes::llm llm",
		"llmUnused shapes::llm llm",
		"pureString std::env::var builtin",
		"pureUnused std::env::var builtin",
	}
	if got := runShapes(t, cmd); !reflect.DeepEqual(got, want) {
		t.Errorf("suppressions = %q\nwant %q", got, want)
	}
}
