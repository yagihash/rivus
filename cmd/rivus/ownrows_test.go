package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A model row for a function of the project whose parameter is a source adds to what its body does: the finding at the
// caller is there with the row as it is without it (testdata/dart/cases/ownrows, testdata/rust/cases/ownrows).
func TestModelRowOfAProjectFunctionDart(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "ownrows")
	for _, extra := range [][]string{nil, {"-rules", filepath.Join(fx.dir, "rows.yaml")}} {
		if !sinkFuncs(fx.analyze(t, nil, extra...))["caller"] {
			t.Errorf("%v: no finding in caller", extra)
		}
	}
}

func TestModelRowOfAProjectFunctionRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(t.TempDir(), "ownrows")
	copyTree(t, "../../testdata/rust/cases/ownrows", proj)
	base := []string{"analyze", "-lang", "rust", "-C", proj, "-rules", filepath.Join(proj, "rules.yaml"), "-rules", filepath.Join(proj, "rules.rules.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		base = append(base, "-unsafe-host-exec")
	}
	for _, extra := range [][]string{nil, {"-rules", filepath.Join(proj, "rows.yaml")}} {
		cmd := exec.Command(binary, append(append([]string{}, base...), extra...)...)
		cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v\n%s", extra, err, stderr.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range rep.Findings {
			found = found || strings.HasSuffix(f.Sink.Func, "::caller")
		}
		if !found {
			t.Errorf("%v: no finding in caller", extra)
		}
	}
}
