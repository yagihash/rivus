package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A helper of a dependency that calls its callback from a closure of its own, as a span or a zone does, so that no caller
// can be told which argument is called. Passed a callback from more places than rivus keeps candidates (32), none is
// followed: the helper has one note in the output; with 32 places the flows are found and there is no note.
func TestCandidateLimitInDartDependencyIsSaid(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	// a pub cache laid out by hand, so that the package is read as a dependency: no network, and no `pub get`
	app, cache := filepath.Join(root, "app"), filepath.Join(root, "pubcache")
	dep := filepath.Join(cache, "hosted", "pub.dev", "tracer-1.0.0")
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var far, main, calls strings.Builder
	main.WriteString("import 'package:app/lab.dart';\nimport 'package:tracer/tracer.dart';\n")
	for _, n := range []int{32, 33} {
		fmt.Fprintf(&far, "Future<T> trace%d<T>(Future<T> Function() f) async {\n  Future<T> run() async => await f();\n  return await run();\n}\n", n)
		for i := 0; i < n; i++ {
			fmt.Fprintf(&main, "Future<void> c%d_%d() async { final id = source(); sink(await trace%d(() async => id)); }\n", n, i, n)
			fmt.Fprintf(&calls, "  c%d_%d();\n", n, i)
		}
	}
	write(filepath.Join(app, "lib", "main.dart"), main.String()+"void main() {\n"+calls.String()+"}\n")
	write(filepath.Join(app, "lib", "lab.dart"), "String source() => '';\nvoid sink(Object? x) {}\n")
	rules := modelAndRules(t, `model: test/dart_limit_dep
language: dart
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: package:app/lab.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:app/lab.dart#sink
  used_as: [{at: arg0, label: test/sink.command}]
`, `rules:
- rule: command
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.command}]}]
`)
	write(filepath.Join(app, "pubspec.yaml"), "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  tracer: ^1.0.0\n")
	write(filepath.Join(dep, "lib", "tracer.dart"), far.String())
	write(filepath.Join(dep, "pubspec.yaml"), "name: tracer\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")

	write(filepath.Join(app, ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[{"name":"tracer","rootUri":"file://`+filepath.ToSlash(dep)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)

	cmd := exec.Command(binary, append(append([]string{"analyze", "-lang", "dart"}, rules...), ".")...)
	cmd.Dir = app
	cmd.Env = append(os.Environ(), "PUB_CACHE="+cache, "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Sink struct {
				Func string `json:"func"`
			} `json:"sink"`
		} `json:"findings"`
		Uncertainties []struct {
			Func       string `json:"func"`
			Detail     string `json:"detail"`
			Dependency bool   `json:"dependency"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	for _, f := range r.Findings {
		if !strings.Contains(f.Sink.Func, "#c32_") {
			t.Errorf("a finding outside the callers under the limit: %s", f.Sink.Func)
		}
	}
	if len(r.Findings) != 32 {
		t.Errorf("%d findings, want the 32 of the callers under the limit", len(r.Findings))
	}
	var told []string
	for _, u := range r.Uncertainties {
		if u.Dependency && strings.HasPrefix(u.Detail, "candidate_limit: ") {
			told = append(told, u.Detail)
		}
	}
	if len(told) != 1 || !strings.Contains(told[0], "trace33") || !strings.Contains(told[0], "33 functions are passed to") {
		t.Errorf("want one note of the helper over the limit (trace33, 33 functions), got %q", told)
	}
}
