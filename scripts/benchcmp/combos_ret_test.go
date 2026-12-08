package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// combosRetJSON: Go measured in both directions (the return one has its own contexts, calls and extra), Dart with no ground truth in the return one.
const combosRetJSON = `{"rivus_flags":["-numeric-taint"],"languages":["go","go:ret"],"no_truth":["dart:ret"],
"flow":{"go":{"rows":2,"total":{},"contexts":{"call":{"rows":2,"classes":{"match":2}}}},
"go:ret":{"rows":4,"total":{},"contexts":{"call":{"rows":3,"classes":{"silent_miss":1,"match":2}},"pkg":{"rows":1,"classes":{"false_positive":1}}}}},
"calls":{"go":{"total":{"lines":1,"edge":1,"extra":0},"contexts":{"call":{"lines":1,"edge":1}}},
"go:ret":{"total":{"lines":3,"edge":2,"silent_miss":1,"extra":4},"contexts":{"call":{"lines":3,"edge":2,"silent_miss":1}}}},
"out_of_scope":{"go":0,"go:ret":0}}`

func TestComboKeys(t *testing.T) {
	if k := (comboResult{Lang: "go"}).Key(); k != "go" {
		t.Errorf("key of the argument direction: %q", k)
	}
	if k := (comboResult{Lang: "go", Dir: dirRet}).Key(); k != "go:ret" {
		t.Errorf("key of the return direction: %q", k)
	}
	if baseLang("go:ret") != "go" || keyDir("go:ret") != "ret" || keyDir("go") != "arg" {
		t.Error("baseLang or keyDir")
	}
}

// TestCountCombosRet: the return direction of a language is counted apart, with its own contexts, calls and extra; the TSV and the table name the direction.
func TestCountCombosRet(t *testing.T) {
	row := func(dir, ctx string, c Class) ComboRow {
		return ComboRow{Row: Row{Lang: "go", Truth: Truth{Fixture: "x"}, Class: c}, Ctx: ctx, Combo: "go-x@" + ctx, Dir: dir}
	}
	call := func(dir, ctx string, c CallClass) ComboCallRow {
		return ComboCallRow{CallRow: CallRow{Lang: "go", Fixture: "x", Class: c}, Ctx: ctx, Combo: "go-x@" + ctx, Dir: dir}
	}
	results := []comboResult{
		{Lang: "go", Rows: []ComboRow{row(dirArg, "call", Match)}, Calls: []ComboCallRow{call(dirArg, "call", CallEdgeFound)}},
		{Lang: "go", Dir: dirRet, Rows: []ComboRow{row(dirRet, "call", SilentMiss), row(dirRet, "call", Match)}, Calls: []ComboCallRow{call(dirRet, "call", CallSilentMiss)}},
		{Lang: "dart", Dir: dirRet, NoTruth: true},
	}
	j := countCombos(results, true)
	if len(j.Languages) != 2 || j.Languages[1] != "go:ret" || len(j.NoTruth) != 1 || j.NoTruth[0] != "dart:ret" {
		t.Fatalf("languages %v, no_truth %v", j.Languages, j.NoTruth)
	}
	if got := j.Flow["go:ret"].Contexts["call"]; got.Rows != 2 || got.Classes["silent_miss"] != 1 {
		t.Errorf("flow of go:ret/call: %+v", got)
	}
	if got := j.Flow["go"].Contexts["call"]; got.Rows != 1 || got.Classes["silent_miss"] != 0 {
		t.Errorf("the return rows leaked into the argument direction: %+v", got)
	}
	if got := j.Calls["go:ret"]; got.Total.Lines != 1 || got.Contexts["call"].SilentMiss != 1 {
		t.Errorf("calls of go:ret: %+v", got)
	}
	var tsv, calls, sum bytes.Buffer
	if err := WriteComboTSV(&tsv, results); err != nil {
		t.Fatal(err)
	}
	if err := WriteComboCallsTSV(&calls, results); err != nil {
		t.Fatal(err)
	}
	if err := WriteComboSummary(&sum, j); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tsv.String(), "go\tret\t") || !strings.Contains(tsv.String(), "go\targ\t") || !strings.Contains(calls.String(), "go\tret\t") {
		t.Errorf("the TSV does not name the direction:\n%s%s", tsv.String(), calls.String())
	}
	if !strings.Contains(sum.String(), "| go | ret | call | 2 |") || !strings.Contains(sum.String(), "dart(ret): この rivus-bench には組み合わせの正解が無い") {
		t.Errorf("the table:\n%s", sum.String())
	}
}

