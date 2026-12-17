package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The notes of a range and of a channel operation say that they are about the order (seqmark.go), and where: the root of the
// container or the channel and the instruction. The note of a range has the position of the range statement (it was 0:0).
// Which marked notes are left out is seqdrop.go (seqnotes_test.go).
func TestSeqNotesAreMarked(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	marked := map[string]int{}
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, "seqorder.") {
			continue
		}
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		for _, u := range append(append([]*Uncertainty(nil), f.Uncertainties...), f.ReferenceNotes...) {
			if u.Kind != KindContainerImprecision && u.Kind != KindConcurrency {
				continue
			}
			if u.Position.Line == 0 {
				t.Errorf("%s: a %s note without a position", name, u.Kind)
			}
			if u.seq == nil {
				continue
			}
			marked[name]++
			if u.seq.in == nil || (u.seq.root.V == nil && len(u.seq.goChans) == 0) {
				t.Errorf("%s: a mark without an instruction or a root: %+v", name, u.seq)
			}
		}
	}
	for _, n := range []string{"RangeSliceU", "RangeOtherN", "ChanTwoU", "ChanAfterN"} {
		if marked[n] == 0 {
			t.Errorf("%s: no marked note", n)
		}
	}
}
