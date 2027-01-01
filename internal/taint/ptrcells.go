package taint

import (
	"sort"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Pointers held in cells (ENV-PTR).
//
// A store of a pointer into a cell writes what the pointer points to into the cell's "/*" (store): the
// cell holds a copy of the content, and what is later written through the pointer that is loaded from
// the cell lands in that copy, not in the variable. A closure of Rust that captures a variable by `&mut`
// holds a pointer to it in a field of its environment, and writes through it: the variable never saw
// the write.
//
// So that it does, the cell remembers where the pointer pointed (ptrAlias: the slot -> the locations of
// the pointee), and
//   * the locations of a pointer loaded from the slot are the pointee too (pointees), so a write through
//     it, in this function, goes to the variable as well;
//   * what a callee writes at "<slot>/*..." (a closure called with its environment, a helper given the
//     struct) is written at the pointee as well (mirror, used by applySummary).
//
// The slot's copy stays: the reads of the content still find what was written to the variable (the
// stores are applied again as the variable changes). Only for a program that has closure environments
// (sg.Program.HasEnv: Rust). A struct that is stored whole into another cell (the environment into the
// variable of the closure) takes its slots with it, and a write through a pointer in the copy is a write
// through the pointer in the original (copyOf: `mut f: impl FnMut()` is copied into a slot of the helper,
// and the closure that the helper calls writes into the slot).

// collectPtrStores lists the stores that make ptrAlias. Nothing for a program that has no closure
// environment.
func (s *state) collectPtrStores() {
	s.ptrStores, s.valStores, s.ptrAlias, s.copyOf, s.capAlias, s.sibCells = s.ptrStores[:0], s.valStores[:0], nil, nil, nil, nil
	s.capMade, s.capOfCall = nil, nil
	s.spareAlias, s.elemHeld, s.elemCopies = nil, nil, nil
	s.heldReached = nil
	hasEnv := s.eng.prog.HasEnv
	s.appendCalls = s.appendCalls[:0]
	s.heldCalls = s.heldCalls[:0]
	heldSeed := false
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if !hasEnv && in.Op == ir.OpCall && in.Callee != nil && len(in.Dsts) > 0 && builtinName(in) == "append" && len(in.CallArgs()) > 1 && pointerLike(in.CallArgs()[1]) {
				s.appendCalls = append(s.appendCalls, in)
			}
			if hasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
				if isHeldElemCall(in) {
					s.heldCalls = append(s.heldCalls, in)
				}
				heldSeed = heldSeed || seedsHeldElem(in) || s.seedsRcElem(in)
			}
			var val *sg.Value
			switch in.Op {
			case ir.OpStore:
				val = in.Args[1]
				// (Go: a struct takes its pointers into any cell, `*a = *q`; a pointer only into a variable of the function)
				if !hasEnv && !(s.keepsPointer(val) && (isLocalCell(in.Args[0]) || val.Class == ir.ClassStruct)) {
					continue
				}
			case ir.OpFieldStore:
				val = in.Args[1]
				if !hasEnv && !s.keepsPointer(val) && !erasedParamStore(in) {
					continue
				}
			case ir.OpIndexStore:
				// an object put into a list or a map (Dart): the cell holds a copy of it, and what a callee writes through the
				// element is written to the object as well
				val = in.Args[2]
				if hasEnv && (ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart || !isMutRef(val) && !isHeldStruct(val) && !isBox(val) && !fromAliasCall(s, val)) || !hasEnv && !s.keepsPointer(val) {
					continue
				}
			case ir.OpCall:
				// (Go) a send puts the value into an element of the channel (chanelem.go)
				if hasEnv || !isChanSend(in) || !s.keepsPointer(in.Args[1]) {
					continue
				}
				val = in.Args[1]
			default:
				continue
			}
			if pointerLike(val) || erasedParamStore(in) {
				s.ptrStores = append(s.ptrStores, in)
			} else if holdsPointers(val) {
				s.valStores = append(s.valStores, in)
				if len(ifacePointers(val)) > 0 || len(s.ifaceParams(val)) > 0 {
					// an interface value made of a pointer, or a parameter that the caller may have made of one (Go): the cell
					// holds the pointer too
					s.ptrStores = append(s.ptrStores, in)
				}
			}
		}
	}
	if !heldSeed {
		s.heldCalls = s.heldCalls[:0] // no container of the function holds a pointer
	}
	s.collectAliasCalls()
	s.collectCapMakes()
}

