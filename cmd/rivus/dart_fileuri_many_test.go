package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A file with two imports that are not read, one of them with a percent-encoded name ('my%20rt.dart' is the file
// "my rt.dart"): both are said as not read (the encoded one was taken for a file that does not exist), each has its own
// load error, summary.unread counts the two (it counts the load errors that are unread, one for each import), and stderr
// has a line for each of them, not for the first only.
func TestDartFileURIImportsThatAreNotReadAreAllSaid(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	const model = `model: test/dart_fileuri_many
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:app/src.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:app/src.dart#sink
  used_as: [{at: args, label: test/sink.test}]
`
	const rules = `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`
	root := t.TempDir()
	for rel, text := range map[string]string{
		"model.yaml":                         model,
		"rules.yaml":                         rules,
		"app/harness/my rt.dart":             "String pass(String s) => s;\n",
		"app/harness/other.dart":             "String pass2(String s) => s;\n",
		"app/pubspec.yaml":                   "name: app\nenvironment:\n  sdk: ^3.8.0\n",
		"app/lib/src.dart":                   "String source() => 'x';\nvoid sink(String s) {}\n",
		"app/lib/app.dart":                   "import 'src.dart';\nimport '../harness/my%20rt.dart';\nimport '../harness/other.dart';\n\nvoid run() {\n  sink(pass2(pass(source())));\n}\n",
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
	cmd := exec.Command(binary, "analyze", "-lang", "dart", "-C", filepath.Join(root, "app"), "-no-builtin-rules", "-rules", filepath.Join(root, "model.yaml"), "-rules", filepath.Join(root, "rules.yaml"), "-detail", "summary")
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v\n%s", err, stderr.String())
	}
	var r struct {
		LoadErrors []struct {
			Message string `json:"message"`
			Unread  bool   `json:"unread"`
		} `json:"load_errors"`
		Summary struct {
			Unread *struct {
				Packages int `json:"packages"`
			} `json:"unread"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	for _, imp := range []struct{ path, line string }{{"../harness/my%20rt.dart", "line 2"}, {"../harness/other.dart", "line 3"}} {
		said := false
		for _, e := range r.LoadErrors {
			if strings.HasPrefix(e.Message, ir.DependencyNotReadPrefix) && strings.Contains(e.Message, imp.path) && strings.Contains(e.Message, imp.line) && e.Unread {
				said = true
			}
			if strings.Contains(e.Message, "doesn't exist") {
				t.Errorf("a load error says that a file does not exist, and both do: %s", e.Message)
			}
		}
		if !said {
			t.Errorf("no load error says that %s (%s) is not read: %+v", imp.path, imp.line, r.LoadErrors)
		}
		if !strings.Contains(stderr.String(), "("+"import '"+imp.path+"' ("+imp.line+")") {
			t.Errorf("stderr has no line for %s: %s", imp.path, stderr.String())
		}
	}
	if r.Summary.Unread == nil || r.Summary.Unread.Packages != 2 {
		t.Errorf("summary.unread.packages: want 2 (one for each import), got %+v", r.Summary.Unread)
	}
}
