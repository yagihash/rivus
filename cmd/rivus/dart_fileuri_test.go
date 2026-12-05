package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A Dart file that calls a function of another file through a relative import (a file: URI, not package:) that the
// extractor does not read: the call is not followed, and the output says so at the position of the call, with an
// uncertainty that has a file and a line. Without it the flow source -> pass -> sink that the call stands in would be
// a miss that nobody sees (a result of "no finding" would look like "nothing there").
//
// The two shapes: the file is outside the package (the harness of a benchmark, `../../harness/rt.dart`), and the file is
// in the package but not under lib/ (`../harness/rt.dart`).
func TestDartFileURIImportThatIsNotReadIsSaidAtTheCall(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	const rules = `ruleset: rivus/dart-fileuri@1
sources:
  - symbol: package:app/src.dart#source
    labels: [user_input]
sinks:
  - symbol: package:app/src.dart#sink
    category: test
`
	for name, c := range map[string]struct{ harness, importPath string }{
		"outside-package": {"harness/rt.dart", "../../harness/rt.dart"},
		"inside-package":  {"app/harness/rt.dart", "../harness/rt.dart"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			for rel, text := range map[string]string{
				"rules.yaml":                         rules,
				c.harness:                            "String pass(String s) => s;\n",
				"app/pubspec.yaml":                   "name: app\nenvironment:\n  sdk: ^3.8.0\n",
				"app/lib/src.dart":                   "String source() => 'x';\nvoid sink(String s) {}\n",
				"app/lib/app.dart":                   "import 'src.dart';\nimport '" + c.importPath + "';\n\nvoid run() {\n  final v = source();\n  sink(pass(v));\n}\n",
				"app/.dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"app","rootUri":"../","packageUri":"lib/"}]}`,
			} {
				path := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(binary, "analyze", "-lang", "dart", "-C", filepath.Join(root, "app"), "-no-builtin-rules", "-rules", filepath.Join(root, "rules.yaml"), "-detail", "summary")
			cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			var r struct {
				Findings      []json.RawMessage `json:"findings"`
				Uncertainties []struct {
					Kind     string `json:"kind"`
					Func     string `json:"func"`
					Snippet  string `json:"snippet"`
					Position struct {
						File string `json:"file"`
						Line int    `json:"line"`
					} `json:"position"`
				} `json:"uncertainties"`
				LoadErrors []struct{ Message string } `json:"load_errors"`
			}
			if err := json.Unmarshal(out, &r); err != nil {
				t.Fatal(err)
			}
			// the call of the file that was not read has an uncertainty with a position, on the line of the call
			at := false
			for _, u := range r.Uncertainties {
				if strings.HasSuffix(u.Func, "app.dart#run") && u.Position.File == "lib/app.dart" && u.Position.Line == 6 && strings.Contains(u.Snippet, "pass(") {
					at = true
				}
			}
			if !at {
				t.Errorf("no uncertainty at the call of the function that was not read (lib/app.dart:6): %+v", r.Uncertainties)
			}
			// and the load error names the import, so that the cause is in the output too
			said := false
			for _, e := range r.LoadErrors {
				if strings.Contains(e.Message, c.importPath) {
					said = true
				}
			}
			if !said {
				t.Errorf("the load errors do not name the import %s: %+v", c.importPath, r.LoadErrors)
			}
		})
	}
}