// keepsPointer reports whether a store of the value (Go) is one that the cell may hold a pointer through: a pointer, an interface
// value made of one, or a struct that may hold one (the cell holds a copy of it).
func (s *state) keepsPointer(v *sg.Value) bool {
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		return pointerLike(v)
	}
	return pointerLike(v) || v != nil && (v.Class == ir.ClassStruct && s.mayHoldPointer(v) || len(ifacePointers(v)) > 0 || len(s.ifaceParams(v)) > 0 || len(s.ifaceBoxes(v)) > 0)
}

// isLocalCell reports whether the address is a variable of the function that the closures capture (an Alloc). Go has no
// closure environment (HasEnv is false), but it keeps a variable that a closure captures in such a cell, and a parameter
// that is captured is stored into one (`o` of `func (o *T) f()`): without this, what is written through the pointer that
// is loaded from the cell is written to the copy in the cell, and the summary does not say that the parameter was written
// (no finding, and no uncertainty).
func isLocalCell(addr *sg.Value) bool {
	return addr != nil && addr.Kind == sg.KResult && addr.Instr != nil && addr.Instr.Op == ir.OpAlloc
}

// holdsPointers reports whether a value that is not a pointer can hold one: a struct, a closure's
// environment, a function value, an interface, or a type that the extractor has no class for (a generic
// parameter: `mut f: impl FnMut()`). A number, a bool, a string and a constant cannot.
func holdsPointers(v *sg.Value) bool {
	if v.Kind == sg.KConst || v.Kind == sg.KUndef || v.Kind == sg.KFunc {
		return false
	}
	switch v.Class {
	case ir.ClassStruct, ir.ClassFunc, ir.ClassOther, ir.ClassInterface:
		return true
	}
	return false
}

// storedValue is the value that a store puts into its cell.
func storedValue(in *sg.Instr) *sg.Value {
	if in.Op == ir.OpIndexStore {
		return in.Args[2]
	}
	return in.Args[1]
}

// erasedParamStore says whether the store (Dart) puts a parameter of a type parameter into a field declared of it
// (`Pg(this.n)` with `final T n`): the code of the generic class knows the value as a value, and the caller may hand it an
// object, so the field holds the pointer too (the write through `g.n.a` is a write to the object).
func erasedParamStore(in *sg.Instr) bool {
	return in.Op == ir.OpFieldStore && in.IR.Operator == "erased" && in.Args[1].Kind == sg.KParam
}

// storedTargets are the places that the pointer a store puts into its cell points to: the places of the pointer or of an
// erased parameter, or of the pointers that the interface value was made of.
func (s *state) storedTargets(in *sg.Instr) []Loc {
	v := storedValue(in)
	if pointerLike(v) || erasedParamStore(in) {
		return s.locs(v)
	}
	return s.ifaceReferents(v)
}

// ifaceReferents are the places that the interface value v refers to: what the pointers it was made of point to, and
// what an interface parameter refers to.
func (s *state) ifaceReferents(v *sg.Value) []Loc {
	var out []Loc
	for _, p := range ifacePointers(v) {
		out = append(out, s.locs(p)...)
	}
	// what an interface parameter refers to is below its "/*", as the caller knows it (ifaceTargets)
	for _, p := range s.ifaceParams(v) {
		out = append(out, suffix(s.locs(p), "*")...)
	}
	return out
}

// slotsOf are the cells a store writes into.
func (s *state) slotsOf(in *sg.Instr) []Loc {
	switch in.Op {
	case ir.OpFieldStore:
		return suffix(s.locs(in.Args[0]), in.IR.Field)
	case ir.OpIndexStore:
		return s.elemLocs(in, s.locs(in.Args[0]), true)
	case ir.OpCall:
		if isChanSend(in) {
			return suffix(s.locs(in.Args[0]), "[]")
		}
	}
	return s.locs(in.Args[0])
}

