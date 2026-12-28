package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// The reads_config rows of the Dart and Rust models (dart-config.yaml, rust-config.yaml) say that what a lookup of the
// environment returns carries no taint of what is given to it: testdata/{dart,rust}/cases/configreads. A case is a function with a
// source; its name ends in F (there must be a finding) or C (there must be none).
func TestDartConfigReads(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "configreads")
	checkConfigCases(t, fx.read(t, "configreads.dart"), `(?m)^void (\w+[FC])\(`, sourceFuncs(fx.analyze(t, nil)))
}

func TestRustConfigReads(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust", "cases", "configreads"))
	if err != nil {
		t.Fatal(err)
	}
	stream := runIn(t, bin, dir, nil, dir)
	ir := filepath.Join(t.TempDir(), "configreads.jsonl")
	if err := os.WriteFile(ir, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	out := runIn(t, binary, dir, nil, "analyze", "-ir", ir, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"), "-no-project-rules")
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		seen[f.Source.Func[strings.LastIndex(f.Source.Func, "::")+2:]] = true
	}
	checkConfigCases(t, string(src), `(?m)^pub fn (\w+_[fc])\(`, seen)
}

// An entry of a user's file that says `reads_config` makes the trace of where a value comes from end at the function,
// and changes no finding: it is not a row, so the bundled row of os.ReadFile stays beside it.
func TestGoReadsConfigOfTheUser(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-reads-config"))
	if err != nil {
		t.Fatal(err)
	}
	analyze := func(extra ...string) report.Report {
		args := append([]string{"analyze", "-C", dir, "-rules", filepath.Join(dir, "rules.yaml"), "-no-project-rules"}, extra...)
		var rep report.Report
		if err := json.Unmarshal(runIn(t, binary, dir, nil, append(args, "./...")...), &rep); err != nil {
			t.Fatal(err)
		}
		return rep
	}
	checkUserReadsConfig(t, 2, "ex.readConf", analyze(), analyze("-rules", filepath.Join(dir, "reads.yaml")))
}

func TestDartReadsConfigOfTheUser(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "userconfig")
	checkUserReadsConfig(t, 1, "package:userconfig/main.dart#readConf", fx.analyze(t, nil), fx.analyze(t, []string{"-rules", filepath.Join(fx.dir, "reads.yaml")}))
}

// checkUserReadsConfig compares the run without the entry of function and the run with it.
func checkUserReadsConfig(t *testing.T, findings int, function string, without, with report.Report) {
	t.Helper()
	ids := func(rep report.Report) (out []string) {
		for _, f := range rep.Findings {
			out = append(out, f.ID)
		}
		slices.Sort(out)
		return out
	}
	if len(without.Findings) != findings || !slices.Equal(ids(without), ids(with)) {
		t.Errorf("findings without the entry %v, with it %v, want the same %d", ids(without), ids(with), findings)
	}
	// stops are the ends of the traces of the conditions that say a configuration is read by the function
	stops := func(rep report.Report) (n int) {
		for _, f := range rep.Findings {
			for _, c := range f.ConditionalNodes {
				if c.Provenance == nil {
					continue
				}
				for _, u := range c.Provenance.Unresolved {
					if u.TerminalKind == taint.KindConfigRead && strings.HasSuffix(u.Detail, " by "+function) {
						n++
					}
				}
			}
		}
		return n
	}
	if got := stops(without); got != 0 {
		t.Errorf("%d traces end at %s without the entry", got, function)
	}
	if got := stops(with); got != 1 {
		t.Errorf("%d traces end at %s with the entry, want 1", got, function)
	}
	if len(with.Summary.UnmatchedRules) != 0 {
		t.Errorf("unmatched_rules = %+v", with.Summary.UnmatchedRules)
	}
}

// The name of a `reads_config` entry that no function has is said as that of a row, and once beside a row of the file.
func TestReadsConfigThatMeetsNothing(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-reads-config"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "none.yaml")
	const model = "model: ex/none\nlanguage: go\nentries:\n" +
		"  - function: ex.nope\n    reads_config: true\n" +
		"  - function: ex.gone\n    moves: none\n    reads_config: true\n" +
		"  - function: ex.source\n    reads_config: true\n"
	if err := os.WriteFile(file, []byte(model), 0o644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(binary, "analyze", "-C", dir, "-rules", file, "-no-project-rules", "./...")
	var stderr strings.Builder
	c.Stderr = &stderr
	out, err := c.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		got = append(got, u.Role+" "+u.Symbol)
	}
	if want := []string{"config_read ex.nope", "propagator ex.gone"}; !slices.Equal(got, want) {
		t.Errorf("unmatched_rules = %q, want %q", got, want)
	}
	if !strings.Contains(stderr.String(), "config_read ex.nope") {
		t.Errorf("stderr does not name ex.nope:\n%s", stderr.String())
	}
}

func checkConfigCases(t *testing.T, src, pattern string, seen map[string]bool) {
	t.Helper()
	cases := 0
	for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(src, -1) {
		cases++
		if want := strings.HasSuffix(strings.ToLower(m[1]), "f"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 2 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
