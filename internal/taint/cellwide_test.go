package taint

import (
	"strings"
	"testing"
)

// A finding whose value went into a place that held too many parts of a parameter to keep them apart carries a
// depth_limit note on that hop; the same shape under the limit does not.
func TestWidenedCellCarriesNote(t *testing.T) {
	checkCase(t, "cellwide")
	res, _ := runCase(t, "cellwide")
	noted := map[bool]int{}
	for _, f := range res.Findings {
		over := strings.Contains(f.Sink.Func, "over")
		var has bool
		for _, u := range f.Uncertainties {
			if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "cell_widened:") {
				has = true
				if u.AttributableTo != AttributableRivus || u.Func == "" {
					t.Errorf("%s: the note is not complete: %+v", f.Sink.Func, u)
				}
			}
		}
		if has != over {
			t.Errorf("%s: cell_widened note = %v, want %v", f.Sink.Func, has, over)
		}
		if over && f.Confidence == ConfidenceClear {
			t.Errorf("%s: confidence = %s with a note", f.Sink.Func, f.Confidence)
		}
		if !over && f.Confidence != ConfidenceClear {
			t.Errorf("%s: confidence = %s, want %s", f.Sink.Func, f.Confidence, ConfidenceClear)
		}
		noted[over]++
	}
	if noted[true] != 1 || noted[false] != 1 {
		t.Errorf("findings over and under the limit = %d, %d, want 1 each", noted[true], noted[false])
	}
}
