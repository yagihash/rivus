package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/testutil"
)

// The fixed cases of testdata that are analysed with the bundled models alone give, line for line, the same findings
// and uncertainties with the model files that the embedded files are converted to as with the embedded files. A case
// that brings rules of its own is counted and left out: the rules of a user are not converted here.
//
// Dart and Rust need their extractors and are skipped without them: RIVUS_DART_EXTRACTOR (or RIVUS_DART, the SDK) and
// RIVUS_RUST, as for the tests of cmd/rivus.
func TestConvertedCasesAnalyseTheSame(t *testing.T) {
	embedded, _, read := readBack(t)

	t.Run("go", func(t *testing.T) {
		cases, own := caseDirs(t, "go/cases/*", "go/twice")
		var patterns []string
		for _, dir := range cases {
			rel, err := filepath.Rel(testdata("go"), dir)
			if err != nil {
				t.Fatal(err)
			}
			patterns = append(patterns, "./"+filepath.ToSlash(rel)+"/...")
		}
		t.Logf("go: %d cases of testdata/go, %d with rules of their own left out", len(cases), own)
		findings := compareGo(t, testdata("go"), patterns, embedded, read)

		modules, own := caseDirs(t, "go-*", "gcp", "scc", "scccoarse", "summaryfold", "zoo-go", "zoo-go-pkg/*")
		for _, dir := range modules {
			// the directory is a module, or holds one in each of its directories; go-scale holds neither, since its
			// programs are written when they are wanted
			for _, pattern := range []string{"go.mod", "*/go.mod"} {
				files, err := filepath.Glob(filepath.Join(dir, pattern))
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range files {
					findings += compareGo(t, filepath.Dir(f), []string{"./..."}, embedded, read)
				}
			}
		}
		t.Logf("go: %d other modules, %d with rules of their own left out; %d findings", len(modules), own, findings)
		if findings == 0 {
			t.Error("no findings: the comparison says nothing")
		}
	})

	t.Run("dart", func(t *testing.T) {
		command := strings.Fields(os.Getenv("RIVUS_DART_EXTRACTOR"))
		dart := strings.Fields(os.Getenv("RIVUS_DART"))
		if len(command) == 0 && len(dart) == 0 {
			testutil.SkipOrFail(t, "RIVUS_DART", "RIVUS_DART_EXTRACTOR is not set either")
		}
		cases, own := caseDirs(t, "dart/cases/*")
		// closuredrop and depclosures have no pubspec.yaml: their tests make a package of them, with rules
		t.Logf("dart: %d cases, %d with rules of their own left out", len(cases), own)
		findings := 0
		for _, dir := range cases {
			t.Run(filepath.Base(dir), func(t *testing.T) {
				dir := copyOf(t, dir)
				pubGet(t, dart, dir)
				var cmd *exec.Cmd
				if len(command) > 0 {
					cmd = exec.Command(command[0], append(slices.Clone(command[1:]), dir)...)
				} else {
					cmd = exec.Command(dart[0], append(slices.Clone(dart[1:]), "run", "bin/rivus_dart.dart", dir)...)
					cmd.Dir = filepath.Join("..", "..", "extractor", "dart")
				}
				n, _ := compareStream(t, cmd, embedded, read)
				findings += n
			})
		}
		t.Logf("dart: %d findings", findings)
		if findings == 0 {
			t.Error("no findings: the comparison says nothing")
		}
	})

	t.Run("rust", func(t *testing.T) {
		bin := os.Getenv("RIVUS_RUST")
		if bin == "" {
			testutil.SkipOrFail(t, "RIVUS_RUST")
		}
		cases, own := caseDirs(t, "rust/cases/*", "rust-*")
		t.Logf("rust: %d cases, %d with rules of their own left out", len(cases), own)
		lines := 0
		for _, dir := range cases {
			t.Run(filepath.Base(dir), func(t *testing.T) {
				root := copyOf(t, dir)
				// rust-derive-proc: a program and the macro that it derives, each a package
				if _, err := os.Stat(filepath.Join(root, "Cargo.toml")); err != nil {
					root = filepath.Join(root, "app")
				}
				findings, uncertainties := compareStream(t, exec.Command(bin, root), embedded, read)
				lines += findings + uncertainties
			})
		}
		// without rules of their own the cases have no source, so what is compared is the uncertainties
		t.Logf("rust: %d lines", lines)
		if lines == 0 {
			t.Error("nothing was compared")
		}
	})
}

