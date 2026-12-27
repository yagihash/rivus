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
		g := Gate(mem, clock, c.grace, time.Hour, nil)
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

// The line of -stop-memory reached during the grace of the clock leaves the short grace, and never lengthens what is left.
func TestGateMemoryLineInTheGraceOfTheClock(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name               string
		grace, memoryGrace time.Duration
		stop               bool
	}{
		{name: "the short grace over", grace: time.Hour, memoryGrace: -time.Second, stop: true},
		{name: "within the short grace", grace: time.Hour, memoryGrace: time.Hour},
		{name: "no longer than what is left", grace: -time.Second, memoryGrace: time.Hour, stop: true},
	} {
		line := false
		g := Gate(func() bool { return line }, func() bool { return true }, c.grace, c.memoryGrace, nil)
		line = true
		if stop, byMemory := g(); stop != c.stop || byMemory != c.stop {
			t.Errorf("%s: stop, byMemory = %v, %v, want %v, %v", c.name, stop, byMemory, c.stop, c.stop)
		}
	}
}

// The latest end that the line sets shortens a grace, never lengthens it, and counts only once the line was reached.
func TestGateLatestEndFromTheLine(t *testing.T) {
	t.Parallel()
	past := func() time.Time { return time.Now().Add(-time.Second) }
	later := func() time.Time { return time.Now().Add(time.Hour) }
	for _, c := range []struct {
		name          string
		before, after bool // the line is reached before the gate is made, or after
		grace         time.Duration
		by            func() time.Time
		stop          bool
	}{
		{name: "passed", before: true, grace: time.Hour, by: past, stop: true},
		{name: "not yet", before: true, grace: time.Hour, by: later},
		{name: "no longer than the grace", before: true, grace: -time.Second, by: later, stop: true},
		{name: "not known", before: true, grace: time.Hour, by: func() time.Time { return time.Time{} }},
		{name: "passed, in the grace of the clock", after: true, grace: time.Hour, by: past, stop: true},
		{name: "the clock alone", grace: time.Hour, by: past},
	} {
		line := c.before
		g := Gate(func() bool { return line }, func() bool { return true }, c.grace, time.Hour, c.by)
		line = line || c.after
		if stop, _ := g(); stop != c.stop {
			t.Errorf("%s: stop = %v, want %v", c.name, stop, c.stop)
		}
	}
}
