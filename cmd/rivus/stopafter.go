package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// stopAfterFuncsOf makes a run that has a limit reach it after l.stopAfter analyses of functions, so that a test chooses where
// the analysis stops: -stop-memory when it was given, else -timeout. It does nothing without one of the two.
func (l internalLimits) stopAfterFuncsOf(opts *taint.Options, stop *memoryStop) {
	if l.stopAfter <= 0 || stop == nil && opts.Timeout <= 0 {
		return
	}
	var done atomic.Int64
	up := &atomic.Bool{}
	opts.TimeUp = up
	opts.AfterFunc = func() {
		if done.Add(1) != int64(l.stopAfter) {
			return
		}
		if stop != nil {
			stop.check(stop.Bytes)
		} else {
			up.Store(true)
		}
	}
}

// functionsUnfinishedNote is the note on the standard error for the functions that the stop of the run left: the first ones.
func functionsUnfinishedNote(fu *report.FunctionsUnfinished) string {
	var b strings.Builder
	fmt.Fprintf(&b, "rivus: %d function(s) were not finished when the run stopped (%d of the project, %d of dependencies; %d never analyzed): summary.functions_unfinished\n", fu.Functions, fu.Project, fu.Dependencies, fu.NotAnalyzed)
	for i, f := range fu.Top {
		if i == 3 {
			break
		}
		fmt.Fprintf(&b, "rivus:   %s (package %s)\n", f.Func, f.Package)
	}
	return b.String()
}
