package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// paramStoreAliases are the OutParam entries of a Go function: a store in its own body that puts a parameter as it is into a field
// of another parameter (`b.o = o`, `l.list[0] = o`), into a slice or a channel that another parameter is, points to or holds
// (`l[0] = o`, `c <- o`; the elements are not told apart), or appends it to a slice of one (appendedParamAliases, and in a struct:
// appendedElemAliases); fieldPointerAliases; and constructorAliases. Go says of the parameters no
// more than that of what slotAliasOuts says: not the other aliases that the function has from its callees (a setter that calls a
// setter; but for what a callee appended: forwardedElemAliases) and not a struct handed back by value (resultCellAliases'). Every one of those in every summary makes the summaries of
// a program full of pointers several times as large.
func (s *state) paramStoreAliases(g *heldGraph) []AliasOut {
	var out []AliasOut
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore && !isChanSend(in) {
			continue
		}
		// a pointer that is put into an interface value is left out: a write through it is applied with no pointer_alias note
		// (ifaceTargets), also after the field was given another object
		stored := storedValue(in)
		if in.Op == ir.OpFieldStore {
			out = append(out, s.appendedParamAliases(in, stored)...)
			out = append(out, s.appendedElemAliases(in, stored)...)
		}
		for _, v := range s.aliasRowSources(stored) {
			direct := pointerLike(v) && v.Kind == sg.KParam
			// an interface parameter, or what the result of a row with alias refers to, is said below the parameter's "/*"
			held, tpath := []*sg.Value{v}, ""
			if !direct {
				held, tpath = s.ifaceParams(v), "/*"
			}
			for _, p := range held {
				param, ok := s.paramRoot[own(p)]
				if !ok {
					continue
				}
				for _, slot := range s.slotsOf(in) {
					into, ok := s.paramRoot[slot.Root]
					if !ok || into == param || slot.Root.V.Kind != sg.KParam || slot.Path == "" || elementOfParam(slot.Path) && !ownElement(in, slot.Path) {
						continue
					}
					out = append(out, AliasOut{Kind: OutParam, Index: into, Path: slot.Path, Param: param, TPath: tpath})
				}
			}
		}
	}
	out = append(out, s.fieldPointerAliases()...)
	return append(out, s.constructorAliases(g)...)
}

// ownElement says whether the store puts its value into an element of the slice or the channel that the parameter is, or
// points to, itself: the path is that of its elements. Not of a map, whose keys name different objects, nor of what an element
// holds (`l[0].f = o`).
func ownElement(in *sg.Instr, path string) bool {
	slice := in.Op == ir.OpIndexStore && !in.IR.Keyed && in.Args[0].Class == ir.ClassContainer
	return (slice || isChanSend(in)) && (path == "/[]" || path == "/*/[]")
}

// appendedParamAliases are the OutParam entries for a parameter that a setter appends to a slice of a field of another
// parameter (`b.os = append(b.os, o)`): the elements of the field hold it, as the field holds what is put into it directly.
// The elements are not told apart. What an element of the slice points to is read from ptrAlias, as buildPtrAlias gave it to
// the result of append.
func (s *state) appendedParamAliases(in *sg.Instr, v *sg.Value) []AliasOut {
	if v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpCall || v.Instr.Callee == nil || builtinName(v.Instr) != "append" {
		return nil
	}
	// a pointer put into a slice of interface values is left out, as one put into an interface value is (paramStoreAliases).
	// The second argument is what is appended: a slice of the element's own type, also when the field's slice type has a name.
	if args := v.Instr.CallArgs(); len(args) < 2 || s.isInterfaceSlice(args[1].Type) {
		return nil
	}
	var out []AliasOut
	for _, elem := range suffix(s.locs(v), "[]") {
		for t := range s.ptrAlias[elem] {
			param, ok := s.paramRoot[t.Root]
			if !ok || t.Root.V.Kind != sg.KParam {
				continue
			}
			for _, slot := range s.slotsOf(in) {
				into, ok := s.paramRoot[slot.Root]
				if !ok || into == param || slot.Root.V.Kind != sg.KParam || slot.Path == "" || elementOfParam(slot.Path) {
					continue
				}
				out = append(out, AliasOut{Kind: OutParam, Index: into, Path: pathJoin(slot.Path, "*/[]"), Param: param, TPath: t.Path, Spare: spareSome})
			}
		}
	}
	return out // (boundAliases sorts them: the order of the map does not show)
}

