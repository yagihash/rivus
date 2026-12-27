package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
	"github.com/yagihash/rivus/internal/testutil/memguard"
)

var binary string

func TestMain(m *testing.M) {
	memguard.Start()
	dir, err := os.MkdirTemp("", "rivus-cli")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "rivus")
	if guardOverlay, err = writeGuardOverlay(dir); err != nil {
		panic(err)
	}
	// the graph files go to the cache: not the user's
	os.Setenv("RIVUS_CACHE_DIR", filepath.Join(dir, "cache"))
	// the CARGO_HOME of the sandbox (rivus-cargo-*) goes here too, not to ~/Library/Application Support/rivus
	os.Setenv("RIVUS_RUST_DATA_DIR", filepath.Join(dir, "rust-data"))
	if b := os.Getenv("RIVUS_BINARY"); b != "" {
		// the backtest: the tests judge an older build of the engine. A variable left in the
		// environment would make every test of this package judge the wrong engine and stay green: it is said in
		// the log, and in CI (CI=true) it is a failure.
		if os.Getenv("CI") == "true" {
			fmt.Fprintf(os.Stderr, "RIVUS_BINARY=%s is set in CI: the tests would judge that binary, not this tree\n", b)
			os.RemoveAll(dir)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "rivus tests: RIVUS_BINARY=%s: judging that binary, not this tree\n", b)
		binary = b
	} else if out, err := buildRivus(binary).CombinedOutput(); err != nil {
		panic(string(out))
	}
	useDartExe(dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func rivus(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = testutil.Testdata()
	cmd.Stdin = noInput()
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = ee.Stderr
		}
		t.Fatalf("rivus %v: %v\n%s", args, err, stderr)
	}
	return out
}

