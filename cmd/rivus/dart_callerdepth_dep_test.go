package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A dependency that calls the callback it was given inside a retry, as a transaction or an HTTP client does. The callers
// are followed only a few calls up: one more wrapper and the flow through the callback's result is not found, and the
// function of the dependency that calls it has to say so, also beside a near caller. The wrapper that is near enough has the finding and no note.
func TestCallerDepthLimitInDartDependencyIsSaid(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, call string
		findings   int
		note       bool
		operands   int // of the note: a call with no function tells them, one with some does not
	}{
		{"near", "sink(await Tx().run((n) async => source()));", 1, false, 0},
		{"one wrapper more", "sink(await Db().run((n) async => source()));", 0, true, 1},
		{"clean callback", "source(); sink(await Tx().run((n) async => 'ok'));", 0, false, 0},
		// the near caller gives a candidate, so the call is not left without one: the farther caller is still to be said
		{"near beside one wrapper more", "sink(await Db().run((n) async => source())); await Tx().run((n) async => 'ok');", 0, true, 0},
		{"two near callers", "sink(await Tx().run((n) async => source())); await Tx().run((n) async => 'ok');", 1, false, 0},
		// the note says what was not followed, not what it carried: it is there for a far caller with no source too
		{"one wrapper more, clean callback", "source(); sink(await Db().run((n) async => 'ok'));", 0, true, 1},
		{"near beside one wrapper more with the clean callback", "sink(await Tx().run((n) async => source())); await Db().run((n) async => 'ok');", 1, true, 0},
		{"two callers one wrapper more", "sink(await Db().run((n) async => source())); sink(await Db().run((n) async => 'ok'));", 0, true, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			// a pub cache laid out by hand, so that the package is read as a dependency: no network, and no `pub get`
			app, cache := filepath.Join(root, "app"), filepath.Join(root, "pubcache")
			dep := filepath.Join(cache, "hosted", "pub.dev", "store-1.0.0")
			write := func(path, content string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(dep, "lib", "store.dart"), `
typedef Body = Future<String> Function(int n);
Future<String> retry(Future<String> Function() f) async => await f();
class Tx {
  Future<String> once(Body f) async => await f(1);
  Future<String> run(Body f) async => await retry(() => once(f));
}
class Db {
  Future<String> run(Body f) async => Tx().run(f);
}
`)
			write(filepath.Join(dep, "pubspec.yaml"), "name: store\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")
			write(filepath.Join(app, "lib", "main.dart"), "import 'package:app/lab.dart';\nimport 'package:store/store.dart';\nFuture<void> main() async { "+c.call+" }\n")
			write(filepath.Join(app, "lib", "lab.dart"), "String source() => '';\nvoid sink(Object? x) {}\n")
			rules := modelAndRules(t, `model: test/dart_callerdepth_dep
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
			write(filepath.Join(app, "pubspec.yaml"), "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  store: ^1.0.0\n")
			write(filepath.Join(app, ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[{"name":"store","rootUri":"file://`+filepath.ToSlash(dep)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"app","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)

			cmd := exec.Command(binary, append(append([]string{"analyze", "-lang", "dart"}, rules...), ".")...)
			cmd.Dir = app
			cmd.Env = append(os.Environ(), "PUB_CACHE="+cache, "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			var r struct {
				Findings      []struct{} `json:"findings"`
				Uncertainties []struct {
					Kind       string     `json:"kind"`
					Operands   []struct{} `json:"operands"`
					Detail     string     `json:"detail"`
					Dependency bool       `json:"dependency"`
				} `json:"uncertainties"`
			}
			if err := json.Unmarshal(out, &r); err != nil {
				t.Fatal(err)
			}
			if len(r.Findings) != c.findings {
				t.Errorf("%d findings, want %d", len(r.Findings), c.findings)
			}
			var told []string
			for _, u := range r.Uncertainties {
				if u.Dependency && strings.HasPrefix(u.Detail, "caller_depth_limit: ") {
					told = append(told, u.Detail)
					if u.Kind != "depth_limit" || len(u.Operands) != c.operands {
						t.Errorf("a note of kind %q with %d operands, want depth_limit with %d", u.Kind, len(u.Operands), c.operands)
					}
				}
			}
			if c.note && (len(told) != 1 || !strings.Contains(told[0], "once")) {
				t.Errorf("want one note of the function that calls the callback (once), got %q", told)
			}
			if !c.note && len(told) != 0 {
				t.Errorf("want no note, got %q", told)
			}
		})
	}
}