// appendedElemAliases are the entries for the structs that a setter appends to a slice of a field of another parameter
// (`d.ents = append(d.ents, ent{name, n})`, `append(d.ents, e)`, `append(d.ents, es...)`): an interface field of an element holds
// what the interface parameter that was put there refers to (aliasElemHeld), and an element that is a copy of a struct of a
// parameter is a copy of it (aliasElemCopy). A pointer field that was given a parameter holds it (OutParam, as the elements of a
// slice of pointers do: appendedParamAliases).
func (s *state) appendedElemAliases(in *sg.Instr, v *sg.Value) []AliasOut {
	if v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpCall || v.Instr.Callee == nil || builtinName(v.Instr) != "append" {
		return nil
	}
	var into []Loc
	for _, slot := range s.slotsOf(in) {
		if _, ok := s.paramRoot[slot.Root]; ok && slot.Root.V.Kind == sg.KParam && slot.Path != "" && !elementOfParam(slot.Path) {
			into = append(into, slot)
		}
	}
	if len(into) == 0 {
		return nil
	}
	var out []AliasOut
	add := func(kind, below string, from Root, tpath string) {
		param, ok := s.paramRoot[from]
		if !ok || from.V.Kind != sg.KParam {
			return
		}
		for _, slot := range into {
			if to := s.paramRoot[slot.Root]; to != param {
				out = append(out, AliasOut{Kind: kind, Index: to, Path: pathJoin(slot.Path, "*/[]") + below, Param: param, TPath: tpath, Spare: spareAppended})
			}
		}
	}
	pointers, made := s.paramPointerCells(), s.madeIfaceCells()
	walk := s.copyWalk()
	walk(suffix(s.locs(v), "[]"), func(cell Loc, below string) {
		for _, c := range pointers {
			if c.slot.Root == cell.Root && c.slot.Path != cell.Path && pathHasPrefix(c.slot.Path, cell.Path) {
				add(OutParam, below+c.slot.Path[len(cell.Path):], c.param, "")
			}
		}
		for _, slot := range made {
			if slot.Root == cell.Root && slot.Path != cell.Path && pathHasPrefix(slot.Path, cell.Path) {
				for _, to := range into {
					out = append(out, elemMadeAlias(s.paramRoot[to.Root], pathJoin(to.Path, "*/[]")+below+slot.Path[len(cell.Path):]))
				}
			}
		}
		if cell.Root.V.Class != ir.ClassInterface {
			add(aliasElemCopy, below, cell.Root, cell.Path)
		}
		for slot, targets := range s.ptrAlias {
			if slot.Root != cell.Root || slot.Path == cell.Path || !pathHasPrefix(slot.Path, cell.Path) {
				continue
			}
			for t := range targets {
				if t.Path == "/*" && t.Root.V.Kind == sg.KParam && t.Root.V.Class == ir.ClassInterface {
					add(aliasElemHeld, below+slot.Path[len(cell.Path):], t.Root, t.Path)
				}
			}
		}
	})
	return out // (boundAliases sorts them)
}

// paramPointerCells are the cells that a store of this function puts a pointer parameter into, as it is (an interface value is
// not a pointer: paramStoreAliases).
func (s *state) paramPointerCells() []paramPointerCell {
	var out []paramPointerCell
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore {
			continue
		}
		v := storedValue(in)
		if v.Kind != sg.KParam || !pointerLike(v) {
			continue
		}
		for _, slot := range s.slotsOf(in) {
			out = append(out, paramPointerCell{slot, own(v)})
		}
	}
	return out
}

