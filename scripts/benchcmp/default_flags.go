package main

import (
	"fmt"
	"os"
)

// stringRowsOnly keeps the rows of type "string" (the rows that are measured without -numeric-taint). The int rows are "out of scope": rivus does not
// follow an int without -numeric-taint, so a miss there says nothing about the analysis. How many were left out goes to the standard error (and the
// summary of bench-flow says it). A run with no string row is an error: an empty measurement must not pass.
func stringRowsOnly(rows []Row) ([]Row, error) {
	var out []Row
	skipped := 0
	for _, r := range rows {
		if r.Type == "string" {
			out = append(out, r)
		} else {
			skipped++
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("-default-flags: no row of type string (rivus-bench v0.3.0 or later has them)")
	}
	fmt.Fprintf(os.Stderr, "benchcmp: -default-flags: %d rows of type string measured, %d rows of the other types are out of scope\n", len(out), skipped)
	return out, nil
}
