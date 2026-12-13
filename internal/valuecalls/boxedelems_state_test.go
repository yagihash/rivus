package valuecalls

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A walk that does not come to an end is taken back, and the way that is tried instead (the field read by its name) has to meet
// the stores again: what the first walk had visited goes back too, or the second walk skips the stores that the first one
// followed and the call is narrowed to the callees of the other stores only.
func TestRestoreTakesBackWhatTheWalkVisited(t *testing.T) {
	tr := &trace{found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, via: map[ir.FuncID]int{}}
	before := narrowSeen{seenKey: seenKey{fn: &ir.Func{ID: "before"}}}
	tr.seen[before] = true
	snap := tr.snapshot()

	during := narrowSeen{seenKey: seenKey{fn: &ir.Func{ID: "during"}}}
	tr.seen[during] = true
	tr.found["click"] = true
	tr.stop(notUnknown)
	tr.restore(snap)

	if tr.fail != "" || len(tr.found) != 0 {
		t.Errorf("fail %q, found %v: want a walk that has found nothing and not failed", tr.fail, tr.found)
	}
	if !tr.seen[before] || tr.seen[during] {
		t.Errorf("seen after the restore = %v: want only what was visited before the walk", tr.seen)
	}
}