// addAlias records that the cell slot holds a pointer to target, and reports whether that is new.
func (s *state) addAlias(slot, target Loc) bool {
	delete(s.spareAlias, [2]Loc{slot, target}) // said by more than spare entries
	if slot == target {
		return false
	}
	m := s.ptrAlias[slot]
	if m == nil {
		if s.ptrAlias == nil {
			s.ptrAlias = map[Loc]map[Loc]struct{}{}
		}
		m = map[Loc]struct{}{}
		s.ptrAlias[slot] = m
	}
	if _, ok := m[target]; ok {
		return false
	}
	m[target] = struct{}{}
	s.heldReached = nil
	return true
}

// addSpareAlias is addAlias for a spare entry of a callee. A pair that nothing else says keeps the rank in the summary of this
// function (slotAliasOuts): else the callers of its callers would take it for an alias that pushes their own out (boundAliases).
// The order in which the pair is said does not matter: the lowest rank stays, and addAlias takes the mark off.
func (s *state) addSpareAlias(slot, target Loc, rank spareRank) bool {
	key := [2]Loc{slot, target}
	if _, known := s.ptrAlias[slot][target]; known {
		if old, spare := s.spareAlias[key]; spare {
			s.spareAlias[key] = min(old, rank)
		}
		return false
	}
	if !s.addAlias(slot, target) {
		return false
	}
	if s.spareAlias == nil {
		s.spareAlias = map[[2]Loc]spareRank{}
	}
	s.spareAlias[key] = rank
	return true
}

func (s *state) addCopy(dst, src Loc) bool {
	if dst == src {
		return false
	}
	for _, x := range s.copyOf[dst] {
		if x == src {
			return false
		}
	}
	if s.copyOf == nil {
		s.copyOf = map[Loc][]Loc{}
	}
	s.copyOf[dst] = append(s.copyOf[dst], src)
	s.heldReached = nil
	return true
}

// aliasCheckEvery is how many steps of the loops of buildPtrAlias pass between two looks at the clock.
const aliasCheckEvery = 4096

// buildPtrAlias adds what the stores say to ptrAlias, from the locations known now. It reports whether
// something was added (prepareLocs goes on until nothing is), and whether it was done before limit: the
// loops count their steps and look at the clock now and then, like the rest of the function's analysis
// (-timeout, -func-timeout).
func (s *state) buildPtrAlias(limit time.Time) (changed, inTime bool) {
	if len(s.ptrStores) == 0 && len(s.appendCalls) == 0 && len(s.valStores) == 0 && len(s.capMakes) == 0 && len(s.aliasCalls) == 0 && len(s.funcLoads) == 0 && len(s.mapLists) == 0 && len(s.heldCalls) == 0 {
		return false, true
	}
	steps := 0
	if c, ok := s.callAliases(limit); !ok {
		return changed, false
	} else if c {
		changed = true
	}
	if s.loadCopies() {
		changed = true
	}
	if s.mapListAliases() {
		changed = true
	}
	// the steps of the closure values that hold a variable captured by reference (capcells.go)
	s.capAliases(func(seg string, t Loc) {
		if s.addMadeCapAlias(seg, t) {
			changed = true
		}
	})
	for _, in := range s.valStores {
		// a value that is not a pointer is stored whole (a struct, a closure's environment): what is
		// written through a pointer inside the copy is written through the pointer inside the original
		srcs := s.locs(storedValue(in))
		if len(srcs) == 0 {
			continue
		}
		for _, d := range s.slotsOf(in) {
			for _, src := range srcs {
				if steps++; steps%aliasCheckEvery == 0 && s.after(limit) {
					return changed, false
				}
				if s.addCopy(d, src) {
					changed = true
				}
			}
		}
	}
	// append(xs, ys...): the pointers held in the elements of both, and in what is inside them (a field of a struct
	// element), are held in the elements of the result, which are copies of those of both: the walk of the copies
	// (heldReach) finds what an element that is a copy of a variable holds (`append(xs, T{p})`)
	for _, in := range s.appendCalls {
		args := in.CallArgs()
		dsts := suffix(s.locs(in.Dsts[0]), "[]")
		for _, a := range args[:2] {
			for _, src := range suffix(s.locs(a), "[]") {
				grew, ok := s.copySlotAliases(src, func() []Loc { return dsts }, &steps, limit)
				changed = changed || grew
				if !ok {
					return changed, false
				}
				if s.elemsCarryPointer(a.Type) {
					for _, d := range dsts {
						if s.addCopy(d, src) {
							changed = true
						}
					}
				}
			}
		}
	}
	for _, in := range s.ptrStores {
		targets := s.storedTargets(in)
		if len(targets) == 0 {
			continue
		}
		for _, slot := range s.slotsOf(in) {
			for _, t := range targets {
				if steps++; steps%aliasCheckEvery == 0 && s.after(limit) {
					return changed, false
				}
				if s.addAlias(slot, t) {
					changed = true
				}
			}
		}
	}
	// a struct stored whole into a cell: the slots inside it are inside the copy
	for len(s.ptrAlias) > 0 || len(s.heldCalls) > 0 || len(s.sibCells) > 0 {
		grew := s.heldElemAliases()
		for _, in := range s.valStores {
			srcs := s.copySources(in)
			if len(srcs) == 0 {
				continue
			}
			var dsts []Loc
			slots := func() []Loc {
				if dsts == nil {
					dsts = s.slotsOf(in)
				}
				return dsts
			}
			for _, src := range srcs {
				g, ok := s.copySlotAliases(src, slots, &steps, limit)
				grew = grew || g
				if !ok {
					return changed || grew, false
				}
				if s.copySiblings(src, &dsts, in) {
					grew = true
				}
			}
		}
		if !grew {
			break
		}
		changed = true
	}
	return changed, true
}

