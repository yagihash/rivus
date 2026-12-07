package goir

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/model/builtin"
)

// callbacksRuleSet is the rule set of the built-in model that lists the functions of the standard library that
// call a function they are given (go-callbacks.yaml). Its rows of calls are the table of those functions: the
// call graph reads which argument is called from the same row that `rivus analyze` reads for what it is called with.
const callbacksRuleSet = "rivus/go/callbacks@1"

var (
	stdFuncsOnce sync.Once
	stdFuncsRows map[string][]int
)

// stdFuncArgs says, for a function that has a row of calls in the built-in model, the positions of the arguments
// that it calls (the `fn: argN` of its rows; the receiver is not counted, as in the model). It says false for a
// function that has none.
func stdFuncArgs(symbol string) ([]int, bool) {
	stdFuncsOnce.Do(func() {
		rows, err := loadStdFuncRows()
		if err != nil {
			// without the table every edge of the functions that call an argument is gone, and nothing says so
			panic("goir: the table of functions that call an argument: " + err.Error())
		}
		stdFuncsRows = rows
	})
	idx, ok := stdFuncsRows[symbol]
	return idx, ok
}

// loadStdFuncRows reads the rows of calls of the built-in model; it fails when the model does not load or has no
// rule set of callbacksRuleSet.
func loadStdFuncRows() (map[string][]int, error) {
	sets, err := builtin.Load()
	if err != nil {
		return nil, err
	}
	rows := map[string][]int{}
	found := false
	for _, rs := range sets {
		if rs.Name != callbacksRuleSet {
			continue
		}
		found = true
		for _, p := range rs.Propagators {
			for _, row := range p.Calls {
				n, ok := strings.CutPrefix(row.Fn, "arg")
				if !ok {
					continue
				}
				i, err := strconv.Atoi(n)
				if err != nil {
					continue
				}
				rows[p.Symbol] = append(rows[p.Symbol], i)
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("no rule set %s in the built-in model", callbacksRuleSet)
	}
	for _, idx := range rows {
		sort.Ints(idx)
	}
	return rows, nil
}
