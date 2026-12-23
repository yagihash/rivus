package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

type partialRun struct {
	code     int
	stderr   string
	findings []string // "<source line>-><sink line>"
	summary  report.Summary
}

func runPartial(t *testing.T, dir string, env []string, args ...string) partialRun {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-workers", "1", "-rules", "rules.yaml"}, args...)...)
	cmd.Stdin, cmd.Dir = noInput(), dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	r := partialRun{}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		r.code = ee.ExitCode()
	}
	r.stderr = errb.String()
	var rep struct {
		Findings []struct {
			Category string `json:"category"`
			Source   struct {
				Position struct {
					Line int `json:"line"`
				} `json:"position"`
			} `json:"source"`
			Sink struct {
				Position struct {
					Line int `json:"line"`
				} `json:"position"`
			} `json:"sink"`
		} `json:"findings"`
		Summary report.Summary `json:"summary"`
	}
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("%v: exit %d, output is not JSON: %v\n%s", args, r.code, err, r.stderr)
	}
	for _, f := range rep.Findings {
		if f.Source.Position.Line == 0 || f.Sink.Position.Line == 0 {
			t.Fatalf("a finding with no position: %+v", f)
		}
		r.findings = append(r.findings, fmt.Sprintf("%s:%d->%d", f.Category, f.Source.Position.Line, f.Sink.Position.Line))
	}
	r.summary = rep.Summary
	return r
}

// checkStoppedPartial stops the analysis of target after every number of function analyses, by -timeout and by -stop-memory,
// and checks what each stopped run says: the flows of the finished functions are findings, the other functions are listed, and
// no finding is one that the complete run does not have. done is a finding that is there before the whole program is analysed.
func checkStoppedPartial(t *testing.T, dir string, target []string) {
	t.Helper()
	full := runPartial(t, dir, nil, target...)
	if full.code != 0 || len(full.findings) < 2 || full.summary.FunctionsUnfinished != nil {
		t.Fatalf("complete run: exit %d, findings %v, unfinished %+v\n%s", full.code, full.findings, full.summary.FunctionsUnfinished, full.stderr)
	}
	for _, limit := range []struct {
		flags  []string
		reason string
	}{
		{[]string{"-timeout", "1h"}, report.ReasonTimeout},
		{[]string{"-stop-memory", "64GiB"}, report.ReasonMemory},
	} {
		partial := false
		for n := 1; ; n++ {
			if n > 100 {
				t.Fatalf("%s: the run still stops after %d analyses", limit.reason, n)
			}
			r := runPartial(t, dir, []string{"RIVUS_INTERNAL_STOP_AFTER_FUNCS=" + strconv.Itoa(n)}, append(slices.Clone(limit.flags), target...)...)
			for _, f := range r.findings {
				if !slices.Contains(full.findings, f) {
					t.Errorf("%s after %d: finding %s is not one of the complete run %v", limit.reason, n, f, full.findings)
				}
			}
			u := r.summary.FunctionsUnfinished
			if u == nil {
				break // nothing was left to analyse
			}
			if r.code != exitIncomplete || !slices.Equal(r.summary.IncompleteReasons, []string{limit.reason}) {
				t.Errorf("%s after %d: exit %d, reasons %v", limit.reason, n, r.code, r.summary.IncompleteReasons)
			}
			if u.Functions != u.Project+u.Dependencies || u.NotAnalyzed > u.Functions || len(u.Top) != min(u.Functions, 10) || u.Top[0].Func == "" || u.Top[0].Package == "" {
				t.Errorf("%s after %d: functions_unfinished %+v", limit.reason, n, u)
			}
			if !strings.Contains(r.stderr, "summary.functions_unfinished") || !strings.Contains(r.stderr, u.Top[0].Func) {
				t.Errorf("%s after %d: stderr does not name the functions:\n%s", limit.reason, n, r.stderr)
			}
			partial = partial || len(r.findings) > 0 && len(r.findings) < len(full.findings)
		}
		if !partial {
			t.Errorf("%s: no stopped run had a part of the findings", limit.reason)
		}
	}
	// a function that the work limit cut is named
	r := runPartial(t, dir, []string{"RIVUS_INTERNAL_BUDGET=1"}, target...)
	c := r.summary.FunctionsCut
	if r.code != exitIncomplete || !slices.Contains(r.summary.IncompleteReasons, report.ReasonBudget) || c == nil || len(c.Top) == 0 || c.Top[0].Limit != "budget" || !strings.Contains(r.stderr, c.Top[0].Func) {
		t.Errorf("budget: exit %d, reasons %v, functions_cut %+v\n%s", r.code, r.summary.IncompleteReasons, c, r.stderr)
	}
}

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestStoppedRunWritesWhatWasFinished(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"go.mod": "module stopped\n\ngo 1.27\n",
		"rules.yaml": `ruleset: test/stopped@1
sources:
  - symbol: os.Getenv
    labels: [user_input]
sinks:
  - symbol: os/exec.Command
    category: command_injection
    args: [0]
`,
		"a.go": `package main

import (
	"os"
	"os/exec"
)

func direct() { exec.Command(os.Getenv("A")).Run() }

func inner(s string) string  { return s + "i" }
func middle(s string) string { return inner(s) }
func outer()                 { exec.Command(middle(os.Getenv("B"))).Run() }

func ping(s string, n int) string {
	if n == 0 {
		return s
	}
	return pong(s, n-1)
}
func pong(s string, n int) string { return ping(s, n) }
func loop()                       { exec.Command(ping(os.Getenv("C"), 3)).Run() }

func main() {
	direct()
	outer()
	loop()
}
`,
	})
	checkStoppedPartial(t, dir, []string{"./..."})
}

func TestStoppedDartRunWritesWhatWasFinished(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir := writeFiles(t, map[string]string{
		"pubspec.yaml": "name: stopped\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"rules.yaml": `ruleset: test/stopped-dart@1
sources:
  - symbol: dart:io#Platform.environment
    labels: [user_input]
sinks:
  - symbol: dart:io#Process.run
    category: command_injection
    args: [0]
`,
		"lib/a.dart": `import 'dart:io';

void direct() {
  Process.run(Platform.environment['A']!, []);
}

String inner(String s) => s + 'i';
String middle(String s) => inner(s);
void outer() {
  Process.run(middle(Platform.environment['B']!), []);
}

String ping(String s, int n) => n == 0 ? s : pong(s, n - 1);
String pong(String s, int n) => ping(s, n);
void loop() {
  Process.run(ping(Platform.environment['C']!, 3), []);
}
`,
	})
	// the code is extracted once; every run reads the same IR
	checkStoppedPartial(t, dir, []string{"-ir", dartPackage(t, dart, dir).ir})
}
