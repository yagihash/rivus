package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// notedFuncs are the functions, by their names after sep, that have a note that a function given to a library is not known
// (unresolved_callee, or assumed_call).
func notedFuncs(rep report.Report, sep string) []string {
	var out []string
	for _, u := range rep.Uncertainties {
		if !strings.Contains(u.Func, "nocallback") {
			continue
		}
		if u.Kind != taint.KindUnresolvedCallee && u.Kind != taint.KindAssumedCall {
			continue
		}
		name := u.Func[strings.LastIndex(u.Func, sep)+len(sep):]
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// A row of calls names a function that the call may leave out (testdata/go/cases/nocallback): where nil is given for
// certain there is no note and nothing is assumed to come out; where the function is not known, both stay.
func TestNoFunctionGivenGo(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-rules", "cases/nocallback/rules.yaml", "./cases/nocallback")
	if got, want := notedFuncs(rep, "."), []string{"Branch", "Either", "Param"}; !slices.Equal(got, want) {
		t.Errorf("notes of an unknown function in %v, want %v", got, want)
	}
	var found []string
	for f := range sourceFuncs(rep) {
		found = append(found, f[strings.LastIndex(f, ".")+1:])
	}
	slices.Sort(found)
	if want := []string{"Branch", "Either", "Given", "Param"}; !slices.Equal(found, want) {
		t.Errorf("findings start in %v, want %v", found, want)
	}
}

// The call graph does not say that a call that is given no function may run more.
func TestDriftGoNoFunctionGiven(t *testing.T) {
	t.Parallel()
	driftWant(t, driftGo(t, driftAbs(t, "testdata", "go"), "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-rules", "cases/nocallback/rules.yaml", "./cases/nocallback"), nil)
}

// The same for Dart (testdata/dart/cases/nocallback): an argument that is left out, named or positional, is none, and a
// parameter passed on is not known.
func TestNoFunctionGivenDart(t *testing.T) {
	t.Parallel()
	rep := dartFixture(t, "nocallback").analyze(t, nil)
	if got, want := notedFuncs(rep, "#"), []string{"branch", "param", "wrap"}; !slices.Equal(got, want) {
		t.Errorf("notes of an unknown function in %v, want %v", got, want)
	}
	var found []string
	for f := range sourceFuncs(rep) {
		found = append(found, f)
	}
	slices.Sort(found)
	if want := []string{"branch", "given", "param"}; !slices.Equal(found, want) {
		t.Errorf("findings start in %v, want %v", found, want)
	}
}

func TestDriftDartNoFunctionGiven(t *testing.T) {
	t.Parallel()
	driftWant(t, driftDart(t, "nocallback"), nil)
}

// A None that is made where it is passed gives no function; a constant of another kind, and an Option that may have been
// filled, stay noted. It needs the extractor (RIVUS_RUST).
func TestNoFunctionGivenRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(t.TempDir(), "nocallback")
	copyTree(t, "../../testdata/rust/cases/nocallback", proj)
	args := []string{"analyze", "-lang", "rust", "-C", proj, "-rules", filepath.Join(proj, "rules.yaml"), "-rules", filepath.Join(proj, "rules.rules.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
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
	if got, want := notedFuncs(rep, "::"), []string{"borrowed", "branch", "filled", "given", "param", "replaced"}; !slices.Equal(got, want) {
		t.Errorf("notes in %v, want %v", got, want)
	}
}
