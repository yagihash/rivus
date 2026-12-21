package taint

import (
	"fmt"
	"os"
	"sort"
)

// dumpPass writes, for each function with a summary, the elements by kind of output (measurement only).
func (e *Engine) dumpPass(pass int) {
	prefix := os.Getenv("RIVUS_PASS_DUMP")
	if prefix == "" || pass > 2 {
		return
	}
	var lines []string
	for fn, sum := range e.summaries {
		var res, par, glo, thr, fnl, n int
		for _, o := range sum.Outputs {
			for _, oe := range o.Elems {
				n++
				if isFuncElem(oe.E) {
					fnl++
				}
				switch o.Kind {
				case OutResult:
					res++
				case OutParam:
					par++
				case OutGlobal:
					glo++
				case OutThrow:
					thr++
				}
			}
		}
		if n > 0 {
			lines = append(lines, fmt.Sprintf("%s %d res=%d par=%d glo=%d thr=%d fn=%d", e.funcID(fn), n, res, par, glo, thr, fnl))
		}
	}
	sort.Strings(lines)
	b := []byte{}
	for _, l := range lines {
		b = append(b, l...)
		b = append(b, '\n')
	}
	_ = os.WriteFile(fmt.Sprintf("%s.p%d", prefix, pass), b, 0o644)
}