// pointees are the locations that the pointers held in these cells point to. Past a limit (pastLimit) it
// gives what it has so far.
func (s *state) pointees(slots []Loc) []Loc {
	if len(s.ptrAlias) == 0 && len(s.copyOf) == 0 {
		return nil
	}
	var out []Loc
	for _, sl := range slots {
		if s.pastLimit() {
			break
		}
		out = append(out, s.pairValueAliases(sl)...)
		for t := range s.ptrAlias[sl] {
			out = append(out, t)
		}
		out = append(out, s.heldCopyPointees(sl)...)
		if s.heldElemRust() && len(s.heldCalls) > 0 {
			// the payload of an Option or a Result that a call took out of a container holds what the container holds
			for _, sfx := range payloadSteps {
				if strings.HasSuffix(sl.Path, sfx) {
					for t := range s.ptrAlias[Loc{sl.Root, strings.TrimSuffix(sl.Path, sfx)}] {
						out = append(out, t)
					}
				}
			}
		}
	}
	// many slots point to the same places: a place is taken once before the sort, which is the costly part
	out = distinctLocs(out)
	sort.Slice(out, func(i, j int) bool { return s.lessLoc(out[i], out[j]) })
	return out
}

// copiedPointees are the pointees of the slots that only the copies of their cells say (heldCopyPointees): pointees without
// what ptrAlias says of a slot itself.
func (s *state) copiedPointees(slots []Loc) []Loc {
	var out []Loc
	for _, sl := range slots {
		if s.pastLimit() {
			break
		}
		out = append(out, s.heldCopyPointees(sl)...)
	}
	out = distinctLocs(out)
	sort.Slice(out, func(i, j int) bool { return s.lessLoc(out[i], out[j]) })
	return out
}

