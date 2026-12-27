package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The Dart extractor makes the call of a member of a class of the project that has one candidate a direct call (a closed world:
// Program.singleRootCandidate). The result says it: summary.closed_world counts the calls and names what was not read; and when
// what was read speaks against the assumption (a part file that is not there, a package_config.json that is not there, a file of a
// configuration of a conditional import that was not chosen and was not read), the calls carry closed_world_assumed. A test
// file, a hidden directory or a missing dependency alone does not (they are in the count, and said as they always were).
func TestDartClosedWorldIsSaid(t *testing.T) {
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
	rules := modelAndRules(t, `model: test/dart_closedworld
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:app/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:app/base.dart#sink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	// a package: lib/base.dart has Base.go that reaches the sink, lib/main.dart calls it through Base; files adds or replaces files
	pkg := func(files map[string]string, pubGet bool) string {
		dir := t.TempDir()
		all := map[string]string{
			"pubspec.yaml":  "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
			"lib/base.dart": "void sink(String s) {}\nclass Base { void go(String s) { sink(s); } }\n",
			"lib/main.dart": "import 'package:app/base.dart';\nString source() => 'x';\nBase pick() => Base();\nvoid main() { pick().go(source()); }\n",
		}
		for k, v := range files {
			all[k] = v
		}
		for name, text := range all {
			if text == "" {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if pubGet {
			get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
			get.Dir = dir
			if out, err := get.CombinedOutput(); err != nil {
				t.Fatalf("dart pub get: %v\n%s", err, out)
			}
		}
		return dir
	}
	type result struct {
		Summary struct {
			ClosedWorld *struct {
				Calls             int      `json:"calls"`
				CallsWithEvidence int      `json:"calls_with_evidence"`
				Evidence          []string `json:"evidence"`
				TestFilesNotRead  int      `json:"test_files_not_read"`
				SkippedDirs       int      `json:"skipped_dirs"`
				Note              string   `json:"note"`
			} `json:"closed_world"`
		} `json:"summary"`
		Findings []struct {
			Paths []struct {
				Steps []struct {
					Desc string `json:"desc"`
				} `json:"steps"`
			} `json:"paths"`
		} `json:"findings"`
		Uncertainties []struct {
			Kind string `json:"kind"`
		} `json:"uncertainties"`
		Raw json.RawMessage `json:"-"`
	}
	run := func(t *testing.T, dir string) (result, []byte) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"analyze", "-lang", "dart", "-C", dir, "-no-builtin-rules"}, rules...)...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
		out, err := cmd.Output()
		var exit *exec.ExitError
		if err != nil && !(errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == exitIncomplete)) { // 4: no package_config.json is an incomplete run
			t.Fatalf("analyze: %v\n%s", err, stderr.String())
		}
		var r result
		if err := json.Unmarshal(out, &r); err != nil {
			t.Fatal(err)
		}
		return r, out
	}
	assumed := func(r result) int {
		n := 0
		for _, u := range r.Uncertainties {
			if u.Kind == "closed_world_assumed" {
				n++
			}
		}
		return n
	}
	subclass := "import 'package:app/base.dart';\nclass Sub extends Base { @override void go(String s) { sink(s); } }\n"
	cond := "import 'package:app/base.dart';\nimport 'impl.dart' if (dart.library.html) '%s';\nString source() => 'x';\nBase pick() => Base();\nvoid main() { pick().go(source()); }\n"
	for name, c := range map[string]struct {
		files    map[string]string
		pubGet   bool
		calls    int      // calls made direct on the assumption (0: no note)
		evidence []string // what speaks against it
		tests    int
	}{
		// no sign: a count and the note, and nothing on the call
		"nothing speaks against it": {files: nil, pubGet: true, calls: 1},
		// the tests are left out and may subclass: said as before (the count), the call carries nothing
		"a test file subclasses it": {files: map[string]string{"test/t.dart": subclass}, pubGet: true, calls: 1, tests: 1},
		// the class that overrides it is read: the call stays dynamic and there is no note
		"a class that is read overrides it": {files: map[string]string{"lib/sub.dart": subclass}, pubGet: true, calls: 0},
		// the part file that holds a class is not there
		"a part file is not there": {files: map[string]string{"lib/main.dart": "part 'main.g.dart';\nimport 'package:app/base.dart';\nString source() => 'x';\nBase pick() => Base();\nvoid main() { pick().go(source()); }\n"}, pubGet: true, calls: 1, evidence: []string{"part_not_read"}},
		// dart pub get was not run
		"no package config": {files: map[string]string{"lib/main.dart": "class Base { void go(String s) {} }\nBase pick() => Base();\nvoid main() { pick().go('x'); }\n"}, pubGet: false, calls: 1, evidence: []string{"package_config"}},
		// the file of the configuration that was not chosen, in the lib/ that is read: it is read, the call is dynamic
		"a configuration in lib is read": {files: map[string]string{"lib/main.dart": strings.Replace(cond, "%s", "impl_web.dart", 1), "lib/impl.dart": "import 'package:app/base.dart';\nclass Stub extends Base {}\n", "lib/impl_web.dart": subclass}, pubGet: true, calls: 0},
		// ... in a hidden directory: not read, and a conditional import is the sign
		"a configuration in a hidden directory": {files: map[string]string{"lib/main.dart": strings.Replace(cond, "%s", ".gen/impl_web.dart", 1), "lib/impl.dart": "import 'package:app/base.dart';\nclass Stub extends Base {}\n", "lib/.gen/impl_web.dart": subclass}, pubGet: true, calls: 1, evidence: []string{"conditional_import_not_read"}},
		// ... in the tests, which are left out
		"a configuration in the tests": {files: map[string]string{"lib/main.dart": strings.Replace(cond, "%s", "../test/impl_web.dart", 1), "lib/impl.dart": "import 'package:app/base.dart';\nclass Stub extends Base {}\n", "test/impl_web.dart": subclass}, pubGet: true, calls: 1, evidence: []string{"conditional_import_not_read"}, tests: 1},
		// ... that is not there
		"a configuration that is not there": {files: map[string]string{"lib/main.dart": strings.Replace(cond, "%s", "impl_web.dart", 1), "lib/impl.dart": "import 'package:app/base.dart';\nclass Stub extends Base {}\n"}, pubGet: true, calls: 1, evidence: []string{"conditional_import_not_read"}},
	} {
		c := c
		t.Run(name, func(t *testing.T) {
			dir := pkg(c.files, c.pubGet)
			r, out := run(t, dir)
			cw := r.Summary.ClosedWorld
			if c.calls == 0 {
				if cw != nil {
					t.Errorf("summary.closed_world is there, with no call made direct: %+v", cw)
				}
				if assumed(r) != 0 {
					t.Errorf("closed_world_assumed with no call made direct")
				}
				return
			}
			if cw == nil {
				t.Fatalf("summary.closed_world is not there")
			}
			if cw.Calls != c.calls || cw.Note == "" || cw.TestFilesNotRead != c.tests {
				t.Errorf("summary.closed_world = %+v, want %d calls, %d test files", cw, c.calls, c.tests)
			}
			if !reflect.DeepEqual(cw.Evidence, c.evidence) {
				t.Errorf("evidence = %v, want %v", cw.Evidence, c.evidence)
			}
			if len(c.evidence) == 0 {
				if cw.CallsWithEvidence != 0 || assumed(r) != 0 {
					t.Errorf("nothing speaks against the assumption, and the call says it does: %+v, %d notes", cw, assumed(r))
				}
			} else if cw.CallsWithEvidence != c.calls || assumed(r) == 0 {
				t.Errorf("the assumption is in doubt and the call does not say so: %+v, %d notes", cw, assumed(r))
			}
			// the same input gives the same output
			if _, again := run(t, dir); !bytes.Equal(canonical(t, out), canonical(t, again)) {
				t.Errorf("two runs on the same input differ")
			}
		})
	}
}

// canonical drops what changes between two runs of the same input (the times, the memory) from a result.
func canonical(t *testing.T, out []byte) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "stats")
	if s, ok := m["summary"].(map[string]any); ok {
		for _, k := range []string{"memory_peak_bytes", "live_heap_max_bytes", "gc_cpu_fraction", "memory_limit_exceeded", "memory_phases", "extractor"} {
			delete(s, k)
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The prefixes that the core reads the signs by are the ones that the extractor writes.
func TestDartClosedWorldPrefixesAreTheExtractors(t *testing.T) {
	b, err := os.ReadFile("../../extractor/dart/lib/extract.dart")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{ir.PartNotReadPrefix + ":", "const _confNotRead = '" + ir.ConditionalImportNotReadPrefix + "'"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("extract.dart does not write %q", want)
		}
	}
}
