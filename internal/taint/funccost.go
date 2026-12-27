package taint

import (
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
