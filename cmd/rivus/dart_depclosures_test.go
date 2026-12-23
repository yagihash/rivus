package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// The closures that a Dart dependency makes carry only a part of what they captured, and only when they are nothing
// but arguments of calls (internal/taint/capcells.go, capCarried): carrying all of it for the closures of testdata/dart/depclosures/dep.dart, the shape of the decoders of package:archive, does not come to
// an end. The work is bounded here, not the time. A function of app.dart that ends in F has a flow, one that ends in C
// has none, one that ends in M has a flow that is not followed for that reason.
func TestDartDependencyClosuresDoNotBlowUp(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dart", "depclosures", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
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
	// a pub cache laid out by hand, so that the package is read as a dependency (a path package is not one): no network,
	// and no `pub get`
	cache := filepath.Join(root, "pubcache")
	depDir := filepath.Join(cache, "hosted", "pub.dev", "dep-1.0.0")
	app := read("app.dart")
	write("pubcache/hosted/pub.dev/dep-1.0.0/pubspec.yaml", "name: dep\nversion: 1.0.0\nenvironment:\n  sdk: ^3.10.0\n")
	write("pubcache/hosted/pub.dev/dep-1.0.0/lib/dep.dart", read("dep.dart"))
	write("app/pubspec.yaml", "name: dc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  dep: ^1.0.0\n")
	write("app/.dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"dep","rootUri":"file://`+filepath.ToSlash(depDir)+`","packageUri":"lib/","languageVersion":"3.10"},{"name":"dc","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)
	write("app/rules.yaml", `ruleset: t/dc@1
sources:
  - symbol: package:dc/lib.dart#source
    labels: [user_input]
sinks:
  - symbol: package:dc/lib.dart#sink
    args: [0]
    category: cmd
`)
	write("app/lib/lib.dart", app)
	// the time limit only makes a regression fail sooner (without it the run takes minutes): nothing is judged by the time
	cmd := exec.Command(binary, "analyze", "-timeout", "60s", "-rules", "rules.yaml", "./...")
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
	// a run that gives up on functions of the dependency reads the code again without them, and its stats are of that
	// second reading
	if rep.Summary.Reanalysis != nil {
		t.Errorf("analysed again without functions of the dependency: %+v", rep.Summary.Reanalysis.Removed)
	}
	if !rep.Stats.Converged {
		t.Error("the analysis did not converge")
	}
	// about 10,000 when the closures that the dependency makes carry their part, millions (and not converged) when they carry all
	if rep.Stats.AddsTotal > 50_000 {
		t.Errorf("adds_total %d, want at most 50000", rep.Stats.AddsTotal)
	}
	// the flow of madeM is lost, and it is said
	if !slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
		return strings.HasPrefix(u.Detail, "capture_unbound: the closure that this call got back")
	}) {
		t.Error("no capture_unbound note on the closure that the dependency returns")
	}
	seen := sinkFuncs(rep)
	cases := regexp.MustCompile(`(?m)^void (\w+[FCM])\(`).FindAllStringSubmatch(app, -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from app.dart", len(cases))
	}
	for _, m := range cases {
		name := m[1]
		if want := name[len(name)-1] == 'F'; seen[name] != want {
			t.Errorf("%s: finding %v, want %v", name, seen[name], want)
		}
	}
}
