package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// guardedByWant reads a fixture of checks: the functions that decl finds, and whether each has a check that the output must
// name (its name ends in mark).
func guardedByWant(t *testing.T, file, decl, mark string) map[string]bool {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, m := range regexp.MustCompile(decl).FindAllStringSubmatch(string(src), -1) {
		want[m[1]] = strings.HasSuffix(m[1], mark)
	}
	return want
}

// checkGuardedBy compares the findings of the functions of want (by the function of the source) with it: the checks, the note
// and the confidence go together.
func checkGuardedBy(t *testing.T, rep report.Report, want map[string]bool) {
	t.Helper()
	got := map[string]bool{}
	for _, f := range rep.Findings {
		fn := f.Source.Func[strings.LastIndexAny(f.Source.Func, "#.:")+1:]
		if _, ok := want[fn]; !ok {
			continue
		}
		noted := false
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == taint.KindGuardedByCheck
		}
		if noted != (len(f.GuardedBy) > 0) || noted && f.Confidence != taint.ConfidenceReview {
			t.Errorf("%s: note = %v, guarded_by = %d, confidence = %s", fn, noted, len(f.GuardedBy), f.Confidence)
		}
		for _, c := range f.GuardedBy {
			if c.Position.File == "" || c.Position.Line == 0 || c.Snippet == "" {
				t.Errorf("%s: a check without a place or a text: %+v", fn, c)
			}
		}
		got[fn] = noted
	}
	for fn, w := range want {
		g, found := got[fn]
		switch {
		case !found:
			t.Errorf("%s: no finding", fn)
		case g != w:
			t.Errorf("%s: guarded_by = %v, want %v", fn, g, w)
		}
	}
}

func TestGoGuardedBy(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/guardedby")
	// the functions that hold the source of a finding
	want := guardedByWant(t, filepath.Join("..", "..", "testdata", "go", "cases", "guardedby", "app.go"),
		`(?m)^func (helperG|inlineG|checkedName|insideLoopG|calleeSinkG|loopSink|plain|after|noReturn|otherField|otherValue|earlyInCallee|panicCallee)\(`, "G")
	// checkedName holds the source that panicSourceG passes on
	want["checkedName"] = true
	checkGuardedBy(t, rep, want)
	names := map[string]string{}
	for _, f := range rep.Findings {
		for _, c := range f.GuardedBy {
			names[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = c.Check
		}
	}
	for fn, check := range map[string]string{"helperG": ".invalid", "inlineG": "(*regexp.Regexp).MatchString"} {
		if !strings.HasSuffix(names[fn], check) {
			t.Errorf("%s: the check is named %q, want %q", fn, names[fn], check)
		}
	}
}

func TestDartGuardedBy(t *testing.T) {
	t.Parallel()
	// the source (the `Request` of package:shelf) and the files of dart:io are built-in rows: the fixture has no rules
	fx := dartFixture(t, "guardedby")
	want := guardedByWant(t, filepath.Join(fx.dir, "lib", "app.dart"), `(?m)^Object\?? (\w+)\(`, "G")
	checkGuardedBy(t, fx.analyze(t, nil), want)
}

func TestRustGuardedBy(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "testdata", "rust", "cases", "guardedby"))); err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))
	want := guardedByWant(t, filepath.Join(dir, "src", "main.rs"), `(?m)^fn (\w+_g|plain|after|no_return|other_value)\(`, "_g")
	checkGuardedBy(t, rep, want)
}
