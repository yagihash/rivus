package model

import "slices"

// OwnResult is a row of a model file that says by itself where the results of a method come from (`value_from` on a
// function row, `none` or other labels). Where the receiver is a source as a whole, the labels that made it one do not
// go to those results. It makes no source: CallSources has those of the row's labels.
type OwnResult struct {
	Symbol string
	// All: every result is the row's; else only those of Results.
	All     bool
	Results []int
}

// ReceiverDropped reports whether a row of the symbol says by itself where result idx comes from.
func (r *Rules) ReceiverDropped(symbol string, idx int) bool {
	return slices.ContainsFunc(r.OwnResults[symbol], func(o OwnResult) bool { return o.All || slices.Contains(o.Results, idx) })
}
