package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/testutil"
)

// The fixtures "twice": chains of 40 and 60 functions that each pass a value through the two levels after them. The path
// of the chain of 40 is just under 2^30 steps (counted exactly), that of the chain of 60 is far over it (a lower bound).
// A finding has to be made from the parts that the path shares: written out, it does not fit in memory. They are not
// under cases/: the tests that read all cases would write out their summaries in full.

// analyzeTwice runs rivus on a fixture "twice" and holds it to a few seconds (the deadline is far above what it
// takes, for a slow machine) and 1 GiB.
func analyzeTwice(t *testing.T, dir string, args ...string) report.Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Stdin = noInput()
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("rivus %v: %v", args, err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if peak := rep.Summary.MemoryPeakBytes; peak <= 0 || peak > 1<<30 {
		t.Errorf("memory_peak_bytes = %d, want at most 1 GiB", peak)
	}
	return rep
}

// checkTwice expects one finding in each of the four functions, with the middle of its path left out, and a check on
// the ones whose name ends in G.
func checkTwice(t *testing.T, rep report.Report) {
	t.Helper()
	checkGuardedBy(t, rep, map[string]bool{"plain": false, "checkedBeforeG": true, "checkedInsideG": true, "fields": false})
	if len(rep.Findings) != 4 {
		t.Errorf("findings = %d, want 4", len(rep.Findings))
	}
	// the chain of g is over what a rope counts: its number is a lower bound and says so
	omitted := regexp.MustCompile(`^path_steps_omitted: \d{9,} steps `)
	atLeast := regexp.MustCompile(`^path_steps_omitted: at least \d{9,} steps `)
	for _, f := range rep.Findings {
		fn := f.Source.Func[strings.LastIndexAny(f.Source.Func, "#.")+1:]
		want := omitted
		if fn == "checkedInsideG" {
			want = atLeast
		}
		found := false
		for _, u := range f.Uncertainties {
			found = found || u.Kind == taint.KindDepthLimit && want.MatchString(u.Detail)
		}
		if !found {
			t.Errorf("%s: no note %q", fn, want)
		}
	}
}

func TestGoFindingOfAValuePassedTwice(t *testing.T) {
	t.Parallel()
	checkTwice(t, analyzeTwice(t, testutil.Testdata(), "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./twice"))
}

func TestDartFindingOfAValuePassedTwice(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "twice"))
	if err != nil {
		t.Fatal(err)
	}
	fx := dartPackage(t, dart, dir)
	// the source (the `Request` of package:shelf) and the files of dart:io are built-in rows: the fixture has no rules
	checkTwice(t, analyzeTwice(t, fx.dir, "analyze", "-ir", fx.ir))
}
