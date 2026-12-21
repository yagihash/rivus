package taint

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// dumpPass writes the elements of the summaries of valuecalls' functions after a pass (measurement only).
func (e *Engine) dumpPass(pass int) {
	prefix := os.Getenv("RIVUS_PASS_DUMP")
	if prefix == "" || pass > 4 {
		return
	}
	var lines []string
	for fn, sum := range e.summaries {
		id := e.funcID(fn)
		if !strings.Contains(id, "internal/valuecalls") {
			continue
		}
		counts := map[string]int{}
		for _, o := range sum.Outputs {
			counts[fmt.Sprintf("%s%d", o.Kind, o.Index)] += len(o.Elems)
			if pass == 2 || pass == 3 {
				for _, oe := range o.Elems {
					lines = append(lines, fmt.Sprintf("K %s %s|%d|%s|%s", id, o.Kind, o.Index, o.Path, oe.E.String()))
				}
			}
		}
		lines = append(lines, fmt.Sprintf("N %s %v", id, counts))
	}
	sort.Strings(lines)
	b := []byte{}
	for _, l := range lines {
		b = append(b, l...)
		b = append(b, '\n')
	}
	_ = os.WriteFile(fmt.Sprintf("%s.p%d", prefix, pass), b, 0o644)
}
