package taint

import "time"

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
