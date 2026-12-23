package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// fieldGetterAliases are the aliasRet entries of a Go function: a result that is a pointer held in (or the address of) a field of a
// parameter (`return g.l`, `return &g.in`). Without them the caller reads the result as an object of its own, and what it writes
// through it is not seen by the next reader of the field. A parameter handed back as it is (`return g`) is not said, and nor is an
// element of a list or a map: which element it is is not told.
func (s *state) fieldGetterAliases() []AliasOut {
	return slices.DeleteFunc(s.retSummaryAliases(), func(a AliasOut) bool {
		return !slices.ContainsFunc(strings.Split(a.TPath, "/"), func(seg string) bool { return seg != "" && seg != "*" })
	})
}

// rowStandsForBody says whether a model row is what a call of fn does, so that what the body of fn says of the result is not read
// (callBody applies the row and not the summary): a static call, and a call through an interface that reaches the code of a dependency.
func (s *state) rowStandsForBody(in *sg.Instr, fn *sg.Func) bool {
	if !s.eng.rules.HasModel(in.Callee.Symbol) || ownImplStandsForModel(in) {
		return false
	}
	return fn.Dep || (in.Callee.Kind != ir.CalleeDynamic && !staticImplOfModelledTrait(in))
}
