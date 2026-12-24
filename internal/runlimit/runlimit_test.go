package runlimit

import (
	"testing"
	"time"
)

// A limit that is reached while a step goes on ends it at once; one that was reached before the step leaves it the grace.
func TestGate(t *testing.T) {
	t.Parallel()
	no := func() bool { return false }
	for _, c := range []struct {
		name           string
		before         bool
		byMemory       bool
		grace          time.Duration
		stopBefore     bool
		stopAfter      bool
		memoryOfAnswer bool
	}{
		{name: "nothing", grace: time.Hour},
		{name: "memory while it goes on", byMemory: true, grace: time.Hour, stopAfter: true, memoryOfAnswer: true},
		{name: "clock while it goes on", grace: time.Hour, stopAfter: true},
		{name: "reached before, within the grace", before: true, grace: time.Hour},
		{name: "reached before, the grace over", before: true, byMemory: true, grace: -time.Second, stopBefore: true, stopAfter: true, memoryOfAnswer: true},
	} {
		reached := c.before
		mem, clock := no, func() bool { return reached }
		if c.byMemory {
			mem, clock = clock, no
		}
		g := Gate(mem, clock, c.grace)
		if stop, _ := g(); stop != c.stopBefore {
			t.Errorf("%s: before the limit is looked at again, stop = %v", c.name, stop)
		}
		if c.name != "nothing" {
			reached = true
		}
		if stop, m := g(); stop != c.stopAfter || m != c.memoryOfAnswer {
			t.Errorf("%s: stop, byMemory = %v, %v, want %v, %v", c.name, stop, m, c.stopAfter, c.memoryOfAnswer)
		}
	}
}
