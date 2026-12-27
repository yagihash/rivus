package goir

import "github.com/yagihash/rivus/internal/model"

// StdTable is what the functions of the standard library call of what they are given, as a run has it: calls is the
// positions of the arguments that a function calls (the rows of calls), runs is what one calls by the type of an operand
// (the rows of runs).
type StdTable struct {
	calls map[string][]int
	runs  map[string]stdRule
}

// StdRow is what the files of a run make of the row of one function.
type StdRow struct {
	// Calls are the rows of calls in use; none where the function has no row.
	Calls []model.CallRow
	// Cancelled is that a `cancel` took the shipped row out. A user's file cannot write runs, so this is the only way
	// it takes one away: a row of the user's for the function leaves what it runs as it is.
	Cancelled bool
}

// LayeredStdTable is the shipped table with what row says of each of its functions. A function that the shipped table
// does not have is not added: the rows of calls of other functions are for the analysis alone.
func LayeredStdTable(row func(symbol string) StdRow) *StdTable {
	shipped := ShippedStdTable()
	out := &StdTable{calls: map[string][]int{}, runs: map[string]stdRule{}}
	for sym := range shipped.calls {
		if idx := calledArgs(row(sym).Calls); len(idx) > 0 {
			out.calls[sym] = idx
		}
	}
	for sym, r := range shipped.runs {
		if !row(sym).Cancelled {
			out.runs[sym] = r
		}
	}
	return out
}

// ShippedStdTable is the table of the built-in model, which a run without a file of the user's has.
func ShippedStdTable() *StdTable {
	return &StdTable{calls: stdFuncTable(), runs: stdRuleTable()}
}
