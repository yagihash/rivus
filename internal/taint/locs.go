package taint

import (
	"sort"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// pointerLike reports whether the value refers to storage: the location of
// such a value is the thing it points to, not the value itself.
func pointerLike(v *sg.Value) bool { return v != nil && v.IsPointerLike() }

func suffix(locs []Loc, seg string) []Loc {
	out := make([]Loc, len(locs))
	for i, l := range locs {
		out[i] = Loc{l.Root, pathJoin(l.Path, seg)}
	}
	return out
}

// suffixField is suffix for a field of a result that a model names (Selector.Field): the locations themselves where it is empty.
func suffixField(locs []Loc, field string) []Loc {
	if field == "" {
		return locs
	}
	return suffix(locs, field)
}

// prepareLocs numbers the values of the function and computes, to a fixed
// point, the locations every value refers to.
//
// The fixed point is bounded like the rest of the analysis of a function: it
// answers to the time limits (FuncTimeout, and the time limit of the run), and
// to a ceiling on the number of locations it holds (memory). It reports false
// when it was cut; the analysis of the function is then given up as one that
// exceeded its budget (depth_limit).
func (s *state) prepareLocs(limit time.Time) bool {
	s.numbering = map[*sg.Value]int{}
	s.locSet = map[*sg.Value]map[Loc]bool{}
	s.locCache = map[*sg.Value][]Loc{}
	n := 0
	for _, p := range s.fn.Params {
		s.numbering[p] = n
		n++
	}
	for _, p := range s.fn.FreeVars {
		s.numbering[p] = n
		n++
	}
	var vals []*sg.Value
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			for _, v := range in.Dsts {
				s.numbering[v] = n
				n++
				vals = append(vals, v)
			}
		}
	}
	// The cache holds the locations once they are final: a value read before
	// the iteration has reached it (a φ of a loop reads what comes round
	// from the end of the body) must not be remembered as having none.
	s.stores = s.stores[:0]
	s.escaped = nil
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpStore {
				s.stores = append(s.stores, in)
			}
		}
	}
	s.collectPtrStores()
	s.locsFinal, s.locsComplete = false, false
	total := 0
	ok := true
	for ok {
		changed, inTime := s.buildPtrAlias(limit)
		if !inTime {
			ok = false
			break
		}
		for _, v := range vals {
			if s.after(limit) {
				ok = false
				break
			}
			for _, l := range s.computeLocs(v) {
				// a path that grows round a loop (a load of a load of ...)
				// is cut where the cells are: the fixed point must exist
				l.Path, _ = s.trunc(l.Root, l.Path, s.k())
				m := s.locSet[v]
				if m == nil {
					m = map[Loc]bool{}
					s.locSet[v] = m
				}
				if !m[l] {
					m[l] = true
					changed = true
					if total++; total > maxLocPositions {
						ok = false
					}
				}
			}
			if !ok {
				break
			}
		}
		if !changed {
			break
		}
	}
	s.locsFinal = true
	s.locsComplete = ok
	return ok
}

// maxLocPositions bounds the (value, location) pairs of one function. A
// function of ordinary code holds thousands; this is where the memory of one
// function, not its time, becomes the problem.
const maxLocPositions = 5_000_000

// locs returns the locations value v refers to, in a stable order.
func (s *state) locs(v *sg.Value) []Loc {
	if s.capLocs != nil {
		if ls, ok := s.capLocs[v]; ok {
			return ls // a value that a closure captured, carried by the called value (capcells.go)
		}
	}
	switch v.Kind {
	case sg.KFunc:
		if s.funcCellsOn() {
			if !s.funcSeeded[v] {
				if s.funcSeeded == nil {
					s.funcSeeded = map[*sg.Value]bool{}
				}
				s.funcSeeded[v] = true
				s.seedFunc(Loc{own(v), ""}, string(v.FuncID), ir.Pos{}, "function value: function")
			}
			return []Loc{{own(v), ""}}
		}
		return nil
	case sg.KConst, sg.KUndef:
		return nil
	case sg.KParam, sg.KFreeVar, sg.KGlobal:
		return []Loc{{own(v), ""}}
	}
	if c, ok := s.locCache[v]; ok && s.locsFinal {
		return c
	}
	set := s.locSet[v]
	out := make([]Loc, 0, len(set))
	for l := range set {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return s.lessLoc(out[i], out[j]) })
	if s.locsFinal {
		s.locCache[v] = out
	}
	return out
}

