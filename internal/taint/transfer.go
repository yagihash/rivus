package taint

import (
	"maps"
	"sync/atomic"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// clockEvery is how many steps of one instruction's work pass between two looks at the clock.
const clockEvery = 16

// outOfTime says whether the clock of this analysis (-func-timeout, -timeout) has passed, or the run was told to stop. One call instruction can
// apply a summary of hundreds of thousands of elements, so the clock is looked at inside that work too, not only
// between instructions; the work then stops and analyze ends the function the way it does at the clock between
// instructions (a result that is missing flows, said by func_timeouts / run_timeouts).
func (s *state) outOfTime() bool {
	if s.timeUp {
		return true
	}
	if s.limit.IsZero() {
		return false
	}
	if s.clock++; s.clock%clockEvery == 0 && s.after(s.limit) {
		s.timeUp = true
	}
	return s.timeUp
}

// analyze runs the function-local analysis to a fixed point.
func (s *state) analyze() {
	limit := now().Add(s.funcTimeout())
	timeLimit := degFuncTimeout
	if !s.notAfter.IsZero() && s.notAfter.Before(limit) {
		limit = s.notAfter // a second analysis of the same function spends what the first left, not a time of its own
	}
	if d := s.eng.deadline; !d.IsZero() && d.Before(limit) {
		limit = d
		timeLimit = degRunTimeout
	}
	s.limit, s.timeLimit = limit, timeLimit
	if !s.prepareLocs(limit) {
		s.exceeded, s.exceededBy = true, s.timeLimit
		return
	}
	s.findUnfixed()
	s.initOrder()
	s.seed()
	s.seedSpec()
	s.seedResults()
	// A mark gets lower one copy in a pass. A function that is left before its fixed point (the pass limit, the budget, a
	// clock) may hold one that is still too high, so it gives no marks (dropMarks).
	// Set first and taken back at the fixed point, not by a deferred closure: one that holds s adds much work to rivus's
	// analysis of itself.
	stale := s.staleMarks
	s.staleMarks = true
	// forMarks: the pass is made only to hand on a mark that got lower, so it says nothing that the passes before did not
	forMarks := false
	for iter := 0; iter < 50; iter++ {
		s.changed, s.lowered = false, false
		chars, numbers := s.charCount, s.numericCount
		for _, b := range s.fn.Blocks {
			if s.ruledOut(b) {
				continue // an arm that the constants given to the parameters cannot reach (funcspec_branch.go)
			}
			for _, in := range b.Instrs {
				if s.adds-s.uncheckedAdds > s.eng.opts.Budget {
					s.exceeded, s.exceededBy = true, degBudget
					return
				}
				// every instruction: one can cost seconds, so a look every few of them lets the clock run far past the limit
				if s.timeUp || s.after(limit) {
					s.exceeded, s.exceededBy = true, s.timeLimit
					return
				}
				if s.order != nil {
					s.order.cur = in
				}
				s.transfer(in)
				if s.order != nil {
					s.order.cur = nil
				}
			}
		}
		if s.timeUp {
			// the clock stopped the work inside the last instruction (outOfTime): the summaries it applied are partial, so this is not a
			// result that reached its fixed point
			s.exceeded, s.exceededBy = true, s.timeLimit
			return
		}
		if forMarks && !s.changed {
			s.charCount, s.numericCount = chars, numbers // the counts are of each attempt to add: these were counted
		}
		forMarks = !s.changed && s.lowered
		if !s.changed && !s.lowered {
			s.unboundCaptures()
			s.unfilledReads()
			s.lostWrites()
			s.sayUnknownDests()
			s.staleMarks = stale
			return
		}
	}
	if s.timeUp {
		s.exceeded, s.exceededBy = true, s.timeLimit
		return
	}
	if !forMarks {
		s.eng.noteNotConverged(s.fn)
	}
	s.unboundCaptures()
	s.unfilledReads()
	s.lostWrites()
	s.sayUnknownDests()
}

// seed gives every parameter its symbolic taint, and the real taint of
// param_type sources.
func (s *state) seed() {
	idx := 0
	for _, p := range s.fn.Params {
		s.seedParam(p, idx)
		idx++
	}
	for _, p := range s.fn.FreeVars {
		s.seedParam(p, idx)
		idx++
	}
}

// paramAt is the root of the parameter that a symbolic element numbers idx (the receiver first, then the free variables, as
// seedParam is called), unknownRoot when the function has no such parameter.
func (s *state) paramAt(idx int) Root {
	switch n := len(s.fn.Params); {
	case idx >= 0 && idx < n:
		return own(s.fn.Params[idx])
	case idx >= n && idx-n < len(s.fn.FreeVars):
		return own(s.fn.FreeVars[idx-n])
	}
	return unknownRoot
}

func (s *state) seedParam(v *sg.Value, idx int) {
	r := own(v)
	s.paramRoot[r] = idx
	seed := ParamElem(idx, "")
	if s.eng.opts.CharTaint && s.numericRoot(r) {
		seed = seed.WithChar(true) // a number that a character may be passed as: what the callee does with it is followed
	}
	s.add(Loc{r, ""}, seed, s.origin(v.Pos, "param"))
	if v.Kind == sg.KParam {
		for _, site := range s.eng.sites.ByIRParam[sites.IRParam{Func: s.fn.IR.ID, Index: idx}] {
			s.addSource(Loc{r, ""}, site, site.Src, v.Type, s.origin(v.Pos, "source: parameter "+site.Symbol))
		}
	}
}

func isComparison(op string) bool {
	switch op {
	case "==", "!=", "<", "<=", ">", ">=", "is", "is!":
		return true
	}
	return false
}

func (s *state) transfer(in *sg.Instr) {
	defer s.followInstr(in)()
	if s.walkers != nil && s.walkedStore(in) {
		s.walkedWrite = true
		defer func() { s.walkedWrite = false }()
	}
	switch in.Op {
	case sg.OpPhi:
		dst := in.Dsts[0]
		if pointerLike(dst) {
			return
		}
		preds := in.Block.Preds
		for i, e := range in.Args {
			if s.deadOperand(in, i) {
				continue
			}
			var gs []Guard
			if i < len(preds) {
				gs = s.edgeGuards(preds[i], in.Block)
			}
			s.copyLocsGuarded(s.locs(e), []Loc{{own(dst), ""}}, "phi", in, gs)
		}

	case ir.OpLoad, ir.OpGlobalLoad:
		dst := in.Dsts[0]
		if pointerLike(dst) {
			return
		}
		src := s.loadAddr(in)
		var al map[Loc]bool
		if in.Op == ir.OpLoad {
			al = s.ptrAliasLocs(in.Args[0])
			defer s.dropIncoming(in, src, al)() // a parameter's place that a store overwrote before this read (strongparam.go)
			if s.order != nil {
				s.order.readAt = in // the load does not see what is written to a cell of the function only after it (cellorder.go)
				defer func() { s.order.readAt = nil }()
			}
		}
		note := s.globalNote(src, in.Pos)
		if note == nil && in.Op == ir.OpLoad {
			note = s.indexModelReadNote(in, src)
		}
		s.copyLocsAlias(s.cellSrc(dst, src), []Loc{{own(dst), ""}}, al, nil, "load", in, note)

	case ir.OpBinop:
		// A comparison makes a bool. Without -numeric-taint a bool is not followed (add stops at it), so nothing is put here; with
		// it, the bool carries what its operands carry: Rust turns it into a number (`(a < b) as i64`), a value that Go and Dart
		// reach by a branch (an implicit flow) and that a branch alone does not need.
		if isComparison(in.IR.Operator) && !s.eng.opts.NumericTaint {
			return
		}
		fs := append(s.flatten(s.locs(in.Args[0])), s.flatten(s.locs(in.Args[1]))...)
		s.put(Loc{own(in.Dsts[0]), ""}, fs, s.whyFn(in, "operation"))

	case ir.OpUnop:
		s.put(Loc{own(in.Dsts[0]), ""}, s.flatten(s.locs(in.Args[0])), s.whyFn(in, "unary operation"))

	case ir.OpConvert:
		s.convert(in)

	case ir.OpTypeAssert:
		dst := in.Dsts[0]
		if len(in.Dsts) == 1 && pointerLike(dst) {
			return
		}
		s.loadInto(in, Loc{own(dst), ""}, s.locs(in.Args[0]), pointerLike(dst), "type assertion", nil)

	case ir.OpCopy:
		dst, x := in.Dsts[0], in.Args[0]
		if in.IR.View {
			if pointerLike(dst) && pointerLike(x) {
				return
			}
			s.copyLocs(s.locs(x), []Loc{{own(dst), ""}}, "slice", in)
			return
		}
		if pointerLike(dst) && pointerLike(x) {
			return // the same pointer
		}
		s.copyLocs(s.locs(x), []Loc{{own(dst), ""}}, "copy", in)

	case ir.OpFieldLoad:
		s.noteUncalled(in)
		dst := in.Dsts[0]
		base := s.locs(in.Args[0])
		field := in.IR.Field
		s.fieldSources(in, base, field)
		if pointerLike(dst) {
			return
		}
		var src []Loc
		var al map[Loc]bool
		for i, f := range s.eng.kindTags().loadedFields(in) { // the field, and the tagged cells of it (kindtag.go)
			src = append(src, suffix(base, f)...)
			if more := s.aliasSuffix(in.Args[0], f); i == 0 {
				al = more
			} else {
				maps.Copy(al, more)
			}
		}
		if cells := s.keyedReadLocs(in); cells != nil {
			src, al = cells, nil // the element of the key that a branch decided (keyedelem.go)
		}
		if in.IR.Operator == "erased" {
			src = append(src, suffix(src, "*")...) // stored as a reference by code that knew the type argument
		}
		src = s.cellSrc(dst, src)
		if readsDynamicElem(in) { // the value may be a collection: the getter hands out an element of it, too
			src = append(src, s.elemSrc(dst, s.takenSlots(in, dst))...)
		}
		defer s.dropIncoming(in, src, al)() // as for a load (strongparam.go)
		if s.order != nil {
			s.order.readAt = in // as for a load (cellorder.go)
			defer func() { s.order.readAt = nil }()
		}
		if in.IR.Folded {
			s.copyLocsAlias(src, []Loc{{own(dst), ""}}, al, nil, "load", in, s.globalNote(src, in.Pos))
		} else {
			s.copyLocsAlias(src, []Loc{{own(dst), ""}}, al, nil, "read field", in, nil)
		}

	case ir.OpFieldStore:
		s.noteUncalled(in)
		base := s.locs(in.Args[0])
		field := in.IR.Field
		s.fieldSources(in, base, field)
		s.fieldWriteSinks(in)
		s.noteUnresolvedExit(in)
		s.noteElemPtrStore(in)
		s.noteUnknownStore(in)
		stored := s.storedField(in)
		s.storeAlias(in, suffix(s.writeLocs(in.Args[0]), stored), in.Args[1], s.reachSuffix(in.Args[0], stored))

	case ir.OpAddrOf:
		if in.IR.Global != "" || len(in.IR.Path) == 0 || in.IR.Path[0].Kind != ir.StepField {
			return
		}
		s.fieldSources(in, s.locs(in.Args[0]), in.IR.Path[0].Field)

	case ir.OpIndexLoad:
		if len(in.Args) == 2 && isRangeIndex(in.Args[1]) {
			defer s.seqFor(in, false)() // the element a range over a slice or an array reads
		}
		dst := in.Dsts[0]
		src := s.elemLocs(in, s.locs(in.Args[0]), pointerLike(dst))
		if s.order == nil && in.IR.Keyed && in.IR.Elem > 0 && s.hasDeletedMap() && mayBeDeletedMap(in.Args[0], map[*sg.Value]bool{}) {
			src = suffix(s.locs(in.Args[0]), "[]") // no order here: a deleted key is not taken out of its cell (nodelete.go)
		}
		if s.order != nil && in.IR.Keyed && in.IR.Elem > 0 && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
			s.order.readAt = in // the lookup of a key that has a cell of its own does not see what was written over (strong.go)
			defer func() { s.order.readAt = nil }()
		}
		if s.eng.opts.CharTaint {
			s.tableLookup(in)
		}
		if in.IR.CharRead && s.eng.opts.CharTaint {
			s.markChar = true // what the extractor says (ir.Instr.CharRead): the value is one character of the text
			defer func() { s.markChar = false }()
		}
		src = s.elemSrc(dst, src)
		switch {
		case in.IR.Keyed:
			s.loadInto(in, Loc{own(dst), ""}, src, pointerLike(dst), "read element", s.globalNote(src, in.Pos))
		case in.IR.Folded:
			if pointerLike(dst) {
				return
			}
			s.copyLocsNoted(src, []Loc{{own(dst), ""}}, "load", in, s.globalNote(src, in.Pos))
		default:
			if pointerLike(dst) {
				return
			}
			s.copyLocs(src, []Loc{{own(dst), ""}}, "read element", in)
		}

	case ir.OpIndexStore:
		if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
			defer s.seqFor(in, true)() // a Dart collection that is written to, and a `yield` (seqmark.go)
		}
		s.noteUnknownStore(in)
		base := s.writeLocs(in.Args[0])
		alias := s.addWriteAlias(nil, in.Args[0]) // a slice's element as well as a map's: both are written through what holds them
		if in.IR.Keyed {
			for _, l := range base {
				d, hop := Loc{l.Root, pathJoin(l.Path, "[k]")}, s.whyFn(in, "map key")
				s.put(d, s.flatten(s.locs(in.Args[1])), func(f found) *why { return s.aliasHop(alias, d, hop(f), in.Pos) })
			}
			// the value: a constant key that has a cell of its own (goir/mapelem.go) is written there, any other key to "[]"
		}
		dst := s.keyedStoreLocs(in, base) // a literal element that has a constant key (keyedelem.go)
		if dst == nil {
			dst = s.elemLocs(in, base, pointerLike(in.Args[2]))
		}
		s.storeAlias(in, dst, in.Args[2], alias.among(dst))

	case ir.OpStore:
		s.noteUnknownStore(in)
		s.storeAlias(in, s.writeLocs(in.Args[0]), in.Args[1], s.writeReach(in.Args[0]))
	case ir.OpGlobalStore:
		s.store(in, s.locs(s.eng.prog.Global(in.IR.Global)), in.Args[0], "", nil)

	case sg.OpReturn:
		if len(in.Args) == 1 && isGeneratedResult(in.Args[0]) {
			defer s.seqFor(in, false)() // a Dart generator gives back what it yielded (seqmark.go)
		}
		s.exitSinks(in)
		gs := s.blockGuards(in.Block)
		for i, r := range in.Args {
			s.copyReturn(s.locs(r), []Loc{{Root{nil, i}, ""}}, in, gs)
		}

	case sg.OpThrow:
		if !s.followsPanics() {
			return
		}
		gs := s.blockGuards(in.Block)
		for _, v := range in.Args {
			// the thrown value is boxed, as in an interface: an object is what the
			// pointer stored here points to
			d := Loc{excRoot(), ""}
			if pointerLike(v) {
				d.Path = "/*"
			}
			s.copyLocsGuarded(s.locs(v), []Loc{d}, "throw", in, gs)
		}

	case ir.OpExceptionValue:
		// the value a handler receives: what the function throws, and what its
		// calls throw (the thrown values are not told apart)
		if len(in.Dsts) > 0 && s.eng.prog.HasExceptions {
			s.copyLocs([]Loc{{excRoot(), ""}}, []Loc{{own(in.Dsts[0]), ""}}, "caught", in)
			// A thrown object is boxed (`/*`), as in an interface. The handler either takes it out
			// with a cast (`e as T`, which strips the box: the first copy is what it reads), or uses the
			// variable as it is (`on T catch (e)`, a dynamic `e.field`): then the object is the value
			// itself, and the second copy gives it that. The value has both shapes, which says more than
			// is true, not less.
			s.inBox = true
			s.copyLocs([]Loc{{excRoot(), "/*"}}, []Loc{{own(in.Dsts[0]), ""}}, "caught", in)
			s.inBox = false
		}

	case ir.OpUnsupported:
		// what the extractor could not express is not in the analysis: say so, where it is
		reason := ""
		if in.IR != nil {
			reason = in.IR.Reason
		}
		note := s.newNote(in, KindUnsupported, "the extractor could not express a construct here ("+reason+"): what it does is not followed", "")
		// a construct that makes a value says what it was made from: the result comes from those, more than the
		// truth and never less, and the note is on the way (a finding that goes through it is not a clear one)
		if len(in.Dsts) > 0 && len(in.Args) > 0 {
			s.put(Loc{own(in.Dsts[0]), ""}, s.flatten(valuesLocs(s, in.Args)), s.whyNote(in, "unsupported: "+reason, note))
		}

	case ir.OpCall:
		s.callInstr(in)

	case ir.OpMakeClosure:
		if s.funcCellsOn() && len(in.Dsts) > 0 && in.IR != nil && in.IR.Func != "" {
			s.seedFunc(Loc{own(in.Dsts[0]), ""}, string(in.IR.Func), in.Pos, "function value: closure")
		}
		s.seedCaptures(in)
		s.captured(in)
	}
}