// mirror are the cells that a write at l is also a write at: the pointee of a pointer that is held on the
// way (l is "<slot>/*<rest>", and the pointer in <slot> points to t: then t<rest>).
func (s *state) mirror(l Loc, cutNames []string, ptrCut bool) []Loc {
	if len(s.ptrAlias) == 0 && len(s.copyOf) == 0 && len(s.capAlias) == 0 {
		return nil
	}
	var out []Loc
	seen := map[Loc]bool{l: true}
	work := []Loc{l}
	for len(work) > 0 && len(seen) < 64 {
		c := work[len(work)-1]
		work = work[:len(work)-1]
		p := c.Path
		if len(s.capAlias) > 0 {
			// the step of a variable that a closure captured by reference (capcells.go)
			s.capMirror(c, func(nl Loc) {
				if !seen[nl] {
					seen[nl] = true
					out = append(out, nl)
					work = append(work, nl)
				}
			})
		}
		s.capCutMirror(c, cutNames, func(nl Loc) {
			if !seen[nl] {
				seen[nl] = true
				out = append(out, nl)
				work = append(work, nl)
			}
		})
		if ptrCut {
			s.ptrCutMirror(c, cutNames, func(nl Loc) {
				if !seen[nl] {
					seen[nl] = true
					out = append(out, nl)
					work = append(work, nl)
				}
			})
		}
		if s.heldElemRust() {
			// an element that `iter_mut` hands out (the payload of the Option that `next` returns, followed) is the element of the container
			// whose own cell stands for its elements (heldelem.go): the write is to the cell of the container, where its pointers are held
			for _, nl := range s.elemOfIter(c) {
				if !seen[nl] {
					seen[nl] = true
					out = append(out, nl)
					work = append(work, nl)
				}
			}
		}
		for i := 0; i+2 <= len(p); i++ {
			if p[i] != '/' || p[i+1] != '*' || (i+2 < len(p) && p[i+2] != '/') {
				continue
			}
			slots := []Loc{{c.Root, p[:i]}}
			if w := wildIdx(p[:i]); w != p[:i] && s.heldElemRust() {
				// a pointer that a field of a constant element holds is the one that the field of any element holds (heldelem.go)
				slots = append(slots, Loc{c.Root, w})
			}
			for _, sl := range slots {
				// sorted: the loop stops at 64 cells, so which cells it reaches must not depend on the map order
				for _, t := range sortedLocs(s.ptrAlias[sl]) {
					nl := Loc{t.Root, t.Path + p[i+2:]}
					if !seen[nl] {
						seen[nl] = true
						out = append(out, nl)
						work = append(work, nl)
					}
				}
			}
		}
		// a struct that was copied: a write through a pointer in the copy is a write through the pointer in
		// the original. A write through a captured pointer (a cap segment) is one too: a struct that holds a
		// function value that was copied holds the same closure, which writes to the same object.
		if len(s.copyOf) > 0 {
			for i := 0; i <= len(p); i++ {
				if i < len(p) && p[i] != '/' {
					continue
				}
				rest := p[i:]
				if !throughPointer(rest) && !hasCapSeg(rest) {
					continue
				}
				for _, src := range s.copyOf[Loc{c.Root, p[:i]}] {
					nl := Loc{src.Root, src.Path + rest}
					if !seen[nl] {
						seen[nl] = true
						out = append(out, nl)
						work = append(work, nl)
					}
				}
			}
		}
	}
	if len(work) > 0 {
		s.eng.noteMirrorCut(s.fn) // the cells in work are not followed further
	}
	sort.Slice(out, func(i, j int) bool { return s.lessLoc(out[i], out[j]) })
	return out
}

// throughPointer reports whether the path has a step that follows a pointer ("/*" as a whole step).
func throughPointer(p string) bool {
	for i := 0; i+2 <= len(p); i++ {
		if p[i] == '/' && p[i+1] == '*' && (i+2 == len(p) || p[i+2] == '/') {
			return true
		}
	}
	return false
}

// pointerAliasDetail is the text of the note on a hop that went through the approximation of a write via a
// pointer (ptrAlias, copyOf).
const pointerAliasDetail = "this step goes through a write or a read via a pointer that rivus approximates by aliasing: the " +
	"pointer held in a cell is taken to point to the places it was stored from, whichever of them it points to at run time. " +
	"The flow may not exist; read the step and check that the pointer really points to that variable here"

func (s *state) aliasNote(pos ir.Pos) *Uncertainty {
	return s.pathNote(KindPointerAlias, pointerAliasDetail, pos)
}

