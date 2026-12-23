package sites

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// CountSinks counts the sink sites of the functions of ids, by the rules that Enumerate lists sites with, for functions
// that are about to be taken out of the program. It changes nothing of the program: the calls of function values are not
// resolved for it (that is done over the program that is analysed, and doing it before the functions are gone would
// give candidates that the analysis must not have), so a sink that only such a call reaches is not counted.
func CountSinks(src ir.Source, texts ir.Texts, rules *model.Rules, ids map[ir.FuncID]bool) map[ir.FuncID]int {
	out := map[ir.FuncID]int{}
	if len(ids) == 0 {
		return out
	}
	for _, s := range enumerateOnly(src, texts, rules, ids).Sites {
		if s.Role == RoleSink {
			out[ir.FuncID(s.Func)]++
		}
	}
	return out
}
