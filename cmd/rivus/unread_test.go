package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// A type error in one line of a package takes the packages that import it out of the analysis (go/ssa
// builds nothing for them), and they stay in `packages`. The output says which packages were read and
// not built and how many functions that is, in summary.unread and as a missing_source uncertainty for
// each; the findings do not change and the exit status is that of an incomplete run (testdata/go/cases/illtyped).
func TestUnreadPackagesAreTold(t *testing.T) {
	t.Parallel()
	var rep report.Report
	cmd := exec.Command(binary, "analyze", "-C", "cases/illtyped", "-rules", "cases/illtyped/rules.yaml", "-rules", "cases/illtyped/rules.rules.yaml", "./...")
	cmd.Dir = testutil.Testdata()
	cmd.Stdin = noInput()
	out, err := cmd.Output()
	if err := notFailed(err); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}

	u := rep.Summary.Unread
	if u == nil {
		t.Fatalf("summary.unread is absent: %+v", rep.Summary)
	}
	// broken (2 functions: the type error is in it), user (2), top (1); fine is built
	if u.Packages != 3 || u.Functions != 5 {
		t.Errorf("unread = %d packages, %d functions; want 3 and 5", u.Packages, u.Functions)
	}
	var names []string
	for _, p := range u.Top {
		names = append(names, strings.TrimPrefix(p.Package, "example.com/illtyped/"))
		if !strings.Contains(p.Why, "does not type-check") {
			t.Errorf("%s: the reason is missing: %q", p.Package, p.Why)
		}
	}
	// the most functions first, then the name
	if got := strings.Join(names, " "); got != "broken user top" {
		t.Errorf("top = %q, want %q", got, "broken user top")
	}
	// a package that depends on the one with the error says whose error it is
	for _, p := range u.Top {
		if strings.HasSuffix(p.Package, "/user") && !strings.Contains(p.Why, "/broken") {
			t.Errorf("user does not name the package it depends on: %q", p.Why)
		}
	}

	// the packages stay listed, and the flow of the package that was built is still found; nothing
	// of the unread ones is (what the run does not see is not a finding)
	if len(rep.Packages) != 5 {
		t.Errorf("packages = %v, want the five of the case (lib, broken, user, top, fine)", rep.Packages)
	}
	if len(rep.Findings) != 1 || !strings.HasSuffix(rep.Findings[0].Sink.Position.File, "fine/fine.go") {
		t.Errorf("findings = %d, want the one of fine", len(rep.Findings))
	}

	// each unread package is a missing_source uncertainty
	told := map[string]bool{}
	for _, un := range rep.Uncertainties {
		if un.Kind == "missing_source" && strings.HasPrefix(un.Detail, "not analysed:") {
			told[strings.TrimPrefix(un.Symbol, "example.com/illtyped/")] = true
		}
	}
	for _, n := range []string{"broken", "user", "top"} {
		if !told[n] {
			t.Errorf("no missing_source uncertainty for %s: %v", n, told)
		}
	}
	if told["fine"] {
		t.Error("fine was built, and is told as unread")
	}
}

// A run in which every package builds has no summary.unread.
func TestUnreadIsAbsentWhenEverythingBuilt(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/hello")
	if rep.Summary.Unread != nil {
		t.Errorf("summary.unread = %+v for a program that built", rep.Summary.Unread)
	}
}

// A package that does not compile (two main functions in one package, in two files) is not in the result, and the result then
// says it is a part: summary.incomplete, the package and the kind in incomplete_reasons, and the exit code of an incomplete
// analysis (4), as for a limit that was reached. The file with the flow, given alone, has its findings (testdata/go/cases/dupmain).
func TestUnreadPackageMakesTheRunIncomplete(t *testing.T) {
	t.Parallel()
	run := func(args ...string) (int, report.Report) {
		cmd := exec.Command(binary, append([]string{"analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml"}, args...)...)
		cmd.Dir = filepath.Join(testutil.Testdata(), "cases", "dupmain")
		cmd.Stdin = noInput()
		var out bytes.Buffer
		cmd.Stdout = &out
		code := 0
		if err := cmd.Run(); err != nil {
			var ee *exec.ExitError
			if !errors.As(err, &ee) {
				t.Fatal(err)
			}
			code = ee.ExitCode()
		}
		var rep report.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("exit code %d: %v", code, err)
		}
		return code, rep
	}

	code, rep := run("./...")
	if code != exitIncomplete {
		t.Errorf("exit code = %d, want %d", code, exitIncomplete)
	}
	if !rep.Summary.Incomplete {
		t.Error("summary.incomplete is false for a package that was not read")
	}
	want := "unread_package:example.com/dupmain:type_error"
	if len(rep.Summary.IncompleteReasons) != 1 || rep.Summary.IncompleteReasons[0] != want {
		t.Errorf("incomplete_reasons = %v, want [%s]", rep.Summary.IncompleteReasons, want)
	}
	if len(rep.Findings) != 0 {
		t.Errorf("findings = %d: the package was not built, nothing is found in it", len(rep.Findings))
	}

	// the file with the flow alone is a complete run with its findings
	code, rep = run("b.go")
	if code != 0 || rep.Summary.Incomplete || len(rep.Summary.IncompleteReasons) != 0 {
		t.Errorf("b.go alone: exit %d, incomplete %v %v; want 0, false", code, rep.Summary.Incomplete, rep.Summary.IncompleteReasons)
	}
	if len(rep.Findings) == 0 {
		t.Error("b.go alone has no finding")
	}
}

// Every package of the module is unread (one does not type-check, the other imports it): no function was analysed, and the
// run is incomplete all the same, with a reason for each package (testdata/go/cases/allunread).
func TestAllPackagesUnreadMakesTheRunIncomplete(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Dir = filepath.Join(testutil.Testdata(), "cases", "allunread")
	cmd.Stdin = noInput()
	var out bytes.Buffer
	cmd.Stdout = &out
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("exit code %d: %v", code, err)
	}
	if code != exitIncomplete || !rep.Summary.Incomplete {
		t.Errorf("exit code = %d, incomplete = %v; want %d, true", code, rep.Summary.Incomplete, exitIncomplete)
	}
	want := []string{
		"unread_package:example.com/allunread/app:dependency_error",
		"unread_package:example.com/allunread/lib:type_error",
	}
	got := append([]string(nil), rep.Summary.IncompleteReasons...)
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("incomplete_reasons = %v, want %v", got, want)
	}
	if len(rep.Findings) != 0 {
		t.Errorf("findings = %d, want 0", len(rep.Findings))
	}
}
