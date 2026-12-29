package main

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// ensureDartSamplePub runs `dart pub get --offline` in extractor/dart/test/sample when its
// .dart_tool/package_config.json is not there (a fresh checkout or worktree): without it the
// extractor cannot resolve the sample's packages ("a name that does not resolve: Server"). CI runs
// `dart pub get` first; the sample's dependencies are in the pub cache, so no network is needed.
var dartPubMu sync.Mutex // the tests run in parallel: one `dart pub get` at a time, whatever the directory

func ensureDartSamplePub(t *testing.T, dart string) {
	t.Helper()
	dartPubMu.Lock()
	defer dartPubMu.Unlock()
	sample, err := filepath.Abs("../../extractor/dart/test/sample")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(sample, ".dart_tool", "package_config.json")); err == nil {
		return
	}
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
	get.Dir = sample
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("run `dart pub get` in extractor/dart/test/sample first (`dart pub get --offline` failed: %v)\n%s", err, out)
	}
}

// The Dart extractor writes the neutral IR of a sample package; rivus reads it
// and finds the flows that the annotations of the sample say it must find, and
// no other. It needs the Dart SDK: RIVUS_DART names the command that runs it,
// for example "dart" or "mise exec dart@3.14.4 -- dart".
func TestDartExtractor(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	args := append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")
	cmd := exec.Command(words[0], args...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	checkSampleFlows(t, stream, filepath.Join(extractor, "test", "sample", "rules.yaml"),
		filepath.Join(extractor, "test", "sample"),
		[]string{"lib/app.dart", "lib/web.dart", "lib/server.dart", "lib/patterns.dart", "lib/callbacks.dart", "lib/syntax.dart", "lib/grpc_flows.dart", "lib/exception_flows.dart", "lib/constructor_flows.dart", "lib/dynamic_member_flows.dart", "lib/gen_model.dart", "lib/gen_model.g.dart", "lib/constructor_switch_and_hidden_dir_cases.dart", "lib/cfg_flows.dart", "lib/.generated/gen_hidden.dart", "lib/src/build/command.dart"}, 97,
		"dart/shelf", "dart/shelf_router", "dart/dart_frog", "dart/dio", "dart/gcp", "dart/github", "dart/googleapis_auth", "dart/grpc", "dart/sql", "dart/sqflite")

	// What the extractor could not express is said in the IR, and the sample has nothing of the kind
	// (nothing is left out without a trace).
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range prog.Funcs {
		if f.Dep {
			continue
		}
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpUnsupported {
					t.Errorf("%s: unsupported: %s", f.ID, in.Reason)
				}
			}
		}
	}
}

