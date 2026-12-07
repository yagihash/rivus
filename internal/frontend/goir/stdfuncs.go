package goir

import (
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
		stdFuncsRows = map[string][]int{}
		sets, err := builtin.Load()
		if err != nil {
			return // the built-in rules are checked by their own tests
		}
		for _, rs := range sets {
			if rs.Name != callbacksRuleSet {
				continue
			}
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
					stdFuncsRows[p.Symbol] = append(stdFuncsRows[p.Symbol], i)
				}
			}
		}
		for _, idx := range stdFuncsRows {
			sort.Ints(idx)
		}
	})
	idx, ok := stdFuncsRows[symbol]
	return idx, ok
}
