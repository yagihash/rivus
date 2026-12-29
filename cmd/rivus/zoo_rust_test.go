package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

// The Rust zoo (testdata/zoo-rust): the same as the Go one (zoo_test.go) and the Dart one, with
// the Rust tools:
//
//   - testdata/zoo-rust is the workspace that rivus analyses (the cells, and the declarations of zoo-mark). It has
//     no dependency at all: the extractor builds what it reads (build.rs, proc macros), so the zoo is code of our
//     own and std only;
//   - testdata/zoo-rust/exec is the harness: a workspace of its own, with the recording zoo-mark (feature `exec`),
//     built with -C instrument-coverage by the pinned nightly (the one with llvm-tools);
//   - TestZooExecRust runs the cases three times (variant 0, variant 1, variant 0 in the reverse order) and checks
//     them; TestZooTruthRust holds the annotations to what was seen; TestZooRust runs rivus (the Rust extractor,
//     then the analysis) and holds its findings to the annotations; TestZooMarkIndependentRust holds that the
//     findings do not depend on the implementation of zoo-mark.
//
// They need the Rust extractor (RIVUS_RUST) and the toolchain of extractor/rust/rust-toolchain.toml.

var (
	zooRustOnce sync.Once
	zooRustObs  zooObserved
	zooRustErr  error
	// zooRustMoved: the cases whose hits were moved to the body of a macro (zoo_rust_macro_test.go)
	zooRustMoved []string
)

