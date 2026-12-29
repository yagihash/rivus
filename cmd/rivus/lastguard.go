package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/taint"
)

// guardRun puts the run of a command that analyses under the last guard (internal/lastguard) when it has a limit, and
// returns the function that ends the watch, after the output is written.
func (o *analyzeOpts) guardRun() func() {
	// a value of -stop-memory that does not parse is the error of the analysis itself
	bytes, _ := parseStopMemory(o.stopMemory)
	// the tests shorten the allowances: one duration for both
	short, _ := time.ParseDuration(os.Getenv(guardGraceEnv))
	return lastguard.Arm(lastguard.Config{
		Timeout: o.timeout, Memory: bytes > 0, Code: exitIncomplete, Stderr: terminalStderr(),
		Outside: short, Grace: short,
	})
}

const (
	// guardGraceEnv replaces the allowances of the last guard (tests; no flag)
	guardGraceEnv = "RIVUS_INTERNAL_GUARD_GRACE"
	// guardHangEnv is "<stage>=<how>": at that stage the run stops moving for good and looks at no limit, as a step with a
	// fault would (tests; no flag). how is sleep, spin (one CPU is kept busy) or child (a process that does not end is
	// waited for). With -stop-memory the limit counts as reached there. It does nothing in a run with no limit.
	guardHangEnv = "RIVUS_INTERNAL_HANG_AT"
)

// guardStage tells the last guard that the run is at the stage name. A function, not a method of common (memwait.go says
// why).
func guardStage(stop *memoryStop, name string) {
	if !lastguard.Stage(name) {
		return
	}
	stage, how, ok := strings.Cut(os.Getenv(guardHangEnv), "=")
	if !ok || stage != name {
		return
	}
	if stop != nil {
		stop.check(stop.Bytes)
	}
	switch how {
	case "spin":
		for n := 0; ; n++ {
			if n < 0 {
				n = 0
			}
		}
	case "child":
		// a session of its own, with a process below it, as a build under the sandbox has
		cmd := exec.Command("sh", "-c", `sleep 600 & echo "rivus: test child $$ $!" >&2; wait`)
		ownSession(cmd)
		cmd.Stderr = os.Stderr
		_ = cmd.Run()
	default:
		time.Sleep(time.Hour)
	}
}

// guardFindings has the building of the findings, which the engine does at the end of its run, said as a stage of its own.
func guardFindings(opts *taint.Options, stop *memoryStop) {
	opts.BeforeFindings = func() { guardStage(stop, "analyze: findings") }
}

// guardGraphFile has the guard remove the temporary file of the graph at path (graphdb.Write makes it beside the file),
// and the journal that SQLite keeps beside that one, when it ends the run. Only these names: the temporary file of
// another run that is at work can start with the same characters.
func guardGraphFile(path string) (release func()) {
	tmp := path + ".tmp-" + strconv.Itoa(os.Getpid())
	file, journal := lastguard.RemoveOnEnd(tmp), lastguard.RemoveOnEnd(tmp+"-journal")
	return func() {
		file()
		journal()
	}
}
