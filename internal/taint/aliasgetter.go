package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// getterAliases are the aliasRet entries of a Go function whose result points into a parameter: a pointer held in (or the address of) a
// field of it (`return g.l`, `return &g.in`), or an element of a list or a map in it (`return q[0]`, `return &s[i]`). Without them the
// caller reads the result as an object of its own, and what it writes through it is not seen by the next reader of the field or of the
// container. A parameter handed back as it is (`return g`) is paramResultAliases'. An element is said only of a result of a pointer type,
// and not which one it is, so a write through the result reaches every element.
func (s *state) getterAliases() []AliasOut {
	var out []AliasOut
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		p, ok := s.paramRoot[l.Root]
		if !ok || !pointerLike(r) {
			return
		}
		a := AliasOut{Kind: aliasRet, Index: i, Param: p, TPath: l.Path}
		switch {
		case strings.Contains(l.Path, "["):
			if r.Class != ir.ClassPointer {
				return
			}
			a.Spare = spareElem
		case !slices.ContainsFunc(strings.Split(l.Path, "/"), func(seg string) bool { return seg != "" && seg != "*" }):
			return
		}
		out = append(out, a)
	})
	return out
}

// rowStandsForBody says whether a model row is what a call of fn says of the result, so that what the body of fn says of it is not read
// (callBody): a function whose body is not read (readsBody), and a direct call of a sanitizer of the project's own (sanitizesBody: the row says the result
// is clean). What a call through an interface reaches in the project's own code is read.
func (s *state) rowStandsForBody(in *sg.Instr, fn *sg.Func) bool {
	rules, sym := s.eng.rules, s.callOf(in).sym
	if !rules.HasModel(sym) || ownImplStandsForModel(in) {
		return false
	}
	direct := in.Callee.Kind != ir.CalleeDynamic && !staticImplOfModelledTrait(in)
	return !s.readsBody(sym, fn) || (direct && s.sanitizesBody(sym))
}