func (s *state) lessLoc(a, b Loc) bool {
	na, nb := s.rootNum(a.Root), s.rootNum(b.Root)
	if na != nb {
		return na < nb
	}
	if a.Root.Idx != b.Root.Idx {
		return a.Root.Idx < b.Root.Idx
	}
	// Roots outside the function (package variables) have no number: by name.
	if a.Root.V != nil && b.Root.V != nil && a.Root.V != b.Root.V {
		return a.Root.V.Less(b.Root.V)
	}
	return a.Path < b.Path
}

func (s *state) rootNum(r Root) int {
	if r.V == nil {
		return -1
	}
	if n, ok := s.numbering[r.V]; ok {
		return n
	}
	return 1 << 30 // globals and other roots outside the function
}

// pathSegs spells the access path of an addr_of.
func pathSegs(path []ir.Step) []string {
	var out []string
	for _, st := range path {
		switch st.Kind {
		case ir.StepField:
			out = append(out, st.Field)
		case ir.StepIndex:
			out = append(out, "[]")
		case ir.StepDeref:
			out = append(out, "*")
		}
	}
	return out
}

// Names of the operations a call stands for (see internal/frontend/goir).
const (
	symChanSend   = "chan.send"
	symChanRecv   = "chan.recv"
	symRangeStart = "iter.start"
	symRangeNext  = "iter.next"
	symRangeNextS = "iter.next_string"
	symRunDefers  = "rt.rundefers"
)

// computeLocs derives the locations of an instruction's result from the
// current locations of its operands. It is monotone, so iterating it reaches
// a fixed point even through loops. A result that a model's shared_fields names has the common cell besides whatever else
// the model says of it (an alias of an operand, say).
func (s *state) computeLocs(v *sg.Value) []Loc {
	out := s.computeLocsOwn(v)
	if in := v.Instr; in != nil {
		if cell, ok := s.sharedResultCell(in, v); ok {
			return append(out, cell)
		}
		if in.Op == ir.OpCall && in.Callee != nil {
			out = append(out, s.sameResultLocs(in, v)...)
		}
	}
	return out
}