// callInstr handles the calls that stand for operations of the language
// (channels, iteration); the others are calls.
func (s *state) callInstr(in *sg.Instr) {
	if !reservedShapeOK(in) {
		// ir.Validate refuses this; a program that did not pass through it is
		// handled as a plain call rather than indexed into.
		s.call(in)
		return
	}
	switch in.Callee.Symbol {
	case symChanSend:
		defer s.seqFor(in, true)()
		s.store(in, s.locs(in.Args[0]), in.Args[1], "[]", s.channelNote(in.Pos))
	case symChanRecv:
		defer s.seqFor(in, false)()
		dst := in.Dsts[0]
		s.loadInto(in, Loc{own(dst), ""}, suffix(s.locs(in.Args[0]), "[]"), pointerLike(dst), "receive", s.channelNote(in.Pos))
	case symRangeStart:
		s.copyLocs(s.locs(in.Args[0]), []Loc{{own(in.Dsts[0]), ""}}, "range", in)
	case symRangeNext, symRangeNextS:
		s.receivedSources(in)
		iter := s.locs(in.Args[0])
		s.copyLocs(suffix(iter, "[k]"), []Loc{{own(in.Dsts[1]), ""}}, "range key", in)
		if in.Callee.Symbol == symRangeNextS {
			s.markChar = in.IR != nil && in.IR.CharRead && s.eng.opts.CharTaint // the value is one character, the key is not
			s.copyLocs(iter, []Loc{{own(in.Dsts[2]), ""}}, "range value", in)
			s.markChar = false
		} else {
			defer s.seqFor(in, false)()
			s.loadInto(in, Loc{own(in.Dsts[2]), ""}, s.elemSrc(in.Dsts[2], suffix(iter, "[]")), pointerLike(in.Dsts[2]), "range value", nil)
		}
	case symRunDefers:
	default:
		s.call(in)
	}
}