type paramPointerCell struct {
	slot  Loc
	param Root
}

// fieldPointerAliases are the OutParam entries of a Go function for a field of a parameter that holds the pointer that a field
// of another parameter holds (`a.u = q.u`): after the call the two fields point to one object. TPath is the place of what that
// pointer points to ("/u/*"; a "/*" alone is what an interface parameter refers to, which paramStoreAliases says). They are read
// from ptrAlias, so one that a callee of the function made is said as well. A pointer taken from an element of a list or a map is
// left out, as an element of one is.
func (s *state) fieldPointerAliases() []AliasOut {
	var out []AliasOut
	for slot, targets := range s.ptrAlias {
		into, ok := s.paramRoot[slot.Root]
		if !ok || slot.Root.V.Kind != sg.KParam || slot.Path == "" || elementOfParam(slot.Path) {
			continue
		}
		for l := range targets {
			param, ok := s.paramRoot[l.Root]
			if !ok || into == param || l.Root.V.Kind != sg.KParam || l.Path == "" || l.Path == "/*" || strings.Contains(l.Path, "[") {
				continue
			}
			out = append(out, AliasOut{Kind: OutParam, Index: into, Path: slot.Path, Param: param, TPath: l.Path, Spare: spareSome})
		}
	}
	return out // (boundAliases sorts them: the order of the map does not show)
}

// constructorAliases are the madeAliases of a function that is not a method.
//
// A method says none of them (`e.newState(fn)`, `db.Begin()`), but for what a constructor that it calls handed back
// (handedOnAliases): the object it makes often points back to what everything else hangs from,
// and a write through such a pointer is applied to it in every caller, which makes the work of a recursive program much larger.
// The write through the rest is missed, and noted (unfollowed.go).
func (s *state) constructorAliases(g *heldGraph) []AliasOut {
	if s.fn.Recv {
		return nil
	}
	return s.madeAliases(g)
}

// madeAliases are the OutResult entries of a Go function that hands back by pointer, or in an interface, an object that holds
// a parameter as it is (`return &Service{repo}`), or that holds an object that does so (`return &Server{NewService(repo)}`: the cells of the inner
// object are what the function itself stores and what the summary of the call says), or that a call handed back and that is
// returned as it is (`return NewService(repo)`: what the summary of the call says, as callAliases applied it), or that holds it by a
// copy of a struct that the function built (copiedPartAliases). And the aliasCopy entries of the objects that hold a copy of a
// struct of a parameter (copiedAliases), themselves or in an object that they point to (`a := *p; return &H{&a}`).
func (s *state) madeAliases(g *heldGraph) []AliasOut {
	made := s.madeResults()
	if len(made) == 0 {
		return nil
	}
	copied := s.copiedAliases()
	var out []AliasOut
	for root, indexes := range made {
		out = append(out, copied(Loc{root, ""}, "", indexes)...)
	}
	out = append(out, s.copiedPartAliases(g, made)...)
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		// not a pointer put into an interface value here, as for a setter. An interface parameter is what the caller put in,
		// and the field refers to what it refers to: below its "/*" (ifaceTargets)
		for _, v := range s.aliasRowSources(storedValue(in)) {
			params := s.ifaceParams(v)
			if !pointerLike(v) && len(params) == 0 {
				continue
			}
			for _, slot := range s.slotsOf(in) {
				indexes := made[slot.Root]
				if len(indexes) == 0 || slot.Path == "" {
					continue
				}
				// (also in an element of a list: copiedAliases says which elements)
				if pointerLike(v) && v.Kind != sg.KParam && s.madeInside(Loc{own(v), ""}.Root) {
					for _, a := range copied(Loc{own(v), ""}, slot.Path+"/*", indexes) {
						a.Spare = spareCopied // cut first at maxAliasOuts: the other aliases of the function stay as they are
						out = append(out, a)
					}
				}
				if elementOfParam(slot.Path) {
					continue
				}
				add := func(path string, param int, tpath string) {
					for _, i := range indexes {
						out = append(out, AliasOut{Kind: OutResult, Index: i, Path: path, Param: param, TPath: tpath})
					}
				}
				for _, p := range params {
					if param, ok := s.paramRoot[own(p)]; ok {
						add(slot.Path, param, "/*")
					}
				}
				if !pointerLike(v) {
					continue
				}
				if v.Kind == sg.KParam {
					if param, ok := s.paramRoot[own(v)]; ok {
						add(slot.Path, param, "")
					}
					continue
				}
				out = append(out, asResults(s.heldParams(g, Loc{own(v), ""}, slot.Path+"/*", slot.Root), indexes)...)
			}
		}
	}
	// what a call handed back and is handed on as it is (`return NewM(o)`): what its callee's summary says it holds
	for root, indexes := range made {
		if isCallResult(root.V) {
			out = append(out, asResults(s.heldParams(g, Loc{root, ""}, "", root), indexes)...)
		}
	}
	return out
}