// Where the dependencies of a project are is said by its .dart_tool/package_config.json, which is
// not trusted: it can point at any directory. What is outside the project, the pub cache and the SDKs is
// not read unless it is asked for, and the stream says that it was left out.
func TestDartDependenciesOutsideTheProjectAreNotReadUnlessAsked(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	project := filepath.Join(base, "project")
	for dir, files := range map[string]map[string]string{
		filepath.Join(outside, "lib"): {"secret.dart": "String leak() => 'sensitive-value';\n"},
		filepath.Join(project, "lib"): {"app.dart": "import 'package:other/secret.dart';\nString run() => leak();\n"},
		filepath.Join(project, ".dart_tool"): {"package_config.json": `{"configVersion":2,"packages":[` +
			`{"name":"other","rootUri":"` + (&url.URL{Scheme: "file", Path: outside + "/"}).String() + `","packageUri":"lib/"},` +
			`{"name":"app","rootUri":"../","packageUri":"lib/"}]}`},
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(project, "pubspec.yaml"), []byte("name: app\nenvironment:\n  sdk: ^3.8.0\ndependencies:\n  other:\n    path: ../outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "pubspec.yaml"), []byte("name: other\nenvironment:\n  sdk: ^3.8.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	extractIn := func(wd string, env []string, extra ...string) *ir.Program {
		words := strings.Fields(dart)
		args := append(words[1:], "run", "bin/rivus_dart.dart")
		args = append(args, extra...)
		args = append(args, project)
		cmd := exec.Command(words[0], args...)
		cmd.Dir = extractor
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("the extractor failed: %v", err)
		}
		prog, err := ir.Read(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		return prog
	}
	extract := func(extra ...string) *ir.Program { return extractIn("", nil, extra...) }
	has := func(p *ir.Program, name string) bool {
		for _, f := range p.Funcs {
			if strings.HasSuffix(string(f.ID), name) {
				return true
			}
		}
		return false
	}

	refused := extract()
	if !has(refused, "app.dart#run") {
		t.Error("the project itself is not read")
	}
	if has(refused, "secret.dart#leak") {
		t.Error("a dependency outside the project was read without being asked")
	}
	said := false
	for _, e := range refused.LoadErrors {
		if strings.Contains(e.Message, "--allow-deps-under") {
			said = true
			// it is also unread: summary.unread and the standard error say it (a result without it must not look
			// like the analysis of the dependency)
			if !e.Unread || !strings.HasPrefix(e.Message, ir.DependencyNotAllowedPrefix) {
				t.Errorf("the dependency that was left out is not reported as unread: %+v", e)
			}
		}
	}
	if !said {
		t.Errorf("the stream does not say that a dependency was left out: %+v", refused.LoadErrors)
	}
	// rivus says it where the user reads: summary.unread and the standard error
	cmd := exec.Command(binary, "analyze", "-lang", "dart", "-C", project)
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	aout, aerr := cmd.Output()
	if aerr != nil {
		t.Fatalf("analyze: %v\n%s", aerr, stderr.String())
	}
	var rep struct {
		Summary struct {
			Unread *struct {
				Top []struct{ Package, Why string } `json:"top"`
			} `json:"unread"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(aout, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Unread == nil || len(rep.Summary.Unread.Top) == 0 || !strings.HasPrefix(rep.Summary.Unread.Top[0].Why, ir.DependencyNotAllowedPrefix) {
		t.Errorf("summary.unread does not say that a dependency outside the trusted places was left out: %+v", rep.Summary.Unread)
	}
	if !strings.Contains(stderr.String(), "-allow-deps-under") {
		t.Errorf("the standard error does not say that a dependency was left out:\n%s", stderr.String())
	}
	// an empty PUB_CACHE is not read as a trusted directory
	if emptyCache := extractIn("", []string{"PUB_CACHE="}); has(emptyCache, "secret.dart#leak") {
		t.Error("an empty PUB_CACHE made a directory trusted")
	}
	if allowed := extract("--allow-deps-under", outside); !has(allowed, "secret.dart#leak") {
		t.Error("a dependency under a directory that was asked for is not read")
	} else {
		// a package under a directory that was asked for is the project's own
		for _, f := range allowed.Funcs {
			if strings.HasSuffix(string(f.ID), "secret.dart#leak") && f.Dep {
				t.Error("a function of a package under -allow-deps-under is a dependency function")
			}
		}
	}
}

// The packages of a repository that the app points to by `path:` are the project when the directory of the repository is
// given with -allow-deps-under: the sinks in them are listed, and the output does not count them as
// dependencies.
func TestDartPathPackagesUnderAllowedDirectoryAreTheProject(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	mono := t.TempDir()
	for name, text := range map[string]string{
		"core/pubspec.yaml":                  "name: core\nenvironment:\n  sdk: ^3.8.0\n",
		"core/lib/core.dart":                 "import 'dart:io';\nvoid runIt(String v) { Process.runSync(v, []); }\n",
		"app/pubspec.yaml":                   "name: app\nenvironment:\n  sdk: ^3.8.0\ndependencies:\n  core:\n    path: ../core\n",
		"app/lib/app.dart":                   "import 'dart:io';\nimport 'package:core/core.dart';\nvoid handle(HttpRequest r) { var v = r.uri.queryParameters['x']!; runIt(v); }\n",
		"app/.dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"core","rootUri":"../../core","packageUri":"lib/"},{"name":"app","rootUri":"../","packageUri":"lib/"}]}`,
	} {
		path := filepath.Join(mono, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(binary, "analyze", "-lang", "dart", "-C", filepath.Join(mono, "app"), "-allow-deps-under", mono)
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Sink struct{ Func string }
		} `json:"findings"`
		Summary struct {
			DependencySites *json.RawMessage `json:"dependency_sites"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 1 || !strings.HasSuffix(r.Findings[0].Sink.Func, "runIt") {
		t.Errorf("the sink in the package of the repository: %+v", r.Findings)
	}
	if r.Summary.DependencySites != nil {
		t.Errorf("the package of the repository is counted as a dependency: %s", *r.Summary.DependencySites)
	}
}

// A function that cannot be lowered costs that function, not the package: it is said in the stream
// (an fn_skipped, as the Rust extractor says it), and the rest is written. RIVUS_DART_FAIL_IN makes one fail, as
// an input that the extractor does not expect would.
func TestDartExtractorLeavesOutAFunctionThatFails(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	cmd := exec.Command(words[0], append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")...)
	cmd.Dir = extractor
	cmd.Env = append(os.Environ(), "RIVUS_DART_FAIL_IN=constructor_switch_and_hidden_dir_cases.dart#hiddenDirectory")
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed as a whole: %v", err)
	}
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	var failed, others int
	for _, f := range prog.Funcs {
		if strings.HasSuffix(string(f.ID), "constructor_switch_and_hidden_dir_cases.dart#hiddenDirectory") {
			t.Errorf("%s is in the stream", f.ID)
		}
		others++
	}
	for _, e := range prog.FnSkipped {
		if strings.HasSuffix(e.Func, "constructor_switch_and_hidden_dir_cases.dart#hiddenDirectory") && strings.Contains(e.Why, "left out") {
			failed++
			// one line, and no stack trace (it holds the paths of this machine)
			if strings.ContainsAny(e.Why, "\n|") || strings.Contains(e.Why, "#0") {
				t.Errorf("the reason is not one line, or holds a stack trace: %q", e.Why)
			}
		}
	}
	if failed != 1 {
		t.Errorf("%d fn_skipped for the function that failed, want 1: %+v", failed, prog.FnSkipped)
	}
	for _, e := range prog.LoadErrors {
		if strings.HasSuffix(e.Package, "constructor_switch_and_hidden_dir_cases.dart#hiddenDirectory") {
			t.Errorf("the function is said as a load_error too: %+v", e)
		}
	}
	if others < 100 {
		t.Errorf("only %d functions were written: the rest of the package is lost", others)
	}
}

// The shapes of control flow that the spike's tests checked: the finally block is
// copied for every way out of the try, and && || ?: are branches, not operators.
func TestDartExtractorControlFlowShapes(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	cmd := exec.Command(words[0], append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")...)
	cmd.Dir = extractor
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	callsOf := func(fn, callee string) (calls, branches int) {
		for _, f := range prog.Funcs {
			if f.ID != ir.FuncID("package:sample/cfg_shapes.dart#"+fn) {
				continue
			}
			for _, b := range f.Blocks {
				if b.Term.Kind == ir.TermBranch {
					branches++
				}
				for _, in := range b.Instrs {
					if in.Op == ir.OpCall && in.Callee != nil && strings.HasSuffix(in.Callee.Symbol, "#"+callee) {
						calls++
					}
				}
			}
		}
		return
	}
	if n, _ := callsOf("finallyManyExits", "fin"); n < 4 {
		t.Errorf("finallyManyExits: the finally block is copied %d times, want one for each of the four ways out", n)
	}
	if n, _ := callsOf("nestedTry", "fin"); n < 2 {
		t.Errorf("nestedTry: the inner finally block is copied %d times, want 2 (the normal end and the exception)", n)
	}
	// a && (b || cond()) is two branches, the if is one, and ?: is one
	if calls, branches := callsOf("shortCircuit", "cond"); calls != 1 || branches < 4 {
		t.Errorf("shortCircuit: %d calls of cond and %d branches, want 1 call (made only when needed) and 4 or more branches", calls, branches)
	}
}