// loadInto copies the value stored at src into dst. Pointer-like values are
// read through the pointer.
func (s *state) loadInto(in *sg.Instr, dst Loc, src []Loc, ptr bool, kind string, note *Uncertainty) {
	if ptr {
		src = suffix(src, "*")
	}
	s.copyLocsNoted(src, []Loc{dst}, kind, in, note)
}

// channelNote marks a hop through a channel: goroutines are not modelled, so
// the order in which values arrive is unknown.
func (s *state) channelNote(pos ir.Pos) *Uncertainty {
	return s.pathNote(KindConcurrency, "the value crosses a channel; the order of effects between goroutines is not modelled", pos)
}

// globalNote marks a read of a package variable, listing who writes it.
func (s *state) globalNote(src []Loc, pos ir.Pos) *Uncertainty {
	for _, l := range src {
		if l.Root.V != nil && l.Root.V.Kind == sg.KGlobal {
			g := l.Root.V
			u := s.pathNote(KindGlobalVar, "the value is read from the package variable "+g.Name, pos)
			u.Symbol = g.Name
			u.Candidates = s.eng.writersOf(g)
			u.global, u.globalPath = g, l.Path
			return u
		}
	}
	return nil
}

func (s *state) convert(in *sg.Instr) {
	dst, x := in.Dsts[0], in.Args[0]
	switch in.IR.Operator {
	case "slice_to_array_pointer":
		// aliases the slice
	case "change_interface":
		s.copyLocs(s.locs(x), []Loc{{own(dst), ""}}, "convert", in)
	case "make_interface":
		d := Loc{own(dst), ""}
		if pointerLike(x) {
			d.Path = "/*"
		}
		s.copyLocs(s.locs(x), []Loc{d}, "convert", in)
	default:
		switch {
		case pointerLike(dst) && pointerLike(x):
			// alias
		case pointerLike(dst):
			// e.g. string to []byte: the content becomes the elements. A pointer has none (a value of a type
			// parameter converted to the pointer type of its constraint): the content is a part that its type does
			// not say
			d := Loc{own(dst), pathJoin("", "[]")}
			if at, end := s.typedWalk(d); end.ruledOut() {
				d.Path = d.Path[:at] + "/" + unknownPart
			}
			s.put(d, s.flatten(s.locs(x)), s.whyFn(in, "convert"))
		case s.eng.opts.CharTaint && toOtherNumber(dst, x):
			// int(c): a number that is no character any more (-char-taint stops there)
			fs := s.flatten(s.locs(x))
			for i := range fs {
				fs[i].E = fs[i].E.WithChar(false)
			}
			s.put(Loc{own(dst), ""}, fs, s.whyFn(in, "convert"))
		default:
			s.copyLocs(s.locs(x), []Loc{{own(dst), ""}}, "convert", in)
		}
	}
}