func TestSitesCommand(t *testing.T) {
	t.Parallel()
	var out struct {
		SchemaVersion string `json:"schema_version"`
		Sites         []struct {
			Role   string `json:"role"`
			Symbol string `json:"symbol"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(rivus(t, "sites", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-role", "sink", "./cases/hello"), &out); err != nil {
		t.Fatal(err)
	}
	if out.SchemaVersion != "rivus.sites/1" || len(out.Sites) != 1 || out.Sites[0].Role != "sink" {
		t.Fatalf("unexpected output: %+v", out)
	}
}

func TestAnalyzeCommand(t *testing.T) {
	t.Parallel()
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/hello"), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 {
		t.Fatalf("want 1 finding, got %d", len(rep.Findings))
	}
	f := rep.Findings[0]
	if f.Source.Position.Line != 6 || f.Sink.Position.Line != 7 || len(f.Paths) != 1 || len(f.Paths[0].StepList()) == 0 {
		t.Errorf("unexpected finding: %+v", f)
	}
	want := "requires_review"
	if len(f.Uncertainties) == 0 {
		want = "no_uncertainty_on_path"
	}
	if f.Confidence != want || f.PathSteps != len(f.Paths[0].StepList()) {
		t.Errorf("confidence = %q, path_steps = %d", f.Confidence, f.PathSteps)
	}
	if !rep.Stats.Converged {
		t.Error("analysis did not converge")
	}
	// the counts the scale watch records: one finding built, and its steps kept
	if rep.Stats.FindingsBuilt != 1 || rep.Stats.PathStepsTotal != len(f.Paths[0].StepList()) {
		t.Errorf("findings_built = %d, path_steps_total = %d (the finding keeps %d steps)", rep.Stats.FindingsBuilt, rep.Stats.PathStepsTotal, len(f.Paths[0].StepList()))
	}
}

func TestSummaryDetailDropsPathsAndSnippets(t *testing.T) {
	t.Parallel()
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-detail", "summary", "./cases/hello"), &rep); err != nil {
		t.Fatal(err)
	}
	f := rep.Findings[0]
	if f.Paths != nil || f.Source.Snippet != "" || f.Sink.Snippet != "" {
		t.Errorf("summary detail still has paths or snippets: %+v", f)
	}
}

func TestIndexAndQueryWithoutSource(t *testing.T) {
	t.Parallel()
	idx := filepath.Join(t.TempDir(), "index.db")
	rivus(t, "index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", idx, "./cases/inter/...")

	// The query must be answered from the index alone.
	var res report.QueryResult
	out := rivus(t, "query", "-db", idx, "-sink", "example.com/cases/lib.Sink")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) == 0 || len(res.Groups) == 0 || len(res.Matched) == 0 {
		t.Fatalf("empty answer: %d findings, %d groups, %d matched", len(res.Findings), len(res.Groups), len(res.Matched))
	}
	for _, f := range res.Findings {
		if f.Sink.Symbol != "example.com/cases/lib.Sink" {
			t.Errorf("finding for another sink: %s", f.Sink.Symbol)
		}
	}

	// Asking about one site: its ID comes from the sites listing.
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-sites", "./cases/hello")
	var sinkID string
	for _, s := range rep.Sites {
		if s.Role == "sink" {
			sinkID = s.ID
		}
	}
	var bySite report.QueryResult
	rivusJSON(t, &bySite, "query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-site", sinkID, "./cases/hello")
	if len(bySite.Findings) != 1 || bySite.Findings[0].Sink.ID != sinkID {
		t.Fatalf("site query: %+v", bySite.Findings)
	}
}

func TestOneSidedQueryWithAdHocSymbol(t *testing.T) {
	t.Parallel()
	// "os.ReadFile" is not in the test rules but is a built-in sink; and the
	// query can also name a symbol no rule mentions.
	var res report.QueryResult
	rivusJSON(t, &res, "query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-source", "example.com/cases/lib.SourceBytes", "./cases/intra")
	if len(res.Findings) == 0 {
		t.Fatal("source query found nothing")
	}
	for _, f := range res.Findings {
		if f.Source.Symbol != "example.com/cases/lib.SourceBytes" {
			t.Errorf("finding from another source: %s", f.Source.Symbol)
		}
	}
}

func TestQueryNeedsExactlyOneQuestion(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(binary, "query", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/hello")
	cmd.Dir = testutil.Testdata()
	if err := cmd.Run(); err == nil {
		t.Fatal("query without a question must fail")
	}
}

func rivusJSON(t *testing.T, v any, args ...string) {
	t.Helper()
	if err := json.Unmarshal(rivus(t, args...), v); err != nil {
		t.Fatal(err)
	}
}

func TestImplementationLimitIsReported(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-max-implementations", "1", "./cases/impl")
	var limited bool
	for _, e := range rep.Expansions {
		if e.Limited && e.Count == 2 {
			limited = true
		}
	}
	if !limited {
		t.Fatalf("the limited expansion is not in the report: %+v", rep.Expansions)
	}
	var recorded bool
	for _, u := range rep.Uncertainties {
		if u.Kind == "dynamic_dispatch" && strings.HasPrefix(u.Detail, "expansion_limit") {
			recorded = true
		}
	}
	if !recorded {
		t.Error("the report must record that the rule was not expanded")
	}

	var all report.Report
	rivusJSON(t, &all, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/impl")
	if len(all.Findings) != 3 {
		t.Errorf("with the expansion there are 3 findings, got %d", len(all.Findings))
	}
}

func TestSummaryCountsUncertainties(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/uncertain")
	if rep.Summary.Findings != len(rep.Findings) || rep.Summary.OnFindings["reflection"] == 0 || rep.Summary.OnFindings["concurrency"] != 0 {
		t.Errorf("summary = %+v", rep.Summary)
	}
	if rep.Summary.Program.Total != len(rep.Uncertainties) {
		t.Errorf("total %d != %d", rep.Summary.Program.Total, len(rep.Uncertainties))
	}
}

func TestSummaryShowsDispatchCandidatesAndTopSymbols(t *testing.T) {
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/uncertain")
	if rep.Summary.DispatchCandidates["0"] == 0 {
		t.Errorf("the call without implementation is not counted: %+v", rep.Summary.DispatchCandidates)
	}
	if len(rep.Summary.TopSymbols["dynamic_dispatch_without_implementation"]) == 0 {
		t.Errorf("top symbols missing: %+v", rep.Summary.TopSymbols)
	}
}

func TestModelsCoverageRanksByFindings(t *testing.T) {
	t.Parallel()
	var cov report.Coverage
	rivusJSON(t, &cov, "models", "coverage", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/heap")
	if len(cov.Symbols) == 0 {
		t.Fatal("no symbols")
	}
	first := cov.Symbols[0]
	// a call that has no model and lies on a finding's path must come before the
	// calls that no finding depends on (the loop below); which symbol it is
	// depends on the rows of the model, so it is not named here.
	if first.Findings < 1 || first.Kind != "unmodeled_library_call" {
		t.Errorf("first = %+v", first)
	}
	if first.AttributableTo != "rivus" || first.Stub == "" {
		t.Errorf("first = %+v", first)
	}
	for i := 1; i < len(cov.Symbols); i++ {
		a, b := cov.Symbols[i-1], cov.Symbols[i]
		if a.Findings < b.Findings || a.Findings == b.Findings && a.Calls < b.Calls {
			t.Errorf("not sorted: %+v before %+v", a, b)
		}
	}
}

func TestModelsCoverageYAMLIsAValidModelFile(t *testing.T) {
	t.Parallel()
	out := rivus(t, "models", "coverage", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-yaml", "-top", "5", "./cases/heap")
	// beside what rivus ships, which an entry that extends needs
	if _, err := builtin.Layer([]modelfile.File{{Name: "generated.yaml", Data: out}}, modelfile.Options{}); err != nil {
		t.Fatalf("the generated stub must load as a model file: %v\n%s", err, out)
	}
	if n := strings.Count(string(out), "\n  - "); n == 0 || n > 5 {
		t.Errorf("entries = %d\n%s", n, out)
	}
	if !strings.Contains(string(out), "TODO") {
		t.Error("the placeholders must be marked")
	}
}

func TestModelsCoverageFromAnIndex(t *testing.T) {
	t.Parallel()
	idx := filepath.Join(t.TempDir(), "index.db")
	rivus(t, "index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", idx, "./cases/heap")
	var cov report.Coverage
	if err := json.Unmarshal(rivus(t, "models", "coverage", "-db", idx), &cov); err != nil {
		t.Fatal(err)
	}
	if len(cov.Symbols) == 0 || cov.Total == 0 {
		t.Errorf("empty coverage from the index: %+v", cov)
	}
}

// "rivus sites" lists what "rivus analyze -sites" lists: both expand the
// rules that name an interface method (match: implementations), so the
// implementations are sites in both.
func TestSitesCommandAgreesWithAnalyze(t *testing.T) {
	t.Parallel()
	ids := func(sites []struct {
		ID string `json:"id"`
	}) map[string]bool {
		m := map[string]bool{}
		for _, s := range sites {
			m[s.ID] = true
		}
		return m
	}
	type list struct {
		Sites []struct {
			ID string `json:"id"`
		} `json:"sites"`
	}
	var a, b list
	if err := json.Unmarshal(rivus(t, "sites", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/..."), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rivus(t, "analyze", "-sites", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/..."), &b); err != nil {
		t.Fatal(err)
	}
	sa, sb := ids(a.Sites), ids(b.Sites)
	for id := range sb {
		if !sa[id] {
			t.Errorf("site %s is in analyze -sites, not in sites", id)
		}
	}
	for id := range sa {
		if !sb[id] {
			t.Errorf("site %s is in sites, not in analyze -sites", id)
		}
	}
	if len(sa) < 100 {
		t.Errorf("only %d sites: the comparison says nothing", len(sa))
	}
}

// A bookmark of code that is gone is not_found, also when the index was made
// from an IR stream (-ir), which has no Go packages to list. The packages
// analysed are then the units the functions of the stream belong to.
func TestResolveFromAnIRIndexTellsGoneFromNotAnalysed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	irFile := filepath.Join(dir, "g.jsonl")
	if err := os.WriteFile(irFile, rivus(t, "debug", "extract", "-texts", "./cases/grpcsrv"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := filepath.Join(dir, "idx.db")
	rivus(t, "index", "-flow", "-ir", irFile, "-db", idx)
	bm := func(fn string) string {
		p := filepath.Join(dir, "bm.json")
		doc := `[{"id":"s2:0000","func":"` + fn + `","symbol":"x","fingerprint":{"content@2":"00","structural@2":"00"}}]`
		if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	reason := func(fn string) string {
		var out struct {
			Results []struct {
				Reason string `json:"reason"`
			} `json:"results"`
		}
		if err := json.Unmarshal(rivus(t, "resolve", "-db", idx, "-bookmarks", bm(fn)), &out); err != nil || len(out.Results) != 1 {
			t.Fatalf("%v %+v", err, out)
		}
		return out.Results[0].Reason
	}
	if r := reason("example.com/cases/cases/grpcsrv.Removed"); r != report.ReasonNotFound {
		t.Errorf("a function gone from an analysed package: %q", r)
	}
	if r := reason("example.com/cases/cases/neverloaded.F"); r != report.ReasonNotAnalysed {
		t.Errorf("a package that is not in the stream: %q", r)
	}
}

// The IR of -ir is not the code of the directory the command runs in, so
// without an explicit -C the output names no revision; with -C it does.
func TestIRInputHasNoTargetUnlessDirIsGiven(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	irFile := filepath.Join(dir, "g.jsonl")
	if err := os.WriteFile(irFile, rivus(t, "debug", "extract", "-texts", "./cases/grpcsrv"), 0o644); err != nil {
		t.Fatal(err)
	}
	hasTarget := func(args ...string) bool {
		var out struct {
			Target *struct {
				Revision string `json:"revision"`
			} `json:"target"`
		}
		if err := json.Unmarshal(rivus(t, args...), &out); err != nil {
			t.Fatal(err)
		}
		return out.Target != nil
	}
	if !hasTarget("sites", "-C", ".") {
		t.Skip("the test data is not in a git working tree")
	}
	for _, cmd := range []string{"sites", "analyze"} {
		if hasTarget(cmd, "-ir", irFile) {
			t.Errorf("%s -ir: a target is recorded from the current directory", cmd)
		}
		if !hasTarget(cmd, "-ir", irFile, "-C", ".") {
			t.Errorf("%s -ir -C .: the target the user asked for is missing", cmd)
		}
	}
}

// rivusFails runs the command and returns its stderr; it must exit non-zero.
func rivusFails(t *testing.T, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Stdin = noInput()
	cmd.Dir = testutil.Testdata()
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		t.Fatalf("rivus %v must fail", args)
	}
	return stderr.String()
}

// Flags that are wrong or do not go together are an error, before the analysis
// starts.
func TestFlagValidation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	idx := filepath.Join(dir, "idx.db")
	rivus(t, "index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", idx, "./cases/hello")

	cases := []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"role", nil, []string{"sites", "-role", "sinks", "./cases/hello"}, "role"},
		{"sites and summary", nil, []string{"analyze", "-sites", "-detail", "summary", "./cases/hello"}, "sites"},
		{"detail", nil, []string{"analyze", "-detail", "bogus", "./cases/hello"}, "detail"},
		{"query detail", nil, []string{"query", "-sink", "x", "-detail", "bogus", "./cases/hello"}, "detail"},
		{"query without question", nil, []string{"query", "./cases/hello"}, "exactly one"},
		{"index and packages", nil, []string{"query", "-db", idx, "-sink", "x", "./cases/hello"}, "-db"},
		{"index and analysis flag", nil, []string{"query", "-db", idx, "-sink", "x", "-tests"}, "-db"},
		{"blank extractor flag", nil, []string{"analyze", "-lang", "dart", "-dart-extractor", " ", "./cases/hello"}, "extractor"},
		{"blank extractor env", []string{"RIVUS_DART_EXTRACTOR= "}, []string{"analyze", "-lang", "dart", "./cases/hello"}, "extractor"},
	}
	for _, c := range cases {
		got := rivusFails(t, c.env, c.args...)
		if strings.Contains(got, "panic") || !strings.Contains(got, c.want) {
			t.Errorf("%s: stderr = %q, want an error naming %q", c.name, got, c.want)
		}
	}
}

// A query on an index about a symbol that the index holds no site of says so:
// it is not the same as "nothing reaches it".
func TestIndexQueryAboutUnknownSymbolSaysSo(t *testing.T) {
	t.Parallel()
	idx := filepath.Join(t.TempDir(), "idx.db")
	rivus(t, "index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", idx, "./cases/hello")
	var res report.QueryResult
	rivusJSON(t, &res, "query", "-db", idx, "-sink", "fmt.Sprintf")
	if len(res.Matched) != 0 || len(res.Notes) == 0 {
		t.Errorf("matched %d, notes %v", len(res.Matched), res.Notes)
	}
}
