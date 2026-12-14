package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The measurements that read the ground truth with the analysis in the middle (axes here) run the analyses of Go by batches: the rows are those of the
// run of a rivus for each fixture, and the fixtures are shared between a few batches, not one run each.
func TestAxesBatchedRowsAreTheRowsOfOneRunEach(t *testing.T) {
	bench := t.TempDir()
	for _, n := range []string{"a--x", "a--y", "a--z"} {
		for _, d := range []string{filepath.Join("axes", "go", "truth"), filepath.Join("axes", "go", "fixtures", n)} {
			if err := os.MkdirAll(filepath.Join(bench, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		row := fmt.Sprintf(`{"fixture":%q,"flow":true,"func":"flow_plain","id":"int--flow","implicit":false,"sink":"fixture.go:8:2","source":"fixture.go:7:7","type":"int","axis":"a","variant":%q,"pair":"a--int"}`+"\n", n, n[3:])
		if err := os.WriteFile(filepath.Join(bench, "axes", "go", "truth", n+".flow.jsonl"), []byte(row), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bench, "axes", "go", "fixtures", n, "fixture.go"), []byte(fixtureSrc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := `{"findings":[` + finding(7, 13, 8, 6) + `],"uncertainties":[]}`
	calls := filepath.Join(t.TempDir(), "calls")
	// one script for both: a batch writes the canned result for each job it reads; a run alone prints it. Every run is noted in calls.
	fake := filepath.Join(t.TempDir(), "rivus")
	script := "#!/bin/sh\necho \"$1 $2\" >> " + calls + "\n" +
		"if [ \"$1 $2\" != 'analyze -batch' ]; then cat <<'EOF'\n" + out + "\nEOF\nexit 0; fi\n" +
		"n=0; printf '['\n" +
		"for o in $(grep -o '\"output\":\"[^\"]*\"' \"$3\" | sed 's/\"output\":\"//; s/\"$//'); do\n" +
		"  cat > \"$o\" <<'EOF'\n" + out + "\nEOF\n" +
		"  [ $n -gt 0 ] && printf ','; n=$((n+1)); printf '{\"output\":\"%s\",\"exit\":0}' \"$o\"\n" +
		"done\nprintf ']'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(batch bool, workers int) ([]axesResult, []string) {
		t.Helper()
		defer func(was bool) { useBatch = was }(useBatch)
		useBatch = batch
		_ = os.Remove(calls)
		res, err := runAxes("go", fake, bench, workers)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(calls)
		return res, strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	alone, aloneCalls := run(false, 2)
	if len(alone) != 1 || len(alone[0].Rows) != 3 || len(aloneCalls) != 3 {
		t.Fatalf("without batches: %d results, %d calls: %v", len(alone), len(aloneCalls), aloneCalls)
	}
	batched, batchedCalls := run(true, 2)
	if !reflect.DeepEqual(alone, batched) {
		t.Errorf("the rows with batches differ:\n%+v\n%+v", batched, alone)
	}
	// 3 fixtures and 2 workers: two runs of rivus, one for each bundle, and both are batches
	if n := strings.Count(strings.Join(batchedCalls, "\n"), "analyze -batch"); n != 2 || len(batchedCalls) != 2 {
		t.Errorf("%d batches, want 2 (%v)", n, batchedCalls)
	}
}
