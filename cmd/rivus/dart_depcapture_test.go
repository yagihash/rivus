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

// A function of a Dart dependency calls a callback of the project and returns its result: what the callback captured
// comes back (internal/taint/capcells.go). The dependency has the shape of a tracing library: a static function, a hub
// with two implementations, a FutureOr result. A function whose name ends in F has a flow, one that ends in C has none.
// storedKnownMissC is a flow that is not followed: the dependency keeps the callback in a field and calls it later.
func TestDartDependencyReturnsWhatTheCallbackCaptured(t *testing.T) {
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
	// a pub cache laid out by hand, so that the package is read as a dependency: no network, and no `pub get`
	cache := filepath.Join(root, "pubcache")
	depDir := filepath.Join(cache, "hosted", "pub.dev", "dep-1.0.0")
	write("pubcache/hosted/pub.dev/dep-1.0.0/pubspec.yaml", "name: dep\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")
	write("pubcache/hosted/pub.dev/dep-1.0.0/lib/dep.dart", `import 'dart:async';

typedef Callback<T> = FutureOr<T> Function(int span);

abstract class Hub {
  FutureOr<T> start<T>(Callback<T> callback);
  T startSync<T>(T Function(int span) callback);
}

class NoOpHub implements Hub {
  @override
  FutureOr<T> start<T>(Callback<T> callback) => callback(0);
  @override
  T startSync<T>(T Function(int span) callback) => callback(0);
}

class RealHub implements Hub {
  @override
  FutureOr<T> start<T>(Callback<T> callback) => callback(1);
  @override
  T startSync<T>(T Function(int span) callback) => callback(1);
}

class Tracer {
  static Hub hub = NoOpHub();
  static Future<T> startSpan<T>(Callback<T> callback) async => await hub.start(callback);
  static T startSpanSync<T>(T Function(int span) callback) => hub.startSync(callback);
}

void init() {
  Tracer.hub = RealHub();
}

T run<T>(T Function() f) => f();

class Box {
  Box(this.f);
  final String Function() f;
  String get() => f();
}
`)
	write("app/pubspec.yaml", "name: dc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  dep: ^1.0.0\n")
	write("app/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"dep","rootUri":"file://`+filepath.ToSlash(depDir)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"dc","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)
	rules := modelAndRules(t, `model: test/dart_depcapture
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:dc/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:dc/lib.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	write("app/lib/lib.dart", `import 'package:dep/dep.dart';
String source() => 'x';
void sink(Object o) {}
void capturedLocalF() async { final x = source(); sink(await Tracer.startSpan((s) async => x)); }
Future<String> work(String id) async => await Tracer.startSpan((s) async => id);
void capturedParamF() async { sink(await work(source())); }
String workSync(String id) => Tracer.startSpanSync((s) => id);
void capturedParamSyncF() { sink(workSync(source())); }
void topLevelF() { final x = source(); sink(run(() => x)); }
void otherCallbackC() { sink(run(() => 'ok')); }
void unusedCaptureC() { final x = source(); sink(run(() { x.length; return 'ok'; })); }
void storedKnownMissC() { final x = source(); sink(Box(() => x).get()); }
`)
	cmd := exec.Command(binary, append(append([]string{"analyze"}, rules...), "./...")...)
	cmd.Dir = filepath.Join(root, "app")
	cmd.Env = append(os.Environ(), "PUB_CACHE="+cache, "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, f := range r.Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
		found = append(found, name)
	}
	slices.Sort(found)
	want := []string{"capturedLocalF", "capturedParamF", "capturedParamSyncF", "topLevelF"}
	if !slices.Equal(found, want) {
		t.Errorf("findings from %v, want %v", found, want)
	}
}
