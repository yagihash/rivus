package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// dartHostedDep analyses the package "dc", whose lib/lib.dart is app, with the package "dep" (lib/dep.dart is dep) as a
// dependency; source() of lib.dart is the source and sink() the sink.
func dartHostedDep(t *testing.T, app, dep string) report.Report {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	// a pub cache laid out by hand, so that the package is read as a dependency (a path package is not one): no network,
	// and no `pub get`
	cache := filepath.Join(root, "pubcache")
	depDir := filepath.Join(cache, "hosted", "pub.dev", "dep-1.0.0")
	write(t, filepath.Join(depDir, "pubspec.yaml"), "name: dep\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")
	write(t, filepath.Join(depDir, "lib", "dep.dart"), dep)
	write(t, filepath.Join(root, "app", "pubspec.yaml"), "name: dc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  dep: ^1.0.0\n")
	write(t, filepath.Join(root, "app", ".dart_tool", "package_config.json"), `{"configVersion":2,"packages":[{"name":"dep","rootUri":"file://`+filepath.ToSlash(depDir)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"dc","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)
	rules := modelAndRules(t, `model: test/dart_hosted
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
	write(t, filepath.Join(root, "app", "lib", "lib.dart"), app)
	// the time limit only makes a regression fail sooner (without it the run takes minutes): nothing is judged by the time
	cmd := exec.Command(binary, append(append([]string{"analyze", "-timeout", "60s"}, rules...), "./...")...)
	cmd.Dir = filepath.Join(root, "app")
	cmd.Env = append(os.Environ(), "PUB_CACHE="+cache, "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err = notFailedIf(err, true); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}