// ptrAliasLocs are the locations of the pointer v that are there only because of ptrAlias (the pointee of a
// pointer loaded from a cell): the ones that a pointer the cell does not have would not reach. Nothing when
// the function has no ptrAlias.
func (s *state) ptrAliasLocs(v *sg.Value) map[Loc]bool {
	if (len(s.ptrAlias) == 0 && len(s.aliasCalls) == 0) || v == nil { // aliasCalls: a call may hand back an argument (retAliasLocs)
		return nil
	}
	return s.onlyAlias(v, map[*sg.Value]bool{}, false)
}

// onlyAlias are the places of v that are there only because of ptrAlias. With deep, the mark stays on what is made from
// such a place (the address of a field or of an element of it, and what a read of it gives): splitBase is the one place
// that hands it from an operand to what is made from it.
func (s *state) onlyAlias(v *sg.Value, seen map[*sg.Value]bool, deep bool) map[Loc]bool {
	alias, direct := map[Loc]bool{}, map[Loc]bool{}
	s.splitAlias(v, alias, direct, seen, deep)
	for l := range direct {
		delete(alias, l)
	}
	if len(alias) == 0 {
		return nil
	}
	return alias
}

// splitBase splits the places of the operand v of a read or of an address. Without deep, or where nothing of v is there
// only because of ptrAlias, all of them are direct.
func (s *state) splitBase(v *sg.Value, seen map[*sg.Value]bool, deep bool) (via, direct []Loc) {
	all := s.locs(v)
	if !deep {
		return nil, all
	}
	only := s.onlyAlias(v, seen, deep)
	if len(only) == 0 {
		return nil, all
	}
	for _, l := range all {
		if !only[l] {
			direct = append(direct, l)
		}
	}
	for l := range only {
		via = append(via, l)
	}
	sort.Slice(via, func(i, j int) bool { return s.lessLoc(via[i], via[j]) })
	return via, direct
}

func (s *state) addSplit(m map[Loc]bool, ls []Loc) {
	for _, l := range ls {
		l.Path, _ = s.trunc(l.Path, s.eng.opts.K)
		m[l] = true
	}
}

// splitRead splits what is read from the slot seg of an operand (base are its direct places, via the others): held says
// where the pointer in a slot points to by ptrAlias, and the "/*" of a slot is direct where the slot itself is.
func (s *state) splitRead(base, via []Loc, seg string, held func([]Loc) []Loc, alias, direct map[Loc]bool) {
	if seg != "" {
		base, via = suffix(base, seg), suffix(via, seg)
	}
	s.addSplit(direct, suffix(base, "*"))
	s.addSplit(alias, held(base))
	s.addSplit(alias, suffix(via, "*"))
	s.addSplit(alias, held(via))
}

