package goir

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/model"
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

// stdFuncTable is the rows of calls of the built-in model, read once: for a function that has one, the positions of the
// arguments that it calls (the `fn: argN` of its rows; the receiver is not counted, as in the model).
func stdFuncTable() map[string][]int {
	stdFuncsOnce.Do(func() {
		rows, err := loadStdFuncRows()
		if err != nil {
			// without the table every edge of the functions that call an argument is gone, and nothing says so
			panic("goir: the table of functions that call an argument: " + err.Error())
		}
		stdFuncsRows = rows
	})
	return stdFuncsRows
}

// loadStdFuncRows reads the rows of calls of the built-in model; it fails when the model does not load or has no
// rule set of callbacksRuleSet.
func loadStdFuncRows() (map[string][]int, error) {
	sets, err := builtin.Only("go").Load()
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
			if idx := calledArgs(p.Calls); len(idx) > 0 {
				rows[p.Symbol] = append(rows[p.Symbol], idx...)
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("no rule set %s in the built-in model", callbacksRuleSet)
	}
	return rows, nil
}

// calledArgs are the positions of the arguments that rows of calls call, in order.
func calledArgs(rows []model.CallRow) []int {
	var out []int
	for _, row := range rows {
		n, ok := strings.CutPrefix(row.Fn, "arg")
		if !ok {
			continue
		}
		if i, err := strconv.Atoi(n); err == nil {
			out = append(out, i)
		}
	}
	sort.Ints(out)
	return out
}