// TestCombosRatchetRet: the return direction has its own entry in the baseline ("go:ret", with its own extra), is checked with -langs go, and a worse
// count of it fails by its own key.
func TestCombosRatchetRet(t *testing.T) {
	dir := t.TempDir()
	counts := filepath.Join(dir, "combos.json")
	if err := os.WriteFile(counts, []byte(combosRetJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	baseline := filepath.Join(dir, "combos-baseline.json")
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := combosRatchetMain(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	if code, out := run("-counts", counts, "-baseline", baseline, "-update"); code != 0 {
		t.Fatalf("-update: %d %s", code, out)
	}
	written, err := os.ReadFile(baseline)
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadCombosBaseline(bytes.NewReader(written))
	if err != nil {
		t.Fatal(err)
	}
	if f["go:ret"].Extra != 4 || f["go"].Extra != 0 || f["go:ret"].Contexts["pkg"].Flow.FalsePositive != 1 || f["go:ret"].Contexts["call"].Calls.SilentMiss != 1 {
		t.Errorf("the baseline: %+v", f)
	}
	code, out := run("-counts", counts, "-baseline", baseline, "-langs", "go")
	if code != 0 || !strings.Contains(out, "go: 1 contexts") || !strings.Contains(out, "go:ret: 2 contexts, 4 flow rows, 3 calls lines") || !strings.Contains(out, "dart:ret: no ground truth") {
		t.Errorf("the same counts: %d %s", code, out)
	}
	// a worse baseline of the return direction only (match 2 -> 3) fails, and names the key
	worse := filepath.Join(dir, "worse.json")
	if err := os.WriteFile(worse, bytes.Replace(written, []byte(`"match": 2`), []byte(`"match": 3`), -1), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := run("-counts", counts, "-baseline", worse, "-langs", "go"); code == 0 || !strings.Contains(out, "go:ret/call flow") {
		t.Errorf("a different count of go:ret: %d %s", code, out)
	}
	// the return direction missing from the measurement (an older measurement) fails while the baseline has it
	older := filepath.Join(dir, "older.json")
	if err := os.WriteFile(older, []byte(combosJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := run("-counts", older, "-baseline", baseline, "-langs", "go"); code == 0 || !strings.Contains(out, "go:ret") {
		t.Errorf("no go:ret measured: %d %s", code, out)
	}
}

// TestComboLangDirRet: the return direction is read from combos/<lang>/return (rivus-bench v0.11.0 Go, v0.12.0 Dart); a language without a truth there
// has no ground truth in that direction, and Rust (G14-RUST, not yet) is refused when it has one, not run as the argument direction.
func TestComboLangDirRet(t *testing.T) {
	bench := t.TempDir()
	if _, ok, err := comboLangDir(registry["dart"], bench, t.TempDir(), dirRet); ok || err != nil {
		t.Errorf("Dart without combos/dart/return/truth: ok %v, err %v", ok, err)
	}
	writeFiles(t, bench, map[string]string{"combos/rust/return/truth/x.flow.jsonl": "{}\n"})
	if _, ok, err := comboLangDir(registry["rust"], bench, t.TempDir(), dirRet); ok || err == nil {
		t.Errorf("Rust with a return truth: ok %v, err %v (it must be refused)", ok, err)
	}
	if got := comboRoot(bench, "dart", dirRet); !strings.HasSuffix(got, filepath.Join("combos", "dart", "return")) {
		t.Errorf("comboRoot(dart, ret) = %s", got)
	}
}
