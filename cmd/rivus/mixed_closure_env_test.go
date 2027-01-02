package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// A Rust closure that captures a value is followed through its environment, and that is said of Rust's functions alone: the
// Go and Dart programs of testdata/mixed-closure-env have the same findings and notes with the crate read beside them.
func TestARustClosureDoesNotChangeGoAndDart(t *testing.T) {
	t.Parallel()
	rust := rustBinary(t)
	fixtures, err := filepath.Abs(filepath.Join("..", "..", "testdata", "mixed-closure-env"))
	if err != nil {
		t.Fatal(err)
	}
	// project is a directory with the project, and with the crate beside it when withCrate: what is read of the project is at
	// the same places.
	project := func(t *testing.T, lang string, withCrate bool) string {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(filepath.Join(fixtures, lang))); err != nil {
			t.Fatal(err)
		}
		if withCrate {
			if err := os.CopyFS(dir, os.DirFS(filepath.Join(fixtures, "rust"))); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	analyze := func(t *testing.T, dir string, args ...string) report.Report {
		t.Helper()
		args = append([]string{"analyze", "-C", dir, "-rules", filepath.Join(dir, "rules.yaml"), "-no-project-rules", "-yes", "-unsafe-host-exec"}, args...)
		cmd := exec.Command(binary, args...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("analyze: %v\n%s", err, stderr.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		return rep
	}
	// said is what the report says of the functions that are not Rust's: a line for each finding and each note.
	said := func(t *testing.T, rep report.Report) []string {
		t.Helper()
		var out []string
		add := func(v any) {
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(b))
		}
		for _, f := range rep.Findings {
			add(f)
		}
		for _, u := range rep.Uncertainties {
			if !strings.HasPrefix(u.Func, "web::") {
				add(u)
			}
		}
		slices.Sort(out)
		return out
	}
	same := func(t *testing.T, alone, mixed report.Report, want []string) {
		t.Helper()
		for _, fn := range want {
			if !slices.ContainsFunc(alone.Findings, func(f *taint.Finding) bool { return strings.HasSuffix(f.Source.Func, fn) }) {
				t.Errorf("%s: no finding in the program read alone", fn)
			}
		}
		a, m := said(t, alone), said(t, mixed)
		for _, l := range a {
			if !slices.Contains(m, l) {
				t.Errorf("lost with the crate: %s", l)
			}
		}
		for _, l := range m {
			if !slices.Contains(a, l) {
				t.Errorf("added with the crate: %s", l)
			}
		}
	}

	t.Run("go", func(t *testing.T) {
		t.Parallel()
		run := func(withCrate bool, args ...string) report.Report {
			dir := project(t, "go", withCrate)
			return analyze(t, dir, append(args, "-dep-dir", filepath.Join(dir, "third"))...)
		}
		alone := run(false, "-lang", "go")
		mixed := run(true, "-lang", "go,rust", "-rust-extractor", rust)
		same(t, alone, mixed, []string{".appended", ".indexed", ".sent", ".asInterface", ".closureSetter", ".mapCopy", ".applied", ".option"})
	})
	t.Run("dart", func(t *testing.T) {
		t.Parallel()
		dart := os.Getenv("RIVUS_DART")
		if dart == "" {
			skipOrFail(t, "RIVUS_DART")
		}
		// the Dart IR is extracted once: the extractor of the runs writes it again
		fx := dartPackage(t, dart, project(t, "dart", false))
		stub := filepath.Join(t.TempDir(), "rivus-dart")
		if err := os.WriteFile(stub, []byte("#!/bin/sh\nexec cat '"+fx.ir+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		alone := analyze(t, fx.dir, "-lang", "dart", "-dart-extractor", stub)
		if err := os.CopyFS(fx.dir, os.DirFS(filepath.Join(fixtures, "rust"))); err != nil {
			t.Fatal(err)
		}
		mixed := analyze(t, fx.dir, "-lang", "dart,rust", "-dart-extractor", stub, "-rust-extractor", rust)
		same(t, alone, mixed, []string{"#indexed", "#mapped", "#added", "#literal", "#calleePut", "#applied"})
	})
}