func zooRustRoot(t testing.TB) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "zoo-rust"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// zooRustChannel is the toolchain of the extractor (the one with the llvm tools for the coverage).
func zooRustChannel(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "extractor", "rust", "rust-toolchain.toml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^channel\s*=\s*"([^"]+)"`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no channel in extractor/rust/rust-toolchain.toml")
	}
	return string(m[1])
}

func zooRustCargo(t testing.TB, dir string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("cargo", append([]string{"+" + zooRustChannel(t)}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	return cmd
}

// zooRustLLVM finds a tool of the llvm-tools component of the toolchain (llvm-cov, llvm-profdata).
func zooRustLLVM(t testing.TB, tool string) string {
	t.Helper()
	ch := zooRustChannel(t)
	out, err := exec.Command("rustc", "+"+ch, "--print", "sysroot").Output()
	if err != nil {
		t.Fatalf("rustc --print sysroot: %v", err)
	}
	sysroot := strings.TrimSpace(string(out))
	hits, _ := filepath.Glob(filepath.Join(sysroot, "lib", "rustlib", "*", "bin", tool))
	if len(hits) == 0 {
		t.Fatalf("%s is not in %s (rustup component add llvm-tools)", tool, sysroot)
	}
	return hits[0]
}

// zooRustObserve builds and runs the cases once per test binary.
func zooRustObserve(t *testing.T) zooObserved {
	t.Helper()
	if os.Getenv("RIVUS_RUST") == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	root := zooRustRoot(t)
	zooRustOnce.Do(func() {
		zooRustObs, zooRustErr = zooRustObserveOnce(t, root)
		if zooRustErr == nil {
			zooRustMoved = zooMoveMacroHits(root, &zooRustObs)
		}
	})
	if zooRustErr != nil {
		t.Fatal(zooRustErr)
	}
	for _, m := range zooRustMoved {
		t.Logf("zoo-rust: the hit of %s is moved from the line that invokes a macro to the sink of its body", m)
	}
	return zooRustObs
}

func zooRustObserveOnce(t *testing.T, root string) (zooObserved, error) {
	work := filepath.Join(filepath.Dir(binary), "zoo-rust")
	return zooRustObserveAt(t, filepath.Join(root, "exec"), work, filepath.Join(work, "target"), "zoo-observe")
}

// zooRustObserveAt builds the harness in exe (a crate whose binary bin runs the cases) and runs it three times; work is where
// the runs go, target the target directory of cargo (the packages of the zoo share one, so that zoo-mark is built once).
// A package of the zoo has a harness that the test writes (zoo_pkg_test.go).
func zooRustObserveAt(t *testing.T, exe, work, target, bin string) (zooObserved, error) {
	var obs zooObserved
	if err := os.MkdirAll(work, 0o755); err != nil {
		return obs, err
	}
	build := zooRustCargo(t, exe, []string{"RUSTFLAGS=-C instrument-coverage", "CARGO_TARGET_DIR=" + target},
		"build", "--locked", "--offline", "--quiet", "--bin", bin)
	if out, err := build.CombinedOutput(); err != nil {
		return obs, fmt.Errorf("building the harness: %v\n%s", err, out)
	}
	binPath := filepath.Join(target, "debug", bin)
	runs := []struct{ name, variant, reverse string }{{"v0", "0", "0"}, {"v1", "1", "0"}, {"rev", "0", "1"}}
	got := map[string]zooRun{}
	var raws []string
	for _, r := range runs {
		cov := filepath.Join(work, "cov-"+r.name)
		os.RemoveAll(cov)
		if err := os.MkdirAll(cov, 0o755); err != nil {
			return obs, err
		}
		outFile := filepath.Join(work, r.name+".json")
		os.Remove(outFile)
		cmd := exec.Command(binPath)
		cmd.Dir = exe
		cmd.Env = append(os.Environ(), "ZOO_VARIANT="+r.variant, "ZOO_REVERSE="+r.reverse, "ZOO_OUT="+outFile,
			"LLVM_PROFILE_FILE="+filepath.Join(cov, "zoo-%p-%m.profraw"))
		if out, err := cmd.CombinedOutput(); err != nil {
			return obs, fmt.Errorf("running the harness (%s): %v\n%s", r.name, err, out)
		}
		b, err := os.ReadFile(outFile)
		if err != nil {
			return obs, err
		}
		var run zooRun
		if err := json.Unmarshal(b, &run); err != nil {
			return obs, err
		}
		got[r.name] = run
		m, _ := filepath.Glob(filepath.Join(cov, "*.profraw"))
		raws = append(raws, m...)
	}

	// the regions of the cells that did not run, in any of the three runs
	prof := filepath.Join(work, "zoo.profdata")
	args := append([]string{"merge", "-sparse", "-o", prof}, raws...)
	if out, err := exec.Command(zooRustLLVM(t, "llvm-profdata"), args...).CombinedOutput(); err != nil {
		return obs, fmt.Errorf("llvm-profdata: %v\n%s", err, out)
	}
	cmd := exec.Command(zooRustLLVM(t, "llvm-cov"), "export", "-instr-profile="+prof, binPath)
	cmd.Stderr = os.Stderr
	cj, err := cmd.Output()
	if err != nil {
		return obs, fmt.Errorf("llvm-cov: %v", err)
	}
	var rep struct {
		Data []struct {
			Functions []struct {
				Filenames []string
				Regions   [][]int
			}
		}
	}
	if err := json.Unmarshal(cj, &rep); err != nil {
		return obs, err
	}
	known := map[string]bool{}
	covered := map[string]bool{}
	for _, d := range rep.Data {
		for _, f := range d.Functions {
			for _, r := range f.Regions {
				// [line start, column start, line end, column end, count, file id, expanded file id, kind]; kind 0 is code
				if len(r) < 8 || r[7] != 0 || r[5] != r[6] || r[5] >= len(f.Filenames) {
					continue
				}
				name := filepath.ToSlash(f.Filenames[r[5]])
				i := strings.LastIndex(name, "cells/src/")
				if i < 0 {
					continue
				}
				k := fmt.Sprintf("%s:%d:%d", name[i:], r[0], r[1])
				known[k] = true
				if r[4] > 0 {
					covered[k] = true
				}
			}
		}
	}
	for k := range known {
		if !covered[k] {
			obs.Uncovered = append(obs.Uncovered, k)
		}
	}
	sort.Strings(obs.Uncovered)
	return zooCombine(obs, got)
}

// TestZooExecRust runs the self-check of zoo-mark (the constants and the probes of testdata/zoo/spec.json, in both
// variants: `cargo test` of the harness) and the three runs of the cases.
func TestZooExecRust(t *testing.T) {
	t.Parallel()
	if os.Getenv("RIVUS_RUST") == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	exe := filepath.Join(zooRustRoot(t), "exec")
	for _, v := range []string{"0", "1"} {
		out, err := zooRustCargo(t, exe, []string{"ZOO_VARIANT=" + v, "CARGO_TARGET_DIR=" + filepath.Join(filepath.Dir(binary), "zoo-rust", "target-test")},
			"test", "--locked", "--offline", "--quiet").CombinedOutput()
		if err != nil {
			t.Errorf("cargo test of the harness, variant %s: %v\n%s", v, err, out)
		}
	}
	obs := zooRustObserve(t)
	for _, p := range obs.Problems {
		t.Error(p)
	}
	for _, u := range obs.Uncovered {
		t.Errorf("a region of the cells did not run: %s", u)
	}
	n := 0
	for _, h := range obs.Hits {
		n += len(h)
	}
	t.Logf("zoo-rust: %d cases run, %d hits", len(obs.Cases), n)
}

// zooRustScan reads the cells of the Rust zoo (a cell is a file of cells/src).
func zooRustScan(t *testing.T, root string) ([]zooLine, []*zooCell) {
	t.Helper()
	return zooScanIn(t, root, "cells/src", ".rs", func(rel string) string { return rel })
}

// TestZooTruthRust holds the annotations of the Rust cells to what the cases did when they were run.
func TestZooTruthRust(t *testing.T) {
	t.Parallel()
	root := zooRustRoot(t)
	obs := zooRustObserve(t)
	lines, cells := zooRustScan(t, root)
	zooCheckCells(t, cells, obs)
	// every file of the cells is registered by the harness
	table, err := os.ReadFile(filepath.Join(root, "exec", "src", "cases.rs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cells {
		mod := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(c.dir, "cells/src/"), ".rs"), "/", "::")
		if !strings.Contains(string(table), "c::"+mod+"::register()") {
			t.Errorf("%s is not registered by exec/src/cases.rs", c.dir)
		}
	}
	// and every module of lib.rs has a file with a cell (a module that is not a cell would run no case)
	zooHoldLines(t, lines, cells, obs)
}

// zooRustStream runs the Rust extractor on the directory: the IR.
func zooRustStream(t *testing.T, dir string) []byte {
	t.Helper()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, dir)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	return stream
}

// zooRustCopy copies the workspace that rivus analyses (not the harness, not target/) to a new directory.
func zooRustCopy(t *testing.T, root string) string {
	t.Helper()
	dst := t.TempDir()
	for _, f := range []string{"Cargo.toml", "Cargo.lock", "rules.yaml", "rules.rules.yaml", "zoo-mark", "cells", "dep", "reqwest"} {
		if out, err := exec.Command("cp", "-R", filepath.Join(root, f), filepath.Join(dst, f)).CombinedOutput(); err != nil {
			t.Fatalf("cp %s: %v\n%s", f, err, out)
		}
	}
	os.RemoveAll(filepath.Join(dst, "zoo-mark", "target"))
	return dst
}

// zooRustCopyCells copies the Rust zoo with only the given cells: lib.rs lists their modules, and the files of the others
// are removed (the program of its own that an analysis of those cells reads).
func zooRustCopyCells(t *testing.T, root string, cells []*zooCell) string {
	t.Helper()
	one := zooRustCopy(t, root)
	keep := map[string]bool{}
	byGroup := map[string][]string{}
	var groups []string
	for _, c := range cells {
		mod := strings.TrimSuffix(strings.TrimPrefix(c.dir, "cells/src/"), ".rs")
		keep[mod+".rs"] = true
		parts := strings.Split(mod, "/")
		if _, ok := byGroup[parts[0]]; !ok {
			groups = append(groups, parts[0])
		}
		byGroup[parts[0]] = append(byGroup[parts[0]], parts[1])
	}
	var lib strings.Builder
	for _, g := range groups {
		lib.WriteString("pub mod " + g + " {")
		for _, m := range byGroup[g] {
			lib.WriteString(" pub mod " + m + ";")
		}
		lib.WriteString(" }\n")
	}
	if err := os.WriteFile(filepath.Join(one, "cells", "src", "lib.rs"), []byte(lib.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range zooRustModFiles(t, filepath.Join(one, "cells", "src")) {
		if !keep[filepath.ToSlash(strings.TrimPrefix(d, filepath.Join(one, "cells", "src")+"/"))] {
			os.Remove(d)
		}
	}
	return one
}

// zooRustAlone analyses each cell by itself, as a subtest (green alone and red in the whole is a mix with the
// others; red alone is the cell).
func zooRustAlone(t *testing.T, root string, lines []zooLine, cells []*zooCell) {
	t.Helper()
	for _, c := range cells {
		c := c
		t.Run("alone/"+strings.TrimPrefix(c.name, "F/"), func(t *testing.T) {
			one := zooRustCopyCells(t, root, []*zooCell{c})
			// the cell that tests the pass limit stops by it by itself, as in the whole zoo (see zooSplit)
			_, rec := zooSplit(lines, []*zooCell{c})
			checkCuratedIROpts(t, one, zooRustStream(t, one), ".rs", annotOpts{allowUnconverged: len(rec) > 0, programWide: len(rec) > 0, ignoreSinkUnder: zooRustStandIn})
		})
	}
}

// zooRustStandIn is the crate of the zoo that stands for a library (reqwest, a path dependency of the cells): to the extractor it is code of the project
// (it lies under it), so a flow into its sink is a finding that the annotations of the cells do not speak of.
const zooRustStandIn = "reqwest/"

func zooRustModFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(p, ".rs") && filepath.Base(p) != "lib.rs" {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// TestZooRust runs rivus on the Rust cells and holds the findings to the annotations (the ratchet of the curated
// projects), then prints the headline numbers.
func TestZooRust(t *testing.T) {
	t.Parallel()
	root := zooRustRoot(t)
	obs := zooRustObserve(t)
	lines, cells := zooRustScan(t, root)
	// a chain of 13 and 30 stages stops by the pass limit (the Go zoo has the same): those cells are a program of their
	// own (zooSplit), and the others must converge
	rest, recCells := zooSplit(lines, cells)
	restDir := zooRustCopyCells(t, root, rest)
	c := checkCuratedIROpts(t, restDir, zooRustStream(t, restDir), ".rs", annotOpts{ignoreSinkUnder: zooRustStandIn})
	if len(recCells) > 0 {
		zooCheckRecNames(t, recCells)
		recDir := zooRustCopyCells(t, root, recCells)
		c.add(checkCuratedIROpts(t, recDir, zooRustStream(t, recDir), ".rs", annotOpts{allowUnconverged: true, programWide: true, ignoreSinkUnder: zooRustStandIn}))
	}
	if t.Failed() {
		t.Log("the zoo failed as a whole: ZOO_ALONE=1 analyses each cell alone (green alone: mixed up with the others; red alone: the cell)")
	}
	if os.Getenv("ZOO_ALONE") == "1" { // asked for: the extractor runs once for each cell
		zooRustAlone(t, root, lines, cells)
	}
	zooHeadline(t, "zoo-rust", lines, cells, obs, c)
	logSilentMisses(t, "zoo-rust", c)
}

// TestZooMarkIndependentRust holds the promise that the analysis reads only the declarations of zoo-mark: with the
// recording implementation in its place (the feature `exec` on by default), and the registration of the cases in a
// table (the harness's own exec/src/cases.rs, which holds every case as a function value), the findings, their
// reachability and their confidence are the same.
func TestZooMarkIndependentRust(t *testing.T) {
	t.Parallel()
	if os.Getenv("RIVUS_RUST") == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	root := zooRustRoot(t)
	findings := func(dir string) []string {
		stream := zooRustStream(t, dir)
		irFile := filepath.Join(t.TempDir(), "zoo.jsonl")
		if err := os.WriteFile(irFile, stream, 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "analyze", "-sites", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))
		cmd.Dir = dir
		out, err := cmd.Output()
		err = notFailed(err) // exit code 4: the zoo has cells that stop by the pass limit on purpose (F/state/global-chain); TestZoo* hold that the others converge
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		return zooParseFindings(t, out)
	}
	plain := findings(root)

	other := zooRustCopy(t, root)
	manifest := filepath.Join(other, "zoo-mark", "Cargo.toml")
	b, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte(strings.Replace(string(b), "[features]\n", "[features]\ndefault = [\"exec\"]\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile(filepath.Join(root, "exec", "src", "cases.rs"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "cells", "src", "cases.rs"), []byte(strings.Replace(string(table), "use zoo_cells as c;", "use crate as c;", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	libPath := filepath.Join(other, "cells", "src", "lib.rs")
	lib, err := os.ReadFile(libPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(libPath, append(lib, []byte("pub mod cases;\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := findings(other)
	if strings.Join(plain, "\n") != strings.Join(rec, "\n") {
		in := func(l []string, s string) bool {
			for _, x := range l {
				if x == s {
					return true
				}
			}
			return false
		}
		for _, f := range plain {
			if !in(rec, f) {
				t.Errorf("only without the recording implementation: %s", f)
			}
		}
		for _, f := range rec {
			if !in(plain, f) {
				t.Errorf("only with the recording implementation: %s", f)
			}
		}
	}
	if len(plain) == 0 {
		t.Error("no findings")
	}
	t.Logf("zoo-rust: %d findings, the same with the implementation of zoo-mark and the registration of the cases", len(plain))
}