func testdata(elem ...string) string {
	dir, err := filepath.Abs(filepath.Join(append([]string{"..", "..", "testdata"}, elem...)...))
	if err != nil {
		panic(err)
	}
	return dir
}

// caseDirs are the directories of testdata that the globs name and that have no rule file, and how many have one.
func caseDirs(t *testing.T, globs ...string) (plain []string, own int) {
	t.Helper()
	for _, glob := range globs {
		matches, err := filepath.Glob(testdata(filepath.FromSlash(glob)))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) == 0 {
			t.Fatalf("no directory is %s", glob)
		}
		for _, dir := range matches {
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				continue
			}
			if hasRuleFile(t, dir) {
				own++
			} else {
				plain = append(plain, dir)
			}
		}
	}
	return plain, own
}

func hasRuleFile(t *testing.T, dir string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "target" || d.Name() == ".dart_tool") {
			return fs.SkipDir
		}
		name := d.Name()
		found = found || !d.IsDir() && strings.HasPrefix(name, "rules") && strings.HasSuffix(name, ".yaml")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// copyOf is a copy of the case in a temporary directory: the extractors write into the directory they read (a lock file,
// what a build makes), and a fixture has to stay as it is committed.
func copyOf(t *testing.T, dir string) string {
	t.Helper()
	// the name of the directory is in the names of what the extractor reads
	out := filepath.Join(t.TempDir(), filepath.Base(dir))
	if err := os.CopyFS(out, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	return out
}

// pubGet resolves the package without the network.
func pubGet(t *testing.T, dart []string, dir string) {
	t.Helper()
	if len(dart) == 0 {
		dart = []string{"dart"}
	}
	get := exec.Command(dart[0], append(slices.Clone(dart[1:]), "pub", "get", "--offline")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("pub get: %v\n%s", err, out)
	}
}

// compareGo compares the packages of the module in dir, and is the number of findings of the embedded files. The
// bodies of the dependencies are not read, so that what a function of a library passes on is what its row says.
func compareGo(t *testing.T, dir string, patterns []string, embedded, read []*model.RuleSet) int {
	t.Helper()
	prog, err := goir.Load(dir, patterns, gossa.Options{})
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	if len(prog.LoadErrors) != 0 {
		t.Fatalf("%s: load errors: %v", dir, prog.LoadErrors)
	}
	code, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	wantFindings, wantUncertainties := analyzed(t, prog, code, embedded)
	gotFindings, gotUncertainties := analyzed(t, prog, code, read)
	name, err := filepath.Rel(testdata(), dir)
	if err != nil {
		t.Fatal(err)
	}
	compareLines(t, name+": finding", wantFindings, gotFindings)
	compareLines(t, name+": uncertainty", wantUncertainties, gotUncertainties)
	return len(wantFindings)
}

// compareStream is compareGo for the IR that an extractor writes, with the number of uncertainties too.
func compareStream(t *testing.T, extractor *exec.Cmd, embedded, read []*model.RuleSet) (int, int) {
	t.Helper()
	var stderr bytes.Buffer
	extractor.Stderr = &stderr
	stream, err := extractor.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", extractor, err, stderr.String())
	}
	analyze := func(sets []*model.RuleSet) (findings, uncertainties []string) {
		t.Helper()
		// each side reads its own program: fitting and analysing may change it
		code, err := ir.Read(bytes.NewReader(stream))
		if err != nil {
			t.Fatal(err)
		}
		code.Files = code.SourceFiles()
		code.PruneDeps()
		rules := model.Merge(sets...)
		if _, err := rules.Fit(code, nil, model.DefaultMaxImplementations); err != nil {
			t.Fatal(err)
		}
		return analyzedProgram(t, code, ir.NewStreamTexts(code), rules, false)
	}
	wantFindings, wantUncertainties := analyze(embedded)
	gotFindings, gotUncertainties := analyze(read)
	compareLines(t, "finding", wantFindings, gotFindings)
	compareLines(t, "uncertainty", wantUncertainties, gotUncertainties)
	return len(wantFindings), len(wantUncertainties)
}
