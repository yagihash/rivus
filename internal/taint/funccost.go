package taint

import (
	"cmp"
	"slices"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// FuncCost is what the analyses of one function cost, over all of them (Options.FuncCosts). Adds is the work, counted as
// Stats.AddsTotal is (the same on any machine); Spent is a clock.
type FuncCost struct {
	Func  string
	Dep   bool
	Adds  int64
	Spent time.Duration
}

// funcCosts is the cost of every function that was analysed, in no order.
func (e *Engine) funcCosts() []FuncCost {
	out := make([]FuncCost, 0, len(e.addsTotal))
	for fn, adds := range e.addsTotal {
		out = append(out, FuncCost{Func: fn.ID, Dep: fn.Dep, Adds: adds, Spent: e.spent[fn]})
	}
	return out
}

// FuncSize is what one function adds to the work and to the summaries of a run: its share of Stats.AddsTotal,
// SummaryElems and SummarySinkReaches.
type FuncSize struct {
	Func               string `json:"func"`
	Adds               int64  `json:"adds"`
	SummaryElems       int    `json:"summary_elems"`
	SummarySinkReaches int    `json:"summary_sink_reaches"`
}

// summarySize is what a summary counts for in Stats.SummaryElems and Stats.SummarySinkReaches.
func summarySize(sum *Summary) (elems, sinkReaches int) {
	for _, o := range sum.Outputs {
		elems += len(o.Elems)
	}
	return elems, len(sum.Sinks)
}

// FuncSizes is the FuncSize of every function that was analysed or has a summary, the most work first (then by name).
// Functions of one name are one row. It reads the engine after Run and changes nothing.
func (e *Engine) FuncSizes() []FuncSize {
	byName := map[string]*FuncSize{}
	row := func(name string) *FuncSize {
		r := byName[name]
		if r == nil {
			r = &FuncSize{Func: name}
			byName[name] = r
		}
		return r
	}
	for fn, adds := range e.addsTotal {
		row(fn.ID).Adds += adds
	}
	for _, sum := range e.summaries {
		elems, sinks := summarySize(sum)
		r := row(sum.Func)
		r.SummaryElems += elems
		r.SummarySinkReaches += sinks
	}
	out := make([]FuncSize, 0, len(byName))
	for _, r := range byName {
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b FuncSize) int {
		return cmp.Or(cmp.Compare(b.Adds, a.Adds), cmp.Compare(a.Func, b.Func))
	})
	return out
}

// Cycle is a group of functions that call each other (a strongly connected component of the call graph). Result.Cycles
// has only the large ones, of 8 functions (heavyCycle) or more.
type Cycle struct {
	Funcs []string
	Deps  int // how many of them are of a dependency
}

// heavyCycle is the number of functions from which a cycle is large enough to matter for the work, and is listed. It is
// the size from which the engine treats a component as large (parallelSCC): the functions of a round are analysed
// together, each against the summaries that the last round left. A smaller one (two functions that call each other) is
// ordinary recursion and would only make the list longer.
const heavyCycle = parallelSCC

// largeCycles is the components of heavyCycle functions or more.
func largeCycles(sccs [][]*sg.Func) []Cycle {
	var out []Cycle
	for _, scc := range sccs {
		if len(scc) < heavyCycle {
			continue
		}
		c := Cycle{Funcs: make([]string, len(scc))}
		for i, fn := range scc {
			c.Funcs[i] = fn.ID
			if fn.Dep {
				c.Deps++
			}
		}
		out = append(out, c)
	}
	return out
}