func (s *state) computeLocsOwn(v *sg.Value) []Loc {
	ownRoot := []Loc{{own(v), ""}}
	in := v.Instr
	if in == nil {
		return ownRoot
	}
	if in.Op == sg.OpPhi {
		if pointerLike(v) {
			var out []Loc
			for i, e := range in.Args {
				if s.deadOperand(in, i) {
					continue
				}
				out = append(out, s.locs(e)...)
			}
			return out
		}
		return ownRoot
	}
	if len(in.Dsts) == 0 {
		return ownRoot
	}
	if in.Dsts[0] != v {
		// A result after the first is its own root, except the value of a range
		// step (a pointer taken from it is the pointer stored in the element) and a
		// pointer that the called function hands back as one of its arguments.
		if in.Op == ir.OpCall && len(in.Dsts) == 3 && in.Dsts[2] == v && pointerLike(v) &&
			(in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS) && len(in.Args) >= 1 {
			return s.elemRefLocs(suffix(s.locs(in.Args[0]), "[]"))
		}
		if in.Op == ir.OpCall && pointerLike(v) {
			return append(ownRoot, s.retAliasLocs(in, v).locs...)
		}
		return ownRoot
	}
	switch in.Op {
	case ir.OpAddrOf:
		if in.IR.Global != "" || len(in.Args) == 0 {
			return ownRoot
		}
		if cells := s.keyedAddrLocs(in); cells != nil {
			return cells // a field of the element of the key that a branch decided (keyedelem_rust.go)
		}
		return s.addrLocs(in, s.locs(in.Args[0]))
	case ir.OpAlloc:
		if len(s.eng.sharedFields) > 0 {
			return append(ownRoot, s.sharedCellsStoredIn(v)...)
		}
	case ir.OpFieldLoad:
		cell, shared := s.sharedCellOf(in)
		if shared && !pointerLike(v) {
			return append(ownRoot, cell)
		}
		if pointerLike(v) {
			slots := suffix(s.locs(in.Args[0]), in.IR.Field)
			out := append(suffix(slots, "*"), s.pointees(slots)...)
			if in.IR.Operator == "erased" {
				// stored by code that knew the type only as a parameter: the object is in the slot itself
				out = append(out, slots...)
			}
			if shared {
				out = append(out, cell)
			}
			if in.IR.Field == "value" {
				out = append(out, s.mapEntryValueLocs(in.Args[0])...)
			}
			return out
		}
		if asyncHolder(v) {
			return append(ownRoot, suffix(s.locs(in.Args[0]), in.IR.Field)...)
		}
	case ir.OpIndexLoad:
		if pointerLike(v) {
			return s.elemRefLocs(suffix(s.locs(in.Args[0]), "[]"))
		}
		if asyncHolder(v) {
			return append(ownRoot, s.elemLocs(in, s.locs(in.Args[0]), false)...)
		}
	case ir.OpLoad, ir.OpGlobalLoad:
		if pointerLike(v) {
			slots := s.loadAddr(in)
			return append(suffix(slots, "*"), s.pointees(slots)...)
		}
		if in.Op == ir.OpGlobalLoad && asyncHolder(v) {
			return append(ownRoot, s.loadAddr(in)...)
		}
	case ir.OpConvert:
		switch in.IR.Operator {
		case "change_interface", "make_interface":
		case "slice_to_array_pointer":
			return s.locs(in.Args[0])
		default:
			if pointerLike(v) && pointerLike(in.Args[0]) {
				return s.locs(in.Args[0])
			}
		}
	case ir.OpCopy:
		if asyncHolder(v) && len(in.Args) == 1 && asyncHolder(in.Args[0]) {
			return append(ownRoot, s.locs(in.Args[0])...)
		}
		// A copy of a pointer is the same pointer: what is written through
		// one is read through the other.
		if pointerLike(v) && pointerLike(in.Args[0]) {
			if in.IR.View && in.IR.Elem != 1 {
				// a slice that may start later than its array: the same cells, but its element k is not the element k of
				// them (elemidx.go): Elem is the low bound + 1 when it is a constant (2 and more here)
				return viewLocs(s.locs(in.Args[0]), in.IR.Elem-1)
			}
			return s.locs(in.Args[0])
		}
		if pointerLike(v) {
			return append(ownRoot, s.castLocs(v)...)
		}
	case ir.OpTypeAssert:
		if pointerLike(v) {
			return append(suffix(s.locs(in.Args[0]), "*"), s.assertedSame(v, in.Args[0])...)
		}
	case ir.OpCall:
		if isChanRecv(in) && pointerLike(v) {
			return s.elemRefLocs(suffix(s.locs(in.Args[0]), "[]"))
		}
		if in.Callee.Symbol == symRangeStart && len(in.Args) == 1 {
			// The iterator of a range reads the elements of the ranged value
			// itself: a pointer taken from a step is the one stored in it.
			out := append(ownRoot, s.locs(in.Args[0])...)
			if m := mapValuesOwner(in.Args[0]); m != nil {
				out = append(out, s.locs(m)...)
			}
			return out
		}
		if cells := s.clonedSharedCells(in); len(cells) > 0 {
			return append(ownRoot, cells...)
		}
		if s.heldElemRust() && pointerLike(v) && isHeldElemCall(in) && in.Dsts[0] == v {
			// a pointer that a call took out of a container: the places the container's pointers point to (heldelem.go)
			if ls := s.pointees(ownRoot); len(ls) > 0 {
				ownRoot = append(ownRoot, ls...)
			}
		}
		if i, ok := s.eng.aliasOperand(in); ok && !indexOfMapByConst(in) {
			if s.eng.prog.HasEnv && pointerLike(v) {
				// a Deref of the project's own: its body says which part of the argument it hands back (`&self.0`), where the model
				// would say the whole argument
				if ls := s.retAliasLocs(in, v).locs; len(ls) > 0 {
					return append(ownRoot, ls...)
				}
			}
			// the cell of the values is of the argument that the row names; the key of get_mut is of the map it is called on
			if cell := s.mapAliasCell(in); cell != "" && (i == 0 || s.eng.aliasValueCells[in.Callee.Symbol]) {
				return s.aliasCellLocs(in.Args[i], ownRoot, cell)
			}
			out := s.aliasLocs(v, in.Args[i], ownRoot)
			return append(out, s.aliasRowReferents(in)...)
		}
		if pointerLike(v) {
			ra := s.retAliasLocs(in, v)
			if ra.args != nil {
				return ra.locs // nothing but what was passed (retparam.go)
			}
			ownRoot = append(ownRoot, s.elementResultLocs(in)...)
			if len(ra.locs) > 0 {
				// a function that hands back an object that it was given: the same object, not a copy of it (aliassum.go)
				return append(ownRoot, ra.locs...)
			}
		}
	}
	return ownRoot
}

