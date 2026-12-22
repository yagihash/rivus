package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// tracedCallsFile is the file this run writes what it followed to (empty: none), and what named it, for an error: the job of a batch, else the
// environment.
func tracedCallsFile() (path, from string) {
	if tracedCallsOverride != "" {
		return tracedCallsOverride, "traced_calls of the -batch job"
	}
	return os.Getenv("RIVUS_INTERNAL_TRACED_CALLS"), "RIVUS_INTERNAL_TRACED_CALLS"
}

// writeTracedCalls writes, one line each (caller, line:col of the call, the function the analysis followed there; tab
// separated, sorted), the functions that the analysis followed at the calls of function values. It is internal (no flag:
// RIVUS_INTERNAL_TRACED_CALLS names the file) and is read by the check that the call graph has what the analysis followed
// (internal/graphcheck). It reads, it changes nothing.
func writeTracedCalls(path string, graph *sg.Program, eng *taint.Engine) error {
	traced := eng.TracedCallees()
	var lines []string
	for _, fn := range graph.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for _, id := range traced[in] {
					lines = append(lines, fmt.Sprintf("%s\t%d:%d\t%s", fn.ID, in.Pos.Line, in.Pos.Col, id))
				}
			}
		}
	}
	sort.Strings(lines)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	w.WriteString(strings.Join(lines, "\n"))
	if len(lines) > 0 {
		w.WriteByte('\n')
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
