package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// fieldGetterAliases are the aliasRet entries of a Go function: a result that is a pointer held in (or the address of) a field of a
// parameter (`return g.l`, `return &g.in`). Without them the caller reads the result as an object of its own, and what it writes
// through it is not seen by the next reader of the field. A parameter handed back as it is (`return g`) is paramResultAliases'. An
// element of a list or a map is not said: which element it is is not told.
func (s *state) fieldGetterAliases() []AliasOut {
	return slices.DeleteFunc(s.retSummaryAliases(), func(a AliasOut) bool {
		return !slices.ContainsFunc(strings.Split(a.TPath, "/"), func(seg string) bool { return seg != "" && seg != "*" })
	})
}

// rowStandsForBody says whether a model row is what a call of fn says of the result, so that what the body of fn says of it is not read
// (callBody): a function whose body is not read (readsBody), and a direct call of a sanitizer of the project's own (sanitizesBody: the row says the result
// is clean). What a call through an interface reaches in the project's own code is read.
func (s *state) rowStandsForBody(in *sg.Instr, fn *sg.Func) bool {
	rules, sym := s.eng.rules, in.Callee.Symbol
	if !rules.HasModel(sym) || ownImplStandsForModel(in) {
		return false
	}
	direct := in.Callee.Kind != ir.CalleeDynamic && !staticImplOfModelledTrait(in)
	return !s.readsBody(sym, fn) || (direct && s.sanitizesBody(sym))
}
