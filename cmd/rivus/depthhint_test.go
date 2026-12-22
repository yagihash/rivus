package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/testutil"
)

const depthHint = "-k 1 may let it finish"

// -k 1 is suggested only for a run that -timeout or -stop-memory stopped in the analysis with a depth of 2 or more.
func TestDepthHintOfAStoppedRun(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "scc")
	for _, c := range []struct {
		name  string
		stage string // where -stop-memory stops ("": it does not)
		args  []string
		want  bool
	}{
		{"complete", "", nil, false},
		{"timeout", "", []string{"-timeout", "1ns"}, true},
		{"timeout at -k 2", "", []string{"-timeout", "1ns", "-k", "2"}, true},
		{"timeout at -k 1", "", []string{"-timeout", "1ns", "-k", "1"}, false},
		{"memory in the analysis", stageTaint, []string{"-stop-memory", "64GiB"}, true},
		{"memory in the analysis at -k 1", stageTaint, []string{"-stop-memory", "64GiB", "-k", "1"}, false},
		{"memory at extract", stageExtract, []string{"-stop-memory", "64GiB"}, false},
		{"memory at load", stageLoad, []string{"-stop-memory", "64GiB"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			args := append([]string{"analyze", "-rules", "rules.yaml", "-detail", "summary"}, c.args...)
			r := runEnv(t, dir, []string{stopStageEnv + "=" + c.stage}, 5*time.Minute, append(args, "./...")...)
			wantCode := 0
			if c.stage != "" || c.args != nil {
				wantCode = exitIncomplete
			}
			if r.code != wantCode {
				t.Fatalf("exit %d, want %d:\n%s", r.code, wantCode, r.stderr)
			}
			want := 0
			if c.want {
				want = 1
			}
			if n := strings.Count(r.stderr, depthHint); n != want {
				t.Errorf("the hint is said %d times, want %d:\n%s", n, want, r.stderr)
			}
		})
	}
}