// store writes val to the cells addr refers to (below the extra segment).
func (s *state) store(in *sg.Instr, addr []Loc, val *sg.Value, seg string, note *Uncertainty) {
	s.storeNoted(in, addr, val, seg, note, nil)
}

// storeAlias is store for a store whose address has locations that are there only because of ptrAlias.
func (s *state) storeAlias(in *sg.Instr, addr []Loc, val *sg.Value, alias aliasedDsts) {
	s.storeNoted(in, addr, val, "", nil, alias)
}

// aliasSuffix is ptrAliasLocs(v) below a field.
func (s *state) aliasSuffix(v *sg.Value, field string) map[Loc]bool {
	al := s.writeAlias(v)
	if al == nil {
		return nil
	}
	out := make(map[Loc]bool, len(al))
	for l := range al {
		out[Loc{l.Root, pathJoin(l.Path, field)}] = true
	}
	return out
}

// reachSuffix is writeReach(v) below a field.
func (s *state) reachSuffix(v *sg.Value, field string) aliasedDsts {
	var out aliasedDsts
	for l, r := range s.writeReach(v) {
		out = out.add(Loc{l.Root, pathJoin(l.Path, field)}, r)
	}
	return out
}

func (s *state) storeNoted(in *sg.Instr, addr []Loc, val *sg.Value, seg string, note *Uncertainty, alias aliasedDsts) {
	if s.order != nil && s.order.coroutine {
		// in a function that makes a coroutine every store reads the cells at its own place, not only the store of the
		// address of a variable into what holds the coroutine (that one copies what the variable holds now,
		// cellcoroutine.go). coroutineHolders could narrow this to the stores into a holder; it is not narrowed, so that
		// the reads of the other stores keep their place and no count moves
		saved := s.order.readAt
		s.order.readAt = in
		defer func() { s.order.readAt = saved }()
	}
	var dst []Loc
	var dstAlias, dstTold map[Loc]bool
	for _, l := range addr {
		p := l.Path
		if seg != "" {
			p = pathJoin(p, seg)
		}
		if pointerLike(val) {
			p = pathJoin(p, "*")
		} else if s.noClass(val) {
			dst = append(dst, Loc{l.Root, pathJoin(p, "*")})
		}
		dst = append(dst, Loc{l.Root, p})
		// a cell that holds the clone of an `Rc` is the same storage as the original: the write is a write to it as well
		dst = append(dst, s.aliasHeld(Loc{l.Root, p})...)
		switch alias[l] {
		case aliasCounted:
			if dstAlias == nil {
				dstAlias = map[Loc]bool{}
			}
			dstAlias[Loc{l.Root, p}] = true
		case aliasTold:
			if dstTold == nil {
				dstTold = map[Loc]bool{}
			}
			dstTold[Loc{l.Root, p}] = true
		}
	}
	s.copyLocsReached(s.locs(val), dst, nil, dstAlias, dstTold, "store", in, note)
}

