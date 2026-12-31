package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// getterAliases are the aliasRet entries of a Go function whose result points into a parameter: a pointer held in (or the address of) a
// field of it (`return g.l`, `return &g.in`), or an element of a list, a map or a channel in it (`return q[0]`, `return &s[i]`,
// `return <-c`). Without them the
// caller reads the result as an object of its own, and what it writes through it is not seen by the next reader of the field or of the
// container. A parameter handed back as it is (`return g`) is paramResultAliases'. An element is said only of a result of a pointer type,
// and not which one it is, so a write through the result reaches every element. An element that is an interface value is said as
// aliasIfaceElem (ifaceElemAliases).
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
	return append(out, s.ifaceElemAliases()...)
}

// aliasIfaceElem is the Kind of an AliasOut that says that the result is the interface value held in an element of a list, a map
// or a channel of a parameter (`return q[0]`, `return <-c`, `return d.ents[i].node`, or `e.node` of a copy e of an element), in the cell TPath of it. It is not a pointer to the cell (aliasRet): the
// caller takes the cell for one that the value was loaded out of (ifaceSlots), so a write through a method of the value reaches
// what is held there.
const aliasIfaceElem = "ifaceelem"

// ifaceElemAliases are the aliasIfaceElem entries of a Go function.
func (s *state) ifaceElemAliases() []AliasOut {
	var out []AliasOut
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				if r == nil || r.Class != ir.ClassInterface {
					continue
				}
				for _, v := range collectIfacePointers(r, map[*sg.Value]bool{}, nil) {
					slots := s.ifaceSlots(v)
					if v.Kind == sg.KResult && v.Instr != nil && isChanRecv(v.Instr) && v.Instr.Dsts[0] == v {
						// what a channel holds are its elements (chanelem.go). Only a returned one is said: ifaceSlots would
						// also tie a receive that is used in place to the values sent, with no note of which.
						slots = suffix(s.locs(v.Instr.Args[0]), "[]")
					}
					for _, slot := range slots {
						// the cell may be one of the function's own copy of the element (`for _, e := range`)
						for l := range s.copiedBack(slot) {
							if p, ok := s.paramRoot[l.Root]; ok && strings.Contains(l.Path, "[") {
								out = append(out, AliasOut{Kind: aliasIfaceElem, Index: i, Param: p, TPath: l.Path, Spare: spareIfaceElem})
							}
						}
					}
				}
			}
		}
	}
	return out
}

// returnedSlots are the cells that the interface value v, a result of a call, is held in, as the summaries of its callees
// say (aliasIfaceElem): those of followsReturn, any of them. The path goes through the pointers that are known on the way
// (`d.ents` is one to its array).
func (s *state) returnedSlots(v *sg.Value) []Loc {
	in := v.Instr
	fns, bindings := s.returnCallees(in)
	var out []Loc
	for _, c := range fns {
		if s.rowStandsForBody(in, c.fn) {
			continue
		}
		var argv []*sg.Value
		for _, a := range c.sum.Aliases {
			if a.Kind != aliasIfaceElem || a.Index >= len(in.Dsts) || in.Dsts[a.Index] != v {
				continue
			}
			if argv == nil {
				argv = append(s.callOf(in).paramOperands(c.fn), bindings...)
			}
			if a.Param < len(argv) && argv[a.Param] != nil {
				out = append(out, s.throughPointers(s.argReferents(argv[a.Param], a.TPath))...)
			}
		}
	}
	if len(fns) > 1 {
		out = distinctLocs(out)
	}
	return out
}

// returnedElem says whether v is an interface value that a call returned out of an element (returnedSlots): the cells that
// ifaceSlots gives for it are those of an element.
func (s *state) returnedElem(v *sg.Value) bool {
	return s.isGo && v != nil && v.Class == ir.ClassInterface && v.Kind == sg.KResult && v.Instr != nil &&
		v.Instr.Op == ir.OpCall && !isRangeValue(v) && len(s.returnedSlots(v)) > 0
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
