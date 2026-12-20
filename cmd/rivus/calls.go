package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/graphq"
)

// graphCallsCmd is "rivus graph calls".
type graphCallsCmd struct {
	o     analyzeOpts
	graph *string
	deps  *bool
}

func graphCallsFlags(fs *flag.FlagSet) *graphCallsCmd {
	c := &graphCallsCmd{}
	c.o.register(fs)
	c.graph = fs.String("graph", "", "the graph file (default: the cache of -C)")
	c.deps = fs.Bool("include-deps", false, "also list the calls inside the functions of the dependencies")
	sidesOf(fs).header = "usage: rivus graph calls [-graph <file> | -C <dir>] [--include-deps]\n\n" + callsUsage + "\nflags:\n"
	usual(fs, "graph", "include-deps")
	kind(fs, "file", "graph")
	return c
}

// callsUsage is what "rivus graph calls" prints of itself, and what "rivus graph" repeats.
const callsUsage = `Every call edge of the graph, one JSON line each, in a fixed order (by the file, line and column of the
call, then the caller, then the callee): the same call graph that "rivus analyze" walks. A call that may reach
several functions (through an interface or a function value) has one line for each candidate. A call that
reaches none has one line with "unresolved" (and no "callee"); a builtin has "kind": "builtin" and no callee.
"kind" is how the call is written in the source, in every language: "static" (a function or a method named in the call),
"interface" (a method called on a receiver: through an interface, or a virtual or instance member), "value" (a function
value) or "builtin". A line with "implicit": true is a callee that the call does not write: the function without a body that the
call names (of the standard library) calls it in its own code, on what it is given (the String method that fmt.Println calls, the
function that sort.Slice calls). When that function may call more than the lines name (a function value or a type that is not
known: a parameter), one more line follows the call, with "unresolved": "implicit_callee_unknown" and no "callee" (and, with "rivus index -taint", a line with "context": true for each function that "rivus analyze" followed the call of a function value to when a caller passed it, that the call's own candidates do not have: the call may reach it, in that context, not for every caller; the same line is the callback that the add of a StreamController made with sync: true calls, which "rivus analyze" found by following the controller. Stream.listen has no line for its callback: it registers it and does not call it, so the callback is a reference there (a "ref" edge: "rivus graph callees --refs"). A graph without the flow layer says the add of a StreamController was not followed: it has the "implicit_callee_unknown" line). A call of a function value that no function is known for has that line too (rivus did not follow it: it is not "no_candidates", which says it was followed and has no function). So has a Dart loop over an Iterable (for-in) or a Stream (await for) that no sync* or async* function was found for. A graph written without the taint analysis has no flow layer ("rivus graph info" lists the layers) and does not follow the function values held in fields, lists and variables (Dart): "rivus index -taint" or "rivus analyze -graph" writes one that does. "kind" does not say how far rivus resolved the call: that is "candidates" and "callee", so a call through
an interface that has one implementation is still "interface" (with "candidates": 1), in Go and in Dart.
Positions are file:line:col, the line and the column counted from 1, the file relative to the analysed directory.
A call with no place in the source (a call that the builder adds) has no "site".
`

func runGraphCalls(args []string) error {
	fs := flag.NewFlagSet("graph calls", flag.ExitOnError)
	c := graphCallsFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	if fs.NArg() > 0 {
		return fmt.Errorf("graph calls takes no argument (got %q)", fs.Arg(0))
	}
	if *c.graph == "" && !c.o.dirSet {
		return fmt.Errorf("graph calls needs -graph <file>, or -C <dir> to find the file in the cache")
	}
	path, err := graphFile(*c.graph, &c.o)
	if err != nil {
		return err
	}
	db, err := graphdb.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	out := bufio.NewWriter(os.Stdout)
	if _, err := graphq.Calls(db, out, *c.deps); err != nil {
		return err
	}
	return out.Flush()
}
