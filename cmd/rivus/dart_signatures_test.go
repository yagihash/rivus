package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The signature of an entry of a user's model file is held against the Dart program. Where the function has another type,
// the entry is not used, so that the shipped row it replaced is in use again; one that Dart does not read is refused.
func TestSignatureOfDartModelEntry(t *testing.T) {
	const lib = `import 'dart:io';

Missing lost(String s) => throw '';
void run(String cmd) {}

void main() {
  Process.run(Uri.decodeComponent(stdin.readLineSync()!), []);
  run(stdin.readLineSync()!);
}
`
	// Uri.decodeComponent passes what it is given by a shipped row; run is a sink by the user's entry
	model := func(signature, sink, more string) string {
		return "model: example/sig\nlanguage: dart\nentries:\n- function: dart:core#Uri.decodeComponent\n" + signature + "  moves: none\n" +
			"- function: package:app/lib.dart#run\n" + sink + "  used_as: [{label: sql.statement, at: arg0}]\n" + more
	}
	const right = "  signature: String Function(String)\n"
	const wrong, wrongSink = "  signature: String Function(int)\n", "  signature: void Function(int)\n"
	dir := writeFiles(t, map[string]string{"pubspec.yaml": "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}]}`,
		"lib/lib.dart":                   lib})
	for _, c := range []struct {
		name, model string
		categories  []string
		checks      []string // result line actual or reason
		err         string
	}{
		{name: "no signature", model: model("", "", ""), categories: []string{"sql_injection"}},
		{name: "they fit", model: model(right, "  signature: void Function(String)\n", ""), categories: []string{"sql_injection"}},
		{name: "the replaced shipped row is back", model: model(wrong, "", ""), categories: []string{"command_injection", "sql_injection"},
			checks: []string{"mismatch 4 [String Function(String)]"}},
		{name: "a sink is left out", model: model("", wrongSink, ""), checks: []string{"mismatch 6 [void Function(String)]"}},
		{name: "a type that does not resolve", model: model("", "", "- function: package:app/lib.dart#lost\n  signature: void Function()\n  moves: none\n"),
			categories: []string{"sql_injection"}, checks: []string{"unverified 8 type_errors"}},
		{name: "a function the program does not have", model: model("", "", "- function: package:app/lib.dart#gone\n  signature: void Function()\n  moves: none\n"),
			categories: []string{"sql_injection"}},
		{name: "a signature that Dart does not read", model: model("", "  signature: func(string)\n", ""), err: "m.yaml:6: E-signature-syntax"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dartReadingEnv(t, t.TempDir())
			rule := writeFiles(t, map[string]string{"m.yaml": c.model}) + "/m.yaml"
			rep, _, err := analyzeReport(t, "-C", dir, "-lang", "dart", "-rules", rule, "./...")
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("error %v, want %q", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var categories []string
			for _, f := range rep.Findings {
				categories = append(categories, f.Category)
			}
			slices.Sort(categories)
			if !slices.Equal(categories, c.categories) {
				t.Errorf("findings %v, want %v", categories, c.categories)
			}
			var checks []string
			for _, s := range rep.Summary.SignatureChecks {
				why := s.Reason
				if len(s.Actual) > 0 {
					why = fmt.Sprint(s.Actual)
				}
				checks = append(checks, fmt.Sprintf("%s %d %s", s.Result, s.Line, why))
			}
			if !slices.Equal(checks, c.checks) {
				t.Errorf("signature checks %q, want %q", checks, c.checks)
			}
		})
	}
}
