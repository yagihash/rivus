package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// unsharedJobs are the jobs of a batch that loaded their packages by themselves, by reason, in the order in which the reasons came up.
type unsharedJobs []unsharedReason

type unsharedReason struct {
	why   gossa.Unshared
	count int
	// first is the index of the first job with the reason, and output its file
	first  int
	output string
}

// add counts the job i for why ("": it shared the load, or loaded no Go package).
func (u *unsharedJobs) add(why gossa.Unshared, i int, output string) {
	if why == "" {
		return
	}
	k := slices.IndexFunc(*u, func(r unsharedReason) bool { return r.why == why })
	if k < 0 {
		*u = append(*u, unsharedReason{why: why, first: i, output: output})
		k = len(*u) - 1
	}
	(*u)[k].count++
}

// say writes to standard error what of the jobs of a batch did not share the load; nothing when all did.
func (u unsharedJobs) say(jobs int) {
	if len(u) == 0 {
		return
	}
	total := 0
	var lines strings.Builder
	for _, r := range u {
		total += r.count
		fmt.Fprintf(&lines, "  %d: %s (first: job %d, output %s)\n", r.count, r.why, r.first, r.output)
	}
	sayf("rivus: -batch: %d of %d jobs did not share the load of the packages (each loaded its own, which is slower):\n%s", total, jobs, lines.String())
}
