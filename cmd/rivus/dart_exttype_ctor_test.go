package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// `extension type Meters(String n)` writes a constructor of its own (the primary constructor): it takes the value of
// the representation and makes the object that holds it. The extractor has to write it out, or a call of it is "the
// function has no body and no model" and the flow through it is announced as one that is not known.
func TestDartExtensionTypeConstructorCarriesTheValue(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: dx\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	write("rules.yaml", `ruleset: t/dx@1
sources:
  - symbol: package:dx/lib.dart#source
    labels: [user_input]
sinks:
  - symbol: package:dx/lib.dart#sink
    args: [0]
    category: c
`)
	write("lib/lib.dart", `String source() => 'x';
void sink(String s) {}
extension type Meters(String n) {
  String doubled() => n + n;
}
void viaConstructor() { sink(Meters(source()).doubled()); }
void otherValue() { source(); sink(Meters('k').doubled()); }
`)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
		Uncertainties []struct {
			Kind   string `json:"kind"`
			Symbol string `json:"symbol"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, f := range r.Findings {
		found[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
	}
	if !found["viaConstructor"] {
		t.Errorf("the value given to the constructor of the extension type does not reach its member: %v", found)
	}
	if found["otherValue"] {
		t.Errorf("a value that was not given to the constructor reaches the sink: %v", found)
	}
	for _, u := range r.Uncertainties {
		if u.Kind == "unmodeled_library_call" && strings.Contains(u.Symbol, "Meters") {
			t.Errorf("the constructor of the extension type is called as a function without a body: %s", out)
		}
	}
}
