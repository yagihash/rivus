package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// In a recursion of a Dart dependency a call of a function value is not given what the called closure captured
// (internal/taint/capcycle_cut.go): the flow through it is lost, and a note at the function that makes the closure says so.
// Outside a recursion it is followed.
func TestDartDependencyRecursionDoesNotBindCaptures(t *testing.T) {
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
	write := func(name, text string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(root, "pubcache")
	depDir := filepath.Join(cache, "hosted", "pub.dev", "dep-1.0.0")
	write("pubcache/hosted/pub.dev/dep-1.0.0/pubspec.yaml", "name: dep\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")
	write("pubcache/hosted/pub.dev/dep-1.0.0/lib/dep.dart", `String same(String s) => s;
String run(String Function() f) => f();
String once(String x) => run(() => same(x));
String spin(String Function() f, int n) {
  if (n > 0) return spin(f, n - 1);
  return f();
}
String again(String x) => spin(() => same(x), 1);
`)
	write("app/pubspec.yaml", "name: cc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  dep: ^1.0.0\n")
	write("app/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"dep","rootUri":"file://`+filepath.ToSlash(depDir)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"cc","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)
	rules := modelAndRules(t, `model: test/dart_capcycle
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:cc/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:cc/lib.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	write("app/lib/lib.dart", `import 'package:dep/dep.dart';
String source() => 'x';
void sink(Object o) {}
void onceF() { sink(once(source())); }
void againLostF() { sink(again(source())); }
`)
	run := func() []byte {
		cmd := exec.Command(binary, append(append([]string{"analyze"}, rules...), "./...")...)
		cmd.Dir = filepath.Join(root, "app")
		cmd.Env = append(os.Environ(), "PUB_CACHE="+cache, "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		return out
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
		Uncertainties []struct{ Kind, Func, Detail string } `json:"uncertainties"`
	}
	if err := json.Unmarshal(run(), &r); err != nil {
		t.Fatal(err)
	}
	var found, noted []string
	for _, f := range r.Findings {
		found = append(found, f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:])
	}
	for _, u := range r.Uncertainties {
		if strings.Contains(u.Detail, "recursion of a Dart dependency") {
			noted = append(noted, u.Func[strings.LastIndex(u.Func, "#")+1:])
		}
	}
	slices.Sort(found)
	if want := []string{"onceF"}; !slices.Equal(found, want) {
		t.Errorf("findings from %v, want %v", found, want)
	}
	if want := []string{"again"}; !slices.Equal(noted, want) {
		t.Errorf("notes at %v, want %v", noted, want)
	}
}
