package probe

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// childEnv makes the test binary the process of one package, as Each starts it.
const childEnv = "PROBE_TEST_CHILD"

func TestMain(m *testing.M) {
	if os.Getenv(childEnv) != "" {
		if err := testChild(context.Background(), os.Args[len(os.Args)-1]); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func probeEach(t *testing.T, cfg Config, lim Limits) []PackageReport {
	t.Helper()
	t.Setenv(childEnv, "1")
	reports, err := Each(context.Background(), cfg, lim, []string{os.Args[0]}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return reports
}

func TestEachComparesTheFunctionsThatTheRowsName(t *testing.T) {
	reports := probeEach(t, Config{Dir: "testdata/lib", RuleFiles: []string{"testdata/rows.yaml"}}, Limits{})
	var pkgs []string
	for _, r := range reports {
		pkgs = append(pkgs, r.Package)
		if r.Outcome != Done {
			t.Fatalf("%s: %s %s", r.Package, r.Outcome, r.Err)
		}
	}
	if want := []string{"example.com/lib", "example.com/lib/internal/base"}; !slices.Equal(pkgs, want) {
		t.Fatalf("packages %q, want %q", pkgs, want)
	}
	lib := reports[0].Report
	for _, f := range lib.Funcs {
		if f.NoRow {
			t.Errorf("%s has no row and is compared", f.Symbol)
		}
	}
	if !slices.Contains(lib.Missing, "example.com/lib.Exported") || slices.Contains(lib.Missing, "example.com/lib.Upper") {
		t.Errorf("functions with no row: %q", lib.Missing)
	}
	// the row of Asm is about a function that has no body
	if !slices.Contains(lib.NoBody, "example.com/lib.Asm") {
		t.Errorf("no body: %q", lib.NoBody)
	}
	tally := TallyOf(reports)
	if tally.Flows[NotInRow] == 0 || tally.Flows[Match] == 0 || tally.Flows[CannotConfirm] == 0 || tally.Flows[NumberArg] == 0 {
		t.Errorf("flows: %v", tally.Flows)
	}
	if tally.NoBody != len(lib.NoBody) || tally.NoRow != len(lib.Missing)+len(reports[1].Report.Missing) {
		t.Errorf("tally %+v", tally)
	}
}

func TestEachProbesAPackageThatIsGivenTwiceOnce(t *testing.T) {
	const base, lib = "example.com/lib/internal/base", "example.com/lib"
	given := []string{base, lib, base}
	reports := probeEach(t, Config{Dir: "testdata/lib", RuleFiles: []string{"testdata/rows.yaml"}, Packages: given}, Limits{})
	var pkgs []string
	for _, r := range reports {
		pkgs = append(pkgs, r.Package)
	}
	if !slices.Equal(pkgs, []string{lib, base}) || !slices.Equal(given, []string{base, lib, base}) {
		t.Errorf("packages %q of %q", pkgs, given)
	}
}

// A package that does not end within a limit is reported so, with every function that its rows name.
func TestEachSaysWhatItCut(t *testing.T) {
	cfg := Config{Dir: "testdata/lib", RuleFiles: []string{"testdata/rows.yaml"}}
	for want, lim := range map[Outcome]Limits{
		OutOfTime:   {Package: time.Millisecond},
		OutOfMemory: {Memory: 1},
	} {
		reports := probeEach(t, cfg, lim)
		symbols := 0
		for _, r := range reports {
			if r.Outcome != want || r.Report != nil {
				t.Errorf("%s: %s %s, want %s", r.Package, r.Outcome, r.Err, want)
			}
			symbols += len(r.Symbols)
		}
		tally := TallyOf(reports)
		if symbols == 0 || tally.Cut[want] != symbols || len(tally.Flows) != 0 {
			t.Errorf("%s: %+v, %d functions", want, tally, symbols)
		}
	}
}

// The limit of one function cuts the function and not its package: it is counted as cut, not by its flows.
func TestEachCountsAFunctionThatIsCut(t *testing.T) {
	cfg := Config{Dir: "testdata/lib", RuleFiles: []string{"testdata/rows.yaml"}, FuncTimeout: time.Nanosecond}
	tally := TallyOf(probeEach(t, cfg, Limits{}))
	if tally.Cut[Done] == 0 {
		t.Errorf("nothing was cut: %+v", tally)
	}
}

func TestEachReportsAPackageThatCannotBeProbed(t *testing.T) {
	cfg := Config{Dir: "testdata/nowhere", RuleFiles: []string{"testdata/rows.yaml"}}
	reports := probeEach(t, cfg, Limits{})
	for _, r := range reports {
		if r.Outcome != Failed || r.Err == "" {
			t.Errorf("%s: %s %q", r.Package, r.Outcome, r.Err)
		}
	}
	if tally := TallyOf(reports); tally.Failed == 0 {
		t.Errorf("%+v", tally)
	}
}

// Flows that the bodies of the standard library have and that the bundled rows did not say when this comparison was
// made. A change to one of these rows, or to the library, changes what is expected here. What io/fs.Glob takes from its
// file system comes through io/fs.ReadDir, of its own package, whose row is not used for the body: the bodies alone call
// an interface there, and cannot tell.
func TestKnownMissesOfTheBundledRows(t *testing.T) {
	for pkg, want := range map[string]map[string][]string{
		"io/ioutil":     {"io/ioutil.TempFile": {"arg0>result0: not in the row", "arg1>result0: not in the row"}},
		"io/fs":         {"io/fs.Glob": {"arg0>result0: cannot confirm"}},
		"net/http":      {"(net/http.Header).Set": {"arg0>recv: not in the row"}, "(net/http.Header).Add": {"arg0>recv: not in the row"}},
		"net/textproto": {"(net/textproto.MIMEHeader).Set": {"arg0>recv: not in the row"}, "(net/textproto.MIMEHeader).Add": {"arg0>recv: not in the row"}},
	} {
		var symbols []string
		for s := range want {
			symbols = append(symbols, s)
		}
		r, err := Run(context.Background(), Config{Dir: "testdata/lib", Unrowed: pkg, Rows: symbols})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string][]string{}
		for _, f := range r.Funcs {
			got[f.Symbol] = lines(f)
		}
		for symbol, flows := range want {
			for _, f := range flows {
				if !slices.Contains(got[symbol], f) {
					t.Errorf("%s: %q does not have %q", symbol, got[symbol], f)
				}
			}
		}
	}
}

// A shipped pack is read as the bundled file that it is: as a rule file of a user it is refused.
func TestBundledPacksAreRead(t *testing.T) {
	sets, err := bundledSets([]string{"packs"})
	if err != nil {
		t.Fatal(err)
	}
	symbols := rowSymbols(sets)
	if len(symbols["github.com/gin-gonic/gin"]) == 0 {
		t.Errorf("no rows of gin: %d packages", len(symbols))
	}
	// a file of another language is refused, not read as Go or dropped by a group that comes after it
	for _, names := range [][]string{{"dart-path.yaml"}, {"dart-path.yaml", "std"}, {"std", "dart-path.yaml"}} {
		if _, err := bundledSets(names); err == nil || !strings.Contains(err.Error(), "dart-path.yaml") {
			t.Errorf("%q: %v", names, err)
		}
	}
	std, err := bundledSets([]string{"std"})
	if err != nil {
		t.Fatal(err)
	}
	if s := rowSymbols(std); !slices.Contains(s["io/fs"], "io/fs.Glob") || len(s["github.com/gin-gonic/gin"]) != 0 {
		t.Errorf("std rows: %q", s["io/fs"])
	}
}
