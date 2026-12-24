package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A limit that is reached while the findings are built leaves the ones built so far, and says how many flows are missing.
func TestStoppedWhileBuildingFindings(t *testing.T) {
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

func main() {
	exec.Command(os.Getenv("A")).Run()
	exec.Command(os.Getenv("B")).Run()
	exec.Command(os.Getenv("C")).Run()
}
`,
	})
	full := runPartial(t, dir, nil, "./...")
	if full.code != 0 || len(full.findings) != 3 {
		t.Fatalf("complete run: exit %d, findings %v\n%s", full.code, full.findings, full.stderr)
	}
	for _, limit := range []struct {
		flags  []string
		reason string
	}{
		{[]string{"-timeout", "1h"}, report.ReasonTimeout},
		{[]string{"-stop-memory", "64GiB"}, report.ReasonMemory},
	} {
		args := append(slices.Clone(limit.flags), "./...")
		for n := 1; n < 3; n++ {
			env := []string{"RIVUS_INTERNAL_STOP_AFTER_FINDINGS=" + strconv.Itoa(n)}
			r := runPartial(t, dir, env, args...)
			if r.code != exitIncomplete || !slices.Equal(r.summary.IncompleteReasons, []string{limit.reason}) || len(r.findings) != n || r.summary.FunctionsUnfinished != nil {
				t.Errorf("%s after %d findings: exit %d, reasons %v, findings %v, unfinished %+v\n%s", limit.reason, n, r.code, r.summary.IncompleteReasons, r.findings, r.summary.FunctionsUnfinished, r.stderr)
			}
			if again := runPartial(t, dir, env, args...); !slices.Equal(again.findings, r.findings) {
				t.Errorf("%s after %d findings: %v, then %v", limit.reason, n, r.findings, again.findings)
			}
			want := fmt.Sprintf("%d of the 3 flows found were not made into findings", 3-n)
			if details := depthLimitDetails(t, dir, env, args...); !slices.ContainsFunc(details, func(d string) bool { return strings.Contains(d, want) }) {
				t.Errorf("%s after %d findings: no note %q in %q", limit.reason, n, want, details)
			}
			if note := fmt.Sprintf("rivus: %d flow(s) that were found were not made into findings", 3-n); !strings.Contains(r.stderr, note) {
				t.Errorf("%s after %d findings: stderr has no %q:\n%s", limit.reason, n, note, r.stderr)
			}
		}
		// a limit that is reached only once the last finding is built has left nothing out
		r := runPartial(t, dir, []string{"RIVUS_INTERNAL_STOP_AFTER_FINDINGS=3"}, args...)
		if r.code != 0 || r.summary.Incomplete || !slices.Equal(r.findings, full.findings) {
			t.Errorf("%s after all findings: exit %d, reasons %v, findings %v\n%s", limit.reason, r.code, r.summary.IncompleteReasons, r.findings, r.stderr)
		}
	}
}

// depthLimitDetails are the texts of the depth_limit uncertainties of a run.
func depthLimitDetails(t *testing.T, dir string, env []string, args ...string) []string {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-workers", "1", "-rules", "rules.yaml"}, args...)...)
	cmd.Stdin, cmd.Dir = noInput(), dir
	cmd.Env = append(os.Environ(), env...)
	out, _ := cmd.Output() // exit code 4: the result is written all the same
	var rep struct {
		Uncertainties []struct {
			Kind   string `json:"kind"`
			Detail string `json:"detail"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	var details []string
	for _, u := range rep.Uncertainties {
		if u.Kind == "depth_limit" {
			details = append(details, u.Detail)
		}
	}
	return details
}