// asResults are the entries of heldParams as those of the results of these indexes.
func asResults(held []AliasOut, indexes []int) []AliasOut {
	out := make([]AliasOut, 0, len(held)*len(indexes))
	for _, a := range held {
		for _, i := range indexes {
			a.Kind, a.Index = OutResult, i
			out = append(out, a)
		}
	}
	return out
}

// isCallResult says whether v is what a call handed back.
func isCallResult(v *sg.Value) bool {
	return v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCall
}

// madeInside says whether the object of the root is not one that the function was given: not a parameter's or a captured
// variable's (paramRoot has both) and not a package variable's.
func (s *state) madeInside(r Root) bool {
	_, given := s.paramRoot[r]
	return !given && r.V != nil && r.V.Kind != sg.KGlobal
}

// madeResults are the objects that the function hands back by pointer and was not given: neither a parameter nor a package
// variable. A result of an interface type hands back the objects that the pointers it was made of point to (`return &M{o}` of
// a function that returns an interface). Each has the indexes of the results that it is.
func (s *state) madeResults() map[Root][]int {
	made := map[Root][]int{}
	s.eachMadeResult(func(i int, _ *sg.Value, o Root) {
		if !slices.Contains(made[o], i) {
			made[o] = append(made[o], i)
		}
	})
	return made
}

// eachMadeResult calls f, in the order of the returns, with each object of madeResults that a return hands back, the index of
// the result and the value returned. It may call f more than once with the same object and index.
func (s *state) eachMadeResult(f func(i int, r *sg.Value, o Root)) {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				for _, l := range s.handedObjects(r) {
					if l.Path == "" && s.madeInside(l.Root) {
						f(i, r, l.Root)
					}
				}
			}
		}
	}
}

// handedObjects are the places that a returned value hands to the caller: where it points, or for an interface what the
// pointers it was made of point to (heldByIface).
func (s *state) handedObjects(r *sg.Value) []Loc {
	if pointerLike(r) {
		return s.locs(r)
	}
	return s.heldByIface(r)
}

// elementOfParam says whether the path below a parameter is an element of the list or the map that the parameter is, or points
// to: not a field of it. An alias at it would be one for every element, a flow from one element to another.
func elementOfParam(path string) bool {
	return strings.HasPrefix(path, "/[") || strings.HasPrefix(path, "/*/[")
}

// sentinelTarget says whether t, an argument that a Go setter stores, is what a pointer variable of a package points to (`b.set(G)`
// with `var G *O`), for which callAliases adds no alias. Such an object is often a sentinel that is put into many places, and the
// alias goes both ways: what is written into any of those places would be read out of the variable anywhere in the program, flows
// that do not happen at run time and summaries several times as large. The write through such a setter is missed. The address of a
// variable (`b.set(&G)`) is not of this kind.
func (s *state) sentinelTarget(a AliasOut, t Loc) bool {
	goAlias := !s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart && a.Kind == OutParam
	return goAlias && t.Root.V != nil && t.Root.V.Kind == sg.KGlobal && strings.HasPrefix(t.Path, "/*")
}