// elemRefLocs are the locations that a reference read out of the element cells refers to: what a loop over a container and
// a model's row of calls that hands an element to a function both give.
func (s *state) elemRefLocs(slots []Loc) []Loc {
	return append(suffix(slots, "*"), s.elemPointees(slots)...)
}

// aliasLocs are the locations of the result of a call that hands back the
// storage of its argument (a model flow with alias): the result's own, and the
// argument's. An argument that is the address of a local cell (a guard kept in a
// variable, and passed as &mut guard) stands for what was stored in the cell.
func (s *state) aliasLocs(v, arg *sg.Value, own []Loc) []Loc {
	base := s.locs(arg)
	out := append(append([]Loc(nil), own...), base...)
	if s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		out = append(out, s.pointees(suffix(base, "[]"))...)
	}
	return append(out, s.storedInAllocs(base)...)
}

// storedInAllocs are the locations of what was stored in the local cells (allocs) that the locations are the address of.
func (s *state) storedInAllocs(base []Loc) []Loc {
	var out []Loc
	for _, l := range base {
		if l.Path != "" || l.Root.V == nil || l.Root.V.Instr == nil || l.Root.V.Instr.Op != ir.OpAlloc {
			continue
		}
		for _, st := range s.stores {
			for _, a := range s.locs(st.Args[0]) {
				if a == l {
					out = append(out, s.locs(st.Args[1])...)
					break
				}
			}
		}
	}
	return out
}

// loadAddr is where a load reads: the locations of its address operand, or
// of the package variable.
func (s *state) loadAddr(in *sg.Instr) []Loc {
	if in.Op == ir.OpGlobalLoad {
		return s.locs(s.eng.prog.Global(in.IR.Global))
	}
	return s.locs(in.Args[0])
}

// addrLocs are the places of the address that in takes (address_of) from the places of its operand.
func (s *state) addrLocs(in *sg.Instr, base []Loc) []Loc {
	out := base
	for _, st := range in.IR.Path {
		if k, ok := st.ElemNumber(); ok {
			out = elemSegLocs(out, k)
			continue
		}
		if st.Kind == ir.StepIndex && len(in.Args) == 2 {
			if seg := s.indexKeySeg(in); seg != "" {
				out = suffix(out, seg) // the element of a key that a search finds (keyindex.go)
				continue
			}
		}
		for _, seg := range pathSegs([]ir.Step{st}) {
			out = suffix(out, seg)
		}
	}
	return out
}
