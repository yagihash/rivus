package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A whole of a parameter in a summary takes only the parts that it reads (testdata/go/cases/absorbreads).
func TestAbsorbKeepsWhatTheWholeDoesNotRead(t *testing.T) { checkCase(t, "absorbreads") }

func TestAbsorbKeepsTheCharacterPart(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/absorbchar/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	opts := DefaultOptions()
	opts.CharTaint = true
	res := prog.engine(prog.sites(rules), rules, opts).Run()
	got := map[string]bool{}
	for _, f := range res.Findings {
		got[pairKey(line{f.Source.Position.File, f.Source.Position.Line}, line{f.Sink.Position.File, f.Sink.Position.Line})] = true
	}
	want := readExpectations(t, "cases/absorbchar").pairs()
	if len(want) != 2 {
		t.Fatalf("want the two forms, got %d expectations", len(want))
	}
	for k := range want {
		if !got[k] {
			t.Errorf("missing finding: %s (%d findings)", k, len(got))
		}
	}
}