// fieldSources applies field rules: reading a field that is declared a
// source introduces taint.
func (s *state) fieldSources(in *sg.Instr, base []Loc, field string) {
	// the type of the field's value: what is read, what is stored, or what the address points to
	v := in.Args[0]
	switch {
	case in.Op == ir.OpFieldStore:
		v = in.Args[1]
	case len(in.Dsts) > 0:
		v = in.Dsts[0]
	}
	for _, site := range s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}] {
		if site.Role != sites.RoleSource {
			continue
		}
		pos := in.AddrPos
		if pos.IsZero() {
			pos = in.Pos
		}
		for _, l := range base {
			s.addSource(Loc{l.Root, pathJoin(l.Path, field)}, site, site.Src, typeOf(v), s.origin(pos, "source: field "+site.Symbol))
		}
	}
}

// reservedShapeOK reports whether a call of one of the reserved symbols has the
// arguments and results that callInstr reads.
func reservedShapeOK(in *sg.Instr) bool {
	na, nd := len(in.Args), len(in.Dsts)
	switch in.Callee.Symbol {
	case symChanSend:
		return na >= 2
	case symChanRecv, symRangeStart:
		return na >= 1 && nd >= 1
	case symRangeNext, symRangeNextS:
		return na >= 1 && nd >= 3
	}
	return true
}

