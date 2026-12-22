package main

import (
	"fmt"
	"io"

	"github.com/yagihash/rivus/internal/taint"
)

// hintShallowerDepth says on w that -k 1 may let an analysis finish that -timeout or -stop-memory stopped. A stop before
// the analysis is left out (the depth does not act there), and so is a run that already had a depth below 2. It only
// says so: the depth is not changed by itself, since that changes the findings.
func hintShallowerDepth(w io.Writer, st taint.Stats, k int) {
	stopped := st.TimedOut || st.RunTimeouts > 0 || st.MemoryStopped && st.MemoryStoppedStage == stageTaint
	if !stopped || k < 2 {
		return
	}
	fmt.Fprintln(w, "rivus: the analysis did not finish: -k 1 may let it finish, at the cost of precision (findings may be added or lost, and a certain finding may become uncertain)")
}