func (s *state) splitAlias(v *sg.Value, alias, direct map[Loc]bool, seen map[*sg.Value]bool, deep bool) {
	add := s.addSplit
	in := v.Instr
	if in != nil && !seen[v] && pointerLike(v) && len(in.Dsts) == 3 && in.Dsts[2] == v && in.Op == ir.OpCall && in.Callee != nil &&
		(in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS) && len(in.Args) >= 1 {
		// the value of a range step: the pointee that the element cell holds is there only because of ptrAlias (elemPointees)
		seen[v] = true
		via, base := s.splitBase(in.Args[0], seen, deep)
		s.splitRead(base, via, "[]", s.elemPointees, alias, direct)
		return
	}
	if in != nil && !seen[v] && pointerLike(v) && in.Op == ir.OpCall && len(in.Dsts) > 0 && in.Dsts[0] != v {
		// a later result that the function hands back as an argument (computeLocsOwn): the places of the argument are there only
		// because of ptrAlias, as for the first result
		if ls := s.retAliasLocs(in, v).locs; len(ls) > 0 {
			seen[v] = true
			add(direct, []Loc{{own(v), ""}})
			add(alias, ls)
			return
		}
	}
	if in == nil || seen[v] || len(in.Dsts) == 0 || in.Dsts[0] != v {
		add(direct, s.locs(v))
		return
	}
	seen[v] = true
	switch {
	case (in.Op == ir.OpIndexLoad || isChanRecv(in)) && pointerLike(v):
		via, base := s.splitBase(in.Args[0], seen, deep)
		s.splitRead(base, via, "[]", s.elemPointees, alias, direct)
	case in.Op == ir.OpCall && pointerLike(v) && len(s.elementResultSlots(in)) > 0:
		// an element that a call hands out: the objects that were put into the container are there only because of ptrAlias
		slots := s.elementResultSlots(in)
		add(direct, []Loc{{own(v), ""}})
		add(direct, suffix(slots, "*"))
		add(alias, s.elemPointees(slots))
		add(alias, s.retAliasLocs(in, v).locs)
	case in.Op == ir.OpCall && in.Callee != nil && pointerLike(v) && len(s.retAliasLocs(in, v).locs) > 0 && !s.hasAliasArg(in):
		// a function that hands back an object that it was given: the places of the argument are there only because of ptrAlias
		ra := s.retAliasLocs(in, v)
		if ra.args != nil {
			for _, arg := range ra.args {
				s.splitAlias(arg, alias, direct, seen, deep) // the result is the argument: what is known of it is known of the result
			}
			return
		}
		add(direct, []Loc{{own(v), ""}})
		add(alias, ra.locs)
	case in.Op == sg.OpPhi && pointerLike(v):
		for _, e := range in.Args {
			s.splitAlias(e, alias, direct, seen, deep)
		}
	case in.Op == ir.OpFieldLoad && pointerLike(v):
		via, base := s.splitBase(in.Args[0], seen, deep)
		s.splitRead(base, via, in.IR.Field, s.pointees, alias, direct)
	case in.Op == ir.OpGlobalLoad && pointerLike(v):
		s.splitRead(s.loadAddr(in), nil, "", s.pointees, alias, direct)
	case in.Op == ir.OpLoad && pointerLike(v):
		via, base := s.splitBase(in.Args[0], seen, deep) // loadAddr
		s.splitRead(base, via, "", s.pointees, alias, direct)
	case in.Op == ir.OpAddrOf && deep && in.IR.Global == "" && len(in.Args) > 0:
		via, base := s.splitBase(in.Args[0], seen, deep)
		if len(via) == 0 {
			add(direct, s.locs(v))
			return
		}
		add(direct, s.addrLocs(in, base))
		add(alias, s.addrLocs(in, via))
	case in.Op == ir.OpCopy && pointerLike(v) && pointerLike(in.Args[0]):
		s.splitAlias(in.Args[0], alias, direct, seen, deep)
	case in.Op == ir.OpConvert && pointerLike(v) && pointerLike(in.Args[0]) &&
		in.IR.Operator != "change_interface" && in.IR.Operator != "make_interface":
		s.splitAlias(in.Args[0], alias, direct, seen, deep)
	default:
		add(direct, s.locs(v))
	}
}

// hasAliasArg says whether the call is one of the symbols whose result is an alias of an argument (computeLocs reads that before retAliasLocs).
func (s *state) hasAliasArg(in *sg.Instr) bool {
	return in.Callee.Symbol == symRangeStart || s.isAliasCall(in)
}

// markAliased returns the locations of ls that are in the set, and the ones that are not.
func markAliased(ls []Loc, set map[Loc]bool) (via, plain []Loc) {
	for _, l := range ls {
		if set[l] {
			via = append(via, l)
		} else {
			plain = append(plain, l)
		}
	}
	return via, plain
}

// copyLocsAlias is copyLocsNoted for a copy where some of the source or of the destination locations are
// there only because of ptrAlias (srcAlias, dstAlias): the hops that read or write them carry the
// pointer_alias note.
func (s *state) copyLocsAlias(src, dst []Loc, srcAlias, dstAlias map[Loc]bool, kind string, in *sg.Instr, note *Uncertainty) {
	s.copyLocsReached(src, dst, srcAlias, dstAlias, nil, kind, in, note)
}

