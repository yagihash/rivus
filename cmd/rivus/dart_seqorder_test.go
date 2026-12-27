package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// The note of the order of a collection (container_element_imprecision) on a flow through a `for`, an `await for` and a `yield` of
// Dart is dropped where the collection has one element for sure (internal/taint/seqdart.go), and stays where it has not or where
// that cannot be said: testdata/dart/cases/seqorder, a function that ends in N has the finding without the note, one that ends in U
// has it, with a position that is not 0:0. A note that is dropped had its mark (the index_store of a `yield`, the return of a
// generator, the iter.next of a `for`): the N cases show that, the U cases the position. Both without and with -numeric-taint.
func TestDartSeqOrderNotes(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "seqorder"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(t.TempDir(), "seqorder.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml")}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			noted := false
			for _, u := range f.Uncertainties {
				noted = noted || u.Kind == taint.KindContainerImprecision
				// a note of the order has a place: the index_store of a `yield`, the return of a generator and the iter.next of a
				// `for` carry the position of the loop or of the body, not 0:0
				if u.Kind == taint.KindContainerImprecision && (u.Position.File == "" || u.Position.Line == 0) {
					t.Errorf("%v: %s: the note of the order has no position (%+v)", flags, name, u.Position)
				}
			}
			switch {
			case strings.HasSuffix(name, "N") && noted:
				t.Errorf("%v: %s: a note of the order on a flow that does not depend on it", flags, name)
			case strings.HasSuffix(name, "U") && !noted:
				t.Errorf("%v: %s: no note of the order on a flow that depends on it", flags, name)
			}
		}
		for _, n := range []string{"yieldOnceN", "awaitForOnceN", "listOneN", "listVarOneN", "yieldTwiceU", "yieldLoopU", "yieldStarN", "yieldAndStarU", "yieldStarLoopU", "yieldStarRecursiveU", "yieldStarUnknownU",
			"awaitForTwiceU", "listTwoU", "listAddU", "listPassedU", "listWrittenInLoopU",
			"streamFromListOneN", "streamFromListVarOneN", "streamFromListTwoU", "streamFromListAddU", "readStreamPassedU", "streamPassedAndReadU", "streamFromGeneratorOneN"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
	}
}
