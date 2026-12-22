package taint

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/testutil"
)

// A run that reached both -stop-memory and -timeout says that the memory stopped it, and only that.
func TestBothLimitsReachedSaysMemory(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	o := DefaultOptions()
	o.Timeout = time.Nanosecond
	o.MemoryStop = &atomic.Bool{}
	o.MemoryStop.Store(true)
	stats := prog.engine(prog.sites(rules), rules, o).Run().Stats
	if !stats.MemoryStopped || stats.TimedOut {
		t.Errorf("memory_stopped = %v, timed_out = %v, want the memory only", stats.MemoryStopped, stats.TimedOut)
	}
}
