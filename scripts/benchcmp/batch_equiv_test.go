package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The measurements that read the ground truth with the analysis in the middle run the analyses of Go by batches: the rows are those of a run of rivus for each
// unit, and nothing that a batch can load is left to run alone. These tests do that for the combos (the arguments direction, a paired direction and the other module), the programs
// (with calls) and the standard library, with a fake rivus (axes: prefetch_test.go).

// batchFake is a rivus that answers a batch with the canned result for each job, and a run alone with the same. Each run is noted in the file calls.
func batchFake(t *testing.T) (fake, calls string) {
	t.Helper()
	out := `{"findings":[],"uncertainties":[]}`
	calls = filepath.Join(t.TempDir(), "calls")
	fake = filepath.Join(t.TempDir(), "rivus")
	script := "#!/bin/sh\necho \"$1 $2\" >> " + calls + "\n" +
		"if [ \"$1\" = graph ]; then exit 0; fi\n" +
		"if [ \"$1 $2\" != 'analyze -batch' ]; then cat <<'EOF'\n" + out + "\nEOF\nexit 0; fi\n" +
		"n=0; printf '['\n" +
		"for o in $(grep -o '\"output\":\"[^\"]*\"' \"$3\" | sed 's/\"output\":\"//; s/\"$//'); do\n" +
		"  cat > \"$o\" <<'EOF'\n" + out + "\nEOF\n" +
		"  [ $n -gt 0 ] && printf ','; n=$((n+1)); printf '{\"output\":\"%s\",\"exit\":0}' \"$o\"\n" +
		"done\nprintf ']'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return fake, calls
}

// batchedAndAlone runs the measurement without batches and with them, and says that the results are the same, that the batched run made wantBatches batches
// and wantUnbatched runs alone (the analyses that are not batched), and that every analysis that the batches made was used (nothing was left over).
func batchedAndAlone[R any](t *testing.T, run func(rivus string) (R, error), wantAlone, wantBatches, wantUnbatched int) {
	t.Helper()
	fake, calls := batchFake(t)
	var log bytes.Buffer
	defer func(w io.Writer, was bool) { prefetchLog, useBatch = w, was }(prefetchLog, useBatch)
	prefetchLog = &log
	read := func() []string {
		b, _ := os.ReadFile(calls)
		_ = os.Remove(calls)
		var out []string
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if l != "" && !strings.HasPrefix(l, "graph") {
				out = append(out, l)
			}
		}
		return out
	}
	useBatch = false
	alone, err := run(fake)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.ValueOf(alone).Len() == 0 {
		t.Fatal("no results: the measurement ran nothing")
	}
	if got := read(); len(got) != wantAlone {
		t.Fatalf("without batches: %d runs of rivus, want %d: %v", len(got), wantAlone, got)
	}
	useBatch = true
	batched, err := run(fake)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(alone, batched) {
		t.Errorf("the results with batches differ:\n%+v\n%+v", batched, alone)
	}
	got := read()
	batches := 0
	for _, g := range got {
		if g == "analyze -batch" {
			batches++
		}
	}
	if unbatched := len(got) - batches; batches != wantBatches || unbatched != wantUnbatched {
		t.Errorf("with batches: %d batches and %d runs alone, want %d and %d: %v", batches, unbatched, wantBatches, wantUnbatched, got)
	}
	if log.Len() != 0 {
		t.Errorf("analyses of the batches were left over: %s", log.String())
	}
}

func TestCombosBatchedRowsAreTheRowsOfOneRunEach(t *testing.T) {
	bench := t.TempDir()
	tag := func(fixture, ctx, dir string) string {
		return fmt.Sprintf(`{"fixture":%q,"id":"i","func":"flow_a__pkg","flow":true,"type":"int","source":"fixture.go:9:7","sink":"fixture.go:10:2","ctx":%q,"combo":"go-%s@%s","dir":%q}`+"\n", fixture, ctx, fixture, ctx, dir)
	}
	callTruth := func(fixture, ctx, dir string) string {
		return fmt.Sprintf(`{"callee":"fixture.go:5:6 first","fixture":%q,"implicit":false,"site":"fixture.go:26:2","ctx":%q,"combo":"go-%s@%s","dir":%q}`+"\n", fixture, ctx, fixture, ctx, dir)
	}
	files := map[string]string{
		// the arguments direction: one analysis
		"combos/go/truth/a.flow.jsonl":  tag("a", "pkg", "arg"),
		"combos/go/truth/a.calls.jsonl": callTruth("a", "pkg", "arg"),
		// a paired direction: one analysis for each direction of the fixture
		"combos/go/async/truth/b.flow.jsonl":  tag("b", "go", "arg") + tag("b", "go", "ret"),
		"combos/go/async/truth/b.calls.jsonl": callTruth("b", "go", "arg") + callTruth("b", "go", "ret"),
		// the other module: one analysis for each context
		"combos/go/xmod/truth/c.flow.jsonl":  tag("c", "xmod", "arg") + tag("c", "xwork", "arg"),
		"combos/go/xmod/truth/c.calls.jsonl": callTruth("c", "xmod", "arg") + callTruth("c", "xwork", "arg"),
	}
	for _, d := range []string{"combos/go/fixtures/a", "combos/go/async/fixtures/b", "combos/go/async/fixtures/b--ret"} {
		files[d+"/fixture.go"] = fixtureSrc
	}
	for _, d := range []string{"c", "c@xwork"} {
		files["combos/go/xmod/fixtures/"+d+"/app/fixture.go"] = fixtureSrc
		files["combos/go/xmod/fixtures/"+d+"/lib/carrier/carrier.go"] = "package carrier\n"
	}
	writeFiles(t, bench, files)
	for _, calls := range []bool{false, true} {
		t.Run(fmt.Sprintf("calls=%v", calls), func(t *testing.T) {
			// 5 analyses: a, b and b--ret in 2 batches (2 workers); c and c@xwork are modules of their own, which a batch cannot load, and run alone
			batchedAndAlone(t, func(rivus string) ([]comboResult, error) {
				return runCombos("go", rivus, bench, 2, calls)
			}, 5, 2, 2)
			// the other module alone plans nothing: no batch is run at all
			batchedAndAlone(t, func(rivus string) ([]comboResult, error) {
				return runCombos("go", rivus, bench, 2, calls, dirXmod)
			}, 2, 0, 2)
		})
	}
}

