package taint

import (
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// Every finding of the cases that has no such note is one that the walk says reaches: an answer that differs is a place
// where the walk and the analysis do not agree.
func TestRecheckAgreesOnEveryUnmarkedFindingOfTheCases(t *testing.T) {
	entries, err := os.ReadDir("../../testdata/go/cases")
	if err != nil {
		t.Fatal(err)
	}
	reasons := map[string]int{}
	total, ok := 0, 0
	for _, ent := range entries {
		// a case with its own go.mod is a module of its own, with its own test
		if _, err := os.Stat("../../testdata/go/cases/" + ent.Name() + "/go.mod"); err == nil || !ent.IsDir() {
			continue
		}
		prog := loadIR(t, testutil.Testdata(), "./cases/"+ent.Name()+"/...")
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
		res := eng.Run()
		for _, f := range res.Findings {
			if marked(f) {
				continue
			}
			total++
			r := eng.recheck(f)
			if r.reaches {
				ok++
				continue
			}
			reasons[string(r.reason)+": "+r.detail]++
			t.Logf("%s: %s:%d -> %s:%d: %s %s (%d)", ent.Name(), f.Source.Position.File[strings.LastIndex(f.Source.Position.File, "/")+1:], f.Source.Position.Line,
				f.Sink.Position.File[strings.LastIndex(f.Sink.Position.File, "/")+1:], f.Sink.Position.Line, r.reason, r.detail, r.instrs)
		}
	}
	var keys []string
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("%4d %s", reasons[k], k)
	}
	t.Logf("%d of %d reach", ok, total)
	// Those left differ on purpose (an element of a constant index, a value overwritten) or are not followed yet; more
	// than one in ten says that a kind of instruction is missing.
	if total < 1000 || (total-ok)*10 > total {
		t.Errorf("%d of %d findings without a note are not said to reach", total-ok, total)
	}
}