// toOtherNumber reports whether a conversion makes a number that is not a character of a number that may be one: a
// conversion between two number types where the result is not a byte, a rune or a char (int(c), float64(c)). byte(r)
// and rune(b) keep the character. By the name of the type, like the rest of isCharRead (to be replaced by an
// attribute of the extractor).
func toOtherNumber(dst, x *sg.Value) bool {
	if dst.Class != ir.ClassNumber || x.Class != ir.ClassNumber || dst.Type == x.Type {
		return false
	}
	return !IsCharacterType(dst.Type)
}

// IsCharacterType reports whether a number type is one of a character: a byte, a rune or a char. By the name of the type.
func IsCharacterType(t ir.TypeID) bool {
	switch string(t) {
	case "byte", "uint8", "rune", "int32", "char":
		return true
	}
	return false
}

// tableLookup is the part of an index_load that -char-taint adds: a value looked up by an index that is a character (or was
// made of one: a table of digits indexed by a byte, `digits[c>>4]`, an alphabet indexed by a value of six bits made of
// bytes) is made of that character: the table is how the text is rewritten (hex, base64). Where the index is not one, it
// is as it was (an index is not data).
func (s *state) tableLookup(in *sg.Instr) {
	if len(in.Args) < 2 || in.Args[1] == nil || pointerLike(in.Dsts[0]) {
		return
	}
	var fs []found
	for _, f := range s.flatten(s.locs(in.Args[1])) {
		if f.E.char {
			fs = append(fs, f)
		}
	}
	if len(fs) > 0 {
		base := s.whyFn(in, "table lookup by a character")
		// the step says so (char_transform), whatever the type of what was looked up (a byte, or a text from a map)
		s.put(Loc{own(in.Dsts[0]), ""}, fs, func(f found) *why { return s.withCharNote(base(f)) })
	}
}

// secondAnalysisTimeout is, when not zero, the time one second analysis (funcspec, resultseed) may use, in place of
// -func-timeout: a test sets it to stop only those analyses on the clock. It is zero in every real run.
var secondAnalysisTimeout atomic.Int64

func (s *state) funcTimeout() time.Duration {
	if d := secondAnalysisTimeout.Load(); d != 0 && (s.spec != nil || s.resultSeeds != nil) {
		return time.Duration(d)
	}
	if s.fn.Dep && s.eng.opts.DepFuncTimeout != 0 {
		return s.eng.opts.DepFuncTimeout
	}
	return s.eng.opts.FuncTimeout
}
