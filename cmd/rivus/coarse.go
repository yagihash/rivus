package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

// coarseSettings are the flags of a coarse run: one that finds what is expensive and ends soon, at the price of the result.
// Every command that runs coarsely takes them from here. A flag that was given wins over its value here.
var coarseSettings = []struct {
	name, value string
	// used is the value the run has, given or from here
	used func(o *analyzeOpts) string
}{
	// the shallowest access paths: what joins is joined more, and the work of a function stays small
	{"k", "1", func(o *analyzeOpts) string { return strconv.Itoa(o.k) }},
	// one function cannot take the run: it is stopped, and listed as cut
	{"func-timeout", "5s", func(o *analyzeOpts) string { return o.funcTimeout.String() }},
	// the summaries are not followed to their fixed point: the first passes already show where the work is
	{"max-passes", "2", func(o *analyzeOpts) string { return strconv.Itoa(o.passes) }},
	// the run as a whole ends, with what it found so far
	{"timeout", "3m", func(o *analyzeOpts) string { return o.timeout.String() }},
	// few functions held at once, and a machine that is shared stays usable
	{"workers", "2", func(o *analyzeOpts) string { return strconv.Itoa(o.workers) }},
	// the run stops before the memory of the machine does
	{"stop-memory", "6GiB", func(o *analyzeOpts) string { return o.stopMemory }},
}

// coarseUsage says, in the -h of a command that runs coarsely, which defaults it has in place of the ones in the texts of the flags.
func coarseUsage() string {
	var b strings.Builder
	for _, s := range coarseSettings {
		fmt.Fprintf(&b, " -%s %s", s.name, s.value)
	}
	return "The defaults of these flags are not the ones their text says (a flag that is given wins):" + b.String() + "\n"
}

// applyCoarse sets the coarse settings on fs, the parsed flags of o, except the flags that were given, and returns the
// values that the run uses.
func applyCoarse(fs *flag.FlagSet, o *analyzeOpts) (map[string]string, error) {
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	used := map[string]string{}
	for _, s := range coarseSettings {
		if !given[s.name] {
			if err := fs.Set(s.name, s.value); err != nil {
				return nil, err
			}
		}
		used[s.name] = s.used(o)
	}
	return used, nil
}