func TestProgramsBatchedRowsAreTheRowsOfOneRunEach(t *testing.T) {
	bench := t.TempDir()
	files := map[string]string{}
	for _, n := range []string{"p", "q", "r"} {
		files["programs/go/truth/"+n+".flow.jsonl"] = fmt.Sprintf(`{"fixture":%q,"id":"s--a--b","func":"flow_plain","flow":true,"type":"int","source":"fixture.go:7:7","sink":"fixture.go:8:2","prog":%q,"source_id":"a","sink_id":"b"}`+"\n", n, n)
		files["programs/go/truth/"+n+".calls.jsonl"] = fmt.Sprintf(`{"callee":"fixture.go:5:6 first","fixture":%q,"implicit":false,"site":"fixture.go:26:2"}`+"\n", n)
		files["programs/go/"+n+"/fixture.go"] = fixtureSrc
	}
	files["programs/go/_meta.json"] = `{"programs":{"p":{},"q":{},"r":{"role":"holdout"}}}`
	writeFiles(t, bench, files)
	batchedAndAlone(t, func(rivus string) ([]progResult, error) {
		return runPrograms("go", rivus, bench, 2, true)
	}, 3, 2, 0)
}

func TestStdBatchedRowsAreTheRowsOfOneRunEach(t *testing.T) {
	bench := t.TempDir()
	files := map[string]string{}
	for _, n := range []string{"strings", "errors", "bytes"} {
		files["stdlib/go/truth/"+n+".flow.jsonl"] = fmt.Sprintf(`{"fixture":%q,"id":"i","func":"flow_plain","flow":true,"type":"int","source":"fixture.go:7:7","sink":"fixture.go:8:2","std_kind":%q,"carry":"whole","std_func":"f"}`+"\n", n, n)
		files["stdlib/go/"+n+"/fixture.go"] = fixtureSrc
	}
	writeFiles(t, bench, files)
	batchedAndAlone(t, func(rivus string) ([]stdResult, error) {
		return runStd("go", rivus, bench, 2)
	}, 3, 2, 0)
}

// A batch whose answer cannot be trusted (not one entry for each job, an entry for another output) or that says a job failed (exit 1, with its error) is an error
// of the measurement, not a row.
func TestRunBenchBatchBadAnswers(t *testing.T) {
	bench := t.TempDir()
	writeFiles(t, bench, map[string]string{
		"truth/go/b--v.flow.jsonl":    truthSrc,
		"fixtures/go/b--v/fixture.go": fixtureSrc,
	})
	cases := []struct{ name, stdout, want string }{
		{"too few entries", `[]`, "not one entry for each of the 1 jobs"},
		{"not JSON", `nope`, "not one entry for each"},
		{"another output", `[{"output":"/elsewhere.json","exit":0}]`, "answered for"},
		{"a job that failed", `[{"output":"@OUT@","exit":1,"error":"load packages: boom"}]`, "boom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := filepath.Join(t.TempDir(), "rivus")
			// the answer names the output of the first job, which the fake reads from the batch file
			script := "#!/bin/sh\no=$(grep -o '\"output\":\"[^\"]*\"' \"$3\" | head -1 | sed 's/\"output\":\"//; s/\"$//')\n" +
				"cat <<EOF | sed \"s|@OUT@|$o|\"\n" + c.stdout + "\nEOF\n"
			if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := runBench(goLang(), fake, bench, 1); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one with %q", err, c.want)
			}
		})
	}
}

// An analysis that the batches made and the measurement did not ask for is said once, and forgotten: the answer is the same, so it is no error.
func TestLogUnusedPrefetch(t *testing.T) {
	var log bytes.Buffer
	defer func(w io.Writer) { prefetchLog = w }(prefetchLog)
	prefetchLog = &log
	units.mu.Lock()
	units.done = map[string]unitOut{"a": {}, "b": {}}
	units.mu.Unlock()
	logUnusedPrefetch("go combos")
	if !strings.Contains(log.String(), "go combos: 2 analyses") {
		t.Errorf("log = %q", log.String())
	}
	log.Reset()
	logUnusedPrefetch("go combos")
	if log.Len() != 0 {
		t.Errorf("said again: %q", log.String())
	}
}
