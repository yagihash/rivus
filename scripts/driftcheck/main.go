// Command driftcheck measures the drift between "rivus index" and "rivus analyze -graph" on one input
// (internal/graphcheck) and prints the counts as JSON, with the violations.
//
//	go run ./scripts/driftcheck -rivus ./rivus -C dir [-v] -- -lang go ./...
//
// The arguments after "--" are the flags and packages that both commands take. It exits 0 whatever the counts are: the
// ratchet of the recorded values is in the tests of cmd/rivus.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus/internal/graphcheck"
)

func main() {
	rivus := flag.String("rivus", "./rivus", "the rivus binary")
	dir := flag.String("C", ".", "the directory the commands run in")
	verbose := flag.Bool("v", false, "list the violations")
	flag.Parse()
	res, err := graphcheck.Run(abs(*rivus), *dir, flag.Args(), nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "driftcheck:", err)
		os.Exit(1)
	}
	out := struct {
		Counts     graphcheck.Counts      `json:"counts"`
		Hops       graphcheck.HopStats    `json:"hops"`
		Calls      int                    `json:"calls"`
		Violations []graphcheck.Violation `json:"violations,omitempty"`
		Notes      []string               `json:"notes,omitempty"`
	}{graphcheck.Count(res.Violations), res.Hops, res.Calls, nil, res.Notes}
	if *verbose {
		out.Violations = res.Violations
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}