// copyLocsReached is copyLocsAlias where the hops to the destinations of told (none of them in dstAlias) have the
// pointer_alias note that only tells.
func (s *state) copyLocsReached(src, dst []Loc, srcAlias, dstAlias, told map[Loc]bool, kind string, in *sg.Instr, note *Uncertainty) {
	if len(srcAlias) == 0 && len(dstAlias) == 0 {
		s.copyLocsTold(src, dst, kind, in, note, told)
		return
	}
	srcVia, srcPlain := markAliased(src, srcAlias)
	dstVia, dstPlain := markAliased(dst, dstAlias)
	s.copyLocsTold(srcPlain, dstPlain, kind, in, note, told)
	an := s.aliasNote(in.Pos)
	if note == nil {
		s.copyLocsNoted(srcVia, dstPlain, kind, in, an)
		s.copyLocsNoted(srcPlain, dstVia, kind, in, an)
		s.copyLocsNoted(srcVia, dstVia, kind, in, an)
		return
	}
	for _, p := range [][2][]Loc{{srcVia, dstPlain}, {srcPlain, dstVia}, {srcVia, dstVia}} {
		if len(p[0]) == 0 || len(p[1]) == 0 {
			continue
		}
		if len(s.opaque) > 0 {
			s.carryOpaque(p[0], p[1])
		}
		base := s.whyFn(in, kind)
		for _, d := range p[1] {
			for _, sl := range p[0] {
				s.copyLoc(sl, d, func(f found) *why {
					w := base(f)
					w.setNotes(appendNote(appendNote(w.notes(), note), an))
					return w
				})
			}
		}
	}
}

// withAliasNote is the hop with the pointer_alias note added (a copy: the hop is shared with the other
// destinations of the write).
func (s *state) withAliasNote(w *why, pos ir.Pos) *why {
	c := *w
	c.rare = w.copyRare()
	c.setNotes(appendNote(c.notes(), s.aliasNote(pos)))
	return &c
}

// pairSteps are the paths of the value of a pair that an iterator over a map hands out inside the Option that `next` returns
// (`for (_, v) in m.iter_mut()`), and of the same pair one pair deeper, when `enumerate` wrapped it as (index, (key, value))
// (`for (_, (_, v)) in m.iter_mut().enumerate()`). Each is the step of the Option's payload, then the pair's fields down to the value.
var pairSteps = []string{"/Some.0/1", "/Some.0/1/1"}

// pairValueAliases are the places that the pointer in the slot of such a value points to, when the Option was stored whole into
// its variable: `next` hands out an alias of the container (its iterator's storage), and the Option is a copy of it (copyOf), so the
// pair's value is the "<step>/*" of that storage, and a write through it is a write to the container's values (what a read of
// a key finds: elemViews).
// The Option of values_mut holds one pointer and gets this from ptrAlias; a pair is a struct, so the copy is what says it.
func (s *state) pairValueAliases(slot Loc) []Loc {
	var out []Loc
	for _, step := range pairSteps {
		if !strings.HasSuffix(slot.Path, step) {
			continue
		}
		for _, src := range s.copyOf[Loc{slot.Root, strings.TrimSuffix(slot.Path, step)}] {
			out = append(out, Loc{src.Root, pathJoin(src.Path, strings.TrimPrefix(step, "/")+"/*")})
		}
	}
	return out
}

// copySlotAliases says of a copy of the cell src to the cells that dsts gives (asked only when there is something to say)
// that the slots inside the copy hold the pointers that those inside src hold. It counts its steps in steps for the look at
// the clock (aliasCheckEvery), and reports whether something was added and whether it was done before limit.
func (s *state) copySlotAliases(src Loc, dsts func() []Loc, steps *int, limit time.Time) (grew, inTime bool) {
	for slot, ts := range s.ptrAlias {
		if *steps++; *steps%aliasCheckEvery == 0 && s.after(limit) {
			return grew, false
		}
		if slot.Root != src.Root || !pathHasPrefix(slot.Path, src.Path) {
			continue
		}
		for _, d := range dsts() {
			nk := Loc{d.Root, d.Path + slot.Path[len(src.Path):]}
			for t := range ts {
				if *steps++; *steps%aliasCheckEvery == 0 && s.after(limit) {
					return grew, false
				}
				if s.addAlias(nk, t) {
					grew = true
				}
			}
		}
	}
	return grew, true
}
