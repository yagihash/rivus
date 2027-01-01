package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// applySummary applies the summary of a callee at a call site.
func (s *state) applySummary(cc *callCtx, fn *sg.Func, bindings []*sg.Value, notes []*Uncertainty, extra []Guard) {
	if s.eng.opts.CharTaint {
		// what the function does with a character is in its summary (the elements that are one): no call of a model here
		prevMark, prevNo := s.markChar, s.noChar
		s.markChar, s.noChar = false, false
		defer func() { s.markChar, s.noChar = prevMark, prevNo }()
	}
	var widenedNotes []*Uncertainty // notes + out_widened, made on the first element of a widened output
	var callRare *whyRare           // what the hops of this call that have only its notes share
	sum := s.sumOf(fn)
	if sum == nil {
		return // not analysed yet; a later round picks it up
	}
	if sum.Coarse != nil {
		// every hop of this call has the note (made once, shared like the notes of a call)
		n := s.pathNote(KindDepthLimit, sccCoarsenedDetail(s.eng.funcID(fn)), cc.in.Pos)
		n.CoarsenedSCC = sum.Coarse.info
		notes = appendNote(notes, n)
	}
	argv := append(cc.paramOperands(fn), bindings...)
	if want := len(fn.Params) + len(fn.FreeVars); len(argv) < want && len(bindings) == 0 && len(argv)+len(fn.FreeVars) == want {
		if called := s.capCall(cc, fn); called != nil && s.cutsCaptures() {
			if s.eng.usesCaptures(sum, len(fn.Params)) {
				s.noteCutCapture(fn)
			}
		} else if called != nil {
			// a closure called with no binding of its own: the values it captured are the ones the called value carries
			// (capcells.go); a value that carries none of them is said at the end of the function (unboundCaptures)
			bindings = s.capBindings(cc, fn, called)
			argv = append(argv, bindings...)
			switch {
			case s.eng.usesUncarried(sum, fn):
				s.noteUncarried(cc, fn)
			case !s.inGoDep() && s.eng.usesCaptures(sum, len(fn.Params)):
				s.pendCapUnbound(cc, fn, bindings)
			}
		}
	}
	// A callee may take optional parameters that the call leaves out (an
	// override can add them): what is not passed carries nothing.
	if want := len(fn.Params) + len(fn.FreeVars); len(argv) < want && len(bindings) == 0 {
		if len(fn.FreeVars) > 0 && s.eng.usesCaptures(sum, len(fn.Params)) {
			// The closure is called where the values it captured are not at hand (a helper
			// that was given it): they are filled in as nothing, and the flows that go
			// through them are not followed. That is said, not left silent.
			s.noteUnboundCapture(cc, fn)
		}
		for len(argv) < want {
			argv = append(argv, &sg.Value{Kind: sg.KUndef})
		}
	}
	if len(argv) != len(fn.Params)+len(fn.FreeVars) {
		s.unmodeled(cc, s.newNote(cc.in, KindUnresolvedCallee, "the arguments do not match the parameters of "+s.eng.funcID(fn), cc.sym))
		return
	}
	sum = s.specSummary(fn, sum, argv)
	desc := "call " + s.eng.funcID(fn)
	info := s.callInfoOf(cc, fn, argv)
	// Within one application the same symbolic element is expanded many
	// times; the actual arguments do not change meanwhile.
	if s.order != nil {
		o, saved := s.order, s.order.callAt
		o.callAt = cc.in // the call is the read of the cells the closure or coroutine it is given captured (cellclosure.go, cellcoroutine.go)
		defer func() { o.callAt = saved }()
	}
	s.collectMemo = map[Loc][]found{}
	s.expandMemo = map[Elem][]expanded{}
	s.keepMemo, s.onceMemo = map[Elem][]expanded{}, map[Elem][]expanded{}
	s.noteFlowPass(fn, argv)
	s.resBind = cc.roots
	s.watchResult(cc, sum)
	// A call through an interface whose method has a pointer receiver: the interface holds
	// the pointer's target below "/*" (make_interface), the summary speaks of the target.
	s.boxedRecv = cc.in.Callee != nil && cc.in.Callee.Kind == ir.CalleeDynamic && cc.recv != nil && !pointerLike(cc.recv) &&
		len(fn.Params) > 0 && pointerLike(fn.Params[0])
	s.panicBind = s.panicBindOf(cc) // what recover() in the callee returns (recover.go)
	defer func() {
		s.collectMemo, s.expandMemo, s.keepMemo, s.onceMemo, s.boxedRecv, s.panicBind, s.resBind = nil, nil, nil, nil, false, panicNil, nil
		clear(s.expBuf)
		s.expBuf = s.expBuf[:0]
		s.payloadEmptyNote(cc, fn)
	}()
	for _, i := range sum.Opaque {
		if i < len(argv) {
			s.markOpaque(argv[i], cc.in)
		}
	}
	for _, i := range sum.Had {
		for _, e := range s.hadData(i, argv) {
			s.addHad(e, cc.in)
		}
	}
	for _, i := range sum.ReorderedParams {
		if i < len(argv) {
			s.mixElemsOf(argv[i], "a call of "+s.eng.funcID(fn), cc.in)
		}
	}
	for _, i := range sum.UnresolvedParams {
		if i == ir.UnresolvedGlobal {
			// the function holds a function in a global variable that it calls, and which one is not known: whoever calls it is told
			if !s.inDep() {
				s.newNote(cc.in, KindUnresolvedCallee, "the function that "+s.eng.funcID(fn)+" calls is held in a global variable, and which function it is is not known: none is followed", s.eng.funcID(fn))
			}
			s.markUnresolvedParams([]int{ir.UnresolvedGlobal})
			continue
		}
		if i >= len(argv) {
			continue
		}
		// a function that is held in what is passed at the parameter i is called there, and which one is not known
		if !s.inDep() {
			s.newNote(cc.in, KindUnresolvedCallee, "the function that is passed as "+paramPhrase(fn, i)+" of "+s.eng.funcID(fn)+" (or one that it holds) is called there, and which function it is is not known: none is followed", s.eng.funcID(fn))
		}
		if a := argv[i]; a != nil && a.Kind == sg.KParam && a.Func == s.fn {
			if s.unresolved == nil {
				s.unresolved = map[int]bool{}
			}
			s.unresolved[a.Param] = true
		}
	}
	for _, i := range sum.KeyParams {
		if i < len(argv) {
			s.noteKeyParam(argv[i]) // the key of the callee is a parameter of this function, or a constant: then it is not one
		}
	}
	for _, i := range sum.FuncCallParams {
		if i < len(argv) && argv[i] != nil && s.funcCellsOn() {
			// the function that is called there is read from what this call is given: a function that passes its own
			// parameter on has it said to its callers
			for _, x := range s.expandElem(ParamElem(i, ""), argv) {
				if x.E.Kind == Param {
					if s.funcParams == nil {
						s.funcParams = map[int]bool{}
					}
					s.funcParams[int(x.E.Param)] = true
				}
			}
		}
	}
	s.markUnreadThrough(sum, argv)
	for _, cs := range sum.CharStopped {
		if cs.Param >= len(argv) {
			continue
		}
		// what is passed there is what the elements say, whatever the form of the value (the parameter itself, a field of it, a
		// value made of it, a local that holds it): data of a source makes a note on this call, and the symbolic element of a
		// parameter of this function passes the stop on to its callers (the smallest function id stays)
		real := false
		for _, x := range s.expandElem(ParamElem(cs.Param, ""), argv) {
			switch x.E.Kind {
			case Real:
				real = true
			case Param:
				s.noteCharStopped(int(x.E.Param), cs.Func)
			}
		}
		if real && !s.inDep() {
			s.newNote(cc.in, KindNumericStop, charStopDetail+cs.Func+": the data passed as "+paramPhrase(fn, cs.Param)+" of "+s.eng.funcID(fn)+" is read one character at a time there and becomes a number: it is not followed past that (-numeric-taint follows it)", cs.Func)
		}
	}
	if c := s.eng.recursive[s.fn]; c != 0 && c == s.eng.recursive[fn] && !s.descends {
		s.descends = sum.Descends || s.passesPart(argv)
	}
	if sum.SinkInside {
		s.sinkInside = true
	}
	for _, ns := range sum.NumberStopped {
		if ns.Param >= len(argv) {
			continue
		}
		// as CharStopped: data of a source makes a note on this call, and the symbolic element of a parameter of this function
		// passes the stop on to its callers
		real := false
		for _, x := range s.expandElem(ParamElem(ns.Param, ""), argv) {
			switch x.E.Kind {
			case Real:
				real = true
			case Param:
				s.noteNumStopped(int(x.E.Param), ns.Func)
			}
		}
		if real && sum.SinkInside && !s.inDep() {
			s.newNote(cc.in, KindNumericStop, numStopDetail+ns.Func+": the data passed as "+paramPhrase(fn, ns.Param)+" of "+s.eng.funcID(fn)+" becomes a number or a bool there and goes nowhere else: it is not followed past that (-numeric-taint follows it)", ns.Func)
		}
	}
	for _, i := range sum.LimitedParams {
		if i >= len(argv) {
			continue
		}
		// what is passed at the parameter i is called there through a call that has more candidates than rivus keeps: the
		// caller is told, whatever the argument looks like (a closure, a variable, a value that holds one)
		if !s.inDep() {
			s.newNote(cc.in, KindDepthLimit, "candidate_limit: what is passed as "+paramPhrase(fn, i)+" of "+s.eng.funcID(fn)+" is called there through a value that more than "+itoa(ir.ValueEnumerateMost)+" functions may reach; none of them is followed (rivus' limit, not the code's)", s.eng.funcID(fn))
		}
		// and a function that passes its own parameter on passes the limit on to its callers
		if a := argv[i]; a != nil && a.Kind == sg.KParam && a.Func == s.fn {
			if s.limited == nil {
				s.limited = map[int]bool{}
			}
			s.limited[a.Param] = true
		}
	}
	resultUnread := s.resultIsArgument(cc, sum)
	for _, o := range sum.Outputs {
		var dsts []Loc
		var elemSeeds []Loc      // the cells of an element that a call returned, which the write is to (dstList.elems)
		var mirrored map[Loc]int // destinations that are there only because of ptrAlias / copyOf
		var seeds []Loc          // the places that mirror says the rest of
		var aliased aliasedDsts  // destinations of a write of the body that are reached only through an alias
		switch o.Kind {
		case OutResult:
			if o.Index == 0 && resultUnread {
				continue // the result is the arguments themselves, which have what the function did to them (OutParam): nothing reads its own object
			}
			if cc.noResult {
				continue // a sanitizer says the result is clean: the body is read for the rest
			}
			if cc.rd != nil {
				// the result of a callback goes where the row says (the first one only)
				if o.Index == 0 {
					for _, l := range cc.rd.ret {
						dsts = append(dsts, Loc{l.Root, l.Path + o.Path})
					}
				}
			} else if o.Index < len(cc.roots) {
				dsts = []Loc{{cc.roots[o.Index], o.Path}}
			}
		case OutThrow:
			if cc.throwsHere() {
				dsts = []Loc{{excRoot(), o.Path}}
			}
		case OutParam:
			if o.Index < len(argv) && s.writesSanitized(cc, argv[o.Index], o.Path) {
				continue // the sanitizer's row writes this place: it says what arrives there is clean
			}
			if o.Index < len(argv) {
				aliased = s.addWriteAlias(nil, argv[o.Index]) // as for a write of a model row (modelWriteAlias)
				// an interface value made of a pointer: the write is to what the pointer points to as well
				made, slotted := s.ifaceTargetParts(argv[o.Index], o.Path)
				// only what is reached through the element has its note: the value's own cells are the same whichever it was
				if s.returnedElem(argv[o.Index]) {
					elemSeeds = slotted
				}
				it := append(made, slotted...)
				dsts = append(dsts, it...)
				seeds = append(seeds, it...) // what these hold by pointer is written to as well
				for _, l := range s.writeLocs(argv[o.Index]) {
					dsts = append(dsts, Loc{l.Root, l.Path + o.Path})
					// a pointer held in a field of what was passed (the environment of a closure that captured a
					// variable by `&mut`): the write is to the variable it points to as well (ENV-PTR)
					seeds = append(seeds, Loc{l.Root, l.Path + o.Path})
					if s.isBoxed(o.Index) {
						boxed := Loc{l.Root, l.Path + "/*" + o.Path}
						dsts = append(dsts, boxed)
						seeds = append(seeds, boxed) // the value may hold a pointer by ptrAlias (boxedParamAliases)
					}
					dsts = append(dsts, s.aliasHeld(Loc{l.Root, l.Path + o.Path})...)
				}
			}
			dsts = append(dsts, s.mapCallbackDsts(cc, o)...)
			if o.Index < len(argv) {
				dsts = append(dsts, s.mapValuesArgDsts(argv[o.Index], o)...)
			}
		case OutGlobal:
			dsts = []Loc{{own(o.Global), o.Path}}
			if hasCapSeg(o.Path) {
				// a closure held in the package variable wrote a variable it captured by reference: the write is to the variable
				// as well (the call of the value is in the callee, which has no alias of the variable)
				seeds = append(seeds, dsts...)
			}
		}
		// the destinations that mirror adds depend on what the cut of the write of an element dropped (capCutMirror): they are made
		// once for each set of names
		baseDsts := dsts
		var base *dstList // baseDsts, when there is no mirror to say more of them
		var byNames map[string]dstSet
		var ptrCut map[Loc]bool
		var counts map[Loc]int
		var retAlias []AliasOut // the places of the arguments that the result is (aliassum.go: the reference that a function hands back)
		if o.Kind == OutResult && o.Path == "" && o.Index < len(cc.in.Dsts) {
			retAlias = s.retAliasOuts(cc.in, sum, cc.in.Dsts[o.Index], o.Index)
		}
		for _, oe := range o.Elems {
			if s.outOfTime() {
				return
			}
			if oe.E.Kind == Param && coveredByRetAlias(retAlias, oe.E) {
				continue // the result is those very places: it reads their cells with the shape they have (computeLocs), not a copy flat at its root
			}
			if len(oe.Guards) > 0 && !info.feasible(oe.Guards) {
				continue // the call passes constants that rule this flow out
			}
			var list *dstList
			mirrored, ptrCut, counts = nil, nil, nil
			if len(seeds) > 0 {
				key := ""
				if len(oe.CutNames) > 0 {
					key = "#" + strings.Join(oe.CutNames, ",")
				}
				ds, ok := byNames[key]
				if !ok {
					ds = s.mirroredDsts(baseDsts, seeds, oe.CutNames)
					ds.list = cc.listOf(&o, ds.dsts)
					if len(elemSeeds) > 0 {
						// what the pointers held in an element point to is of the element too
						ds.list.elems = locsOf(s.mirroredDsts(elemSeeds, elemSeeds, oe.CutNames).dsts)
					}
					if byNames == nil {
						byNames = map[string]dstSet{}
					}
					byNames[key] = ds
				}
				list, mirrored, ptrCut, counts = ds.list, ds.mirrored, ds.ptrCut, ds.counts
			} else {
				if base == nil {
					base = cc.listOf(&o, baseDsts)
				}
				list = base
			}
			if cc.made && o.Kind == OutGlobal && o.Path == "" && oe.E.Kind == Param && oe.E.Mods() == "" &&
				oe.E.Param >= 0 && int(oe.E.Param) < len(argv) && identityOfGlobal(s.fn, argv[oe.E.Param], oe.E.Path(), o.Global) {
				// The closure writes back the whole value of the variable that was read, whole, where it
				// was made (`before := G; ...; G = before`, the cleanup of a mock). The analysis does not
				// follow the order, so G holds what it was read to hold: writing it to G adds nothing,
				// except that the elements below a field are lifted to the whole value, which is an
				// error of the copy of a struct. It is counted (stats.identity_global_stores).
				s.eng.noteIdentityStore(cc.in)
				continue
			}
			selfCopy := o.Kind == OutParam && oe.E.Kind == Param && oe.E.Param == int32(o.Index) && oe.E.Path() == o.Path
			var xs []expanded
			if oe.KeepShape && !s.guarded && len(extra) == 0 && len(oe.Guards) == 0 {
				xs = s.expandOnce(oe.E, argv)
			} else if oe.KeepShape {
				// the same element in two cells goes to two places of the result: the cells are not merged
				xs = s.expandKeep(oe.E, argv)
			} else {
				xs = s.expandElem(oe.E, argv)
			}
			if o.Kind == OutParam && anyData(xs) && !capturedOnly(sum, o, oe.E, s.cutPathAt) {
				s.pendLostWrite(cc.in, list.locs)
				if o.Index < len(argv) {
					s.noteUnknownDest(cc.in, argv[o.Index])
					s.noteUnfollowedHeld(cc.in, argv[o.Index], o.Path)
					s.noteParamFieldWrite(cc, argv[o.Index])
				}
			}
			for _, x := range xs {
				if s.outOfTime() {
					return
				}
				if selfCopy && oe.E.Mods() == "" && !x.Enclosing && x.From != nil && hasKeySeg(x.Rel) {
					// the cell gets what it held: the cells of the constant keys below it are where they were, and lifting them to the
					// cell would make every key read them (`s.files = append(s.files, f)` is such an output: keyindex.go)
					continue
				}
				if o.Widened {
					x.E = x.E.anyType() // merged with what may not be the value itself
				}
				// Most of what a summary says is already known here: then adding
				// it changes nothing, and its reason (the largest thing made) is
				// not needed.
				var nf ref
				list := list
				if x.From != nil {
					nf = ref{x.From.Cell, x.From.Orig}
					if hasCapSeg(x.Rel) {
						list = list.under(x.Rel) // what a closure captured stays below its step (capcells.go)
					} else if rel := s.fieldPrefix(x.Rel); oe.KeepShape && !x.Enclosing && rel != "" {
						list = list.under(rel) // what was found below the part of the argument that the summary read goes to the same part below the result, not to the result as a whole: a function that returns what it was given keeps the fields apart (a read of another field of the result gets nothing)
					} else if oe.KeepShape && (fieldsAndDerefsOnly(oe.E.Path()) || sameCellModuloDeref(o.Kind == OutParam && oe.E.Kind == Param && oe.E.Param == int32(o.Index), oe.E.Path(), o.Path)) && tellsContainerCells(ir.LangOf(ir.FuncID(s.fn.ID))) {
						if below, ok := elemKindBelow(x.Rel, ir.LangOf(ir.FuncID(s.fn.ID))); ok {
							list = list.under(below) // the parts of a map or a slice that a callee gave on whole stay apart (mapcells.go)
						}
					}
				}
				mark := x.mark.then(oe.mark)
				if len(oe.Guards) == 0 && !x.Unguarded && s.addsNothing(list.targets(s), x.E, nf, x.From != nil, len(extra) == 0, mark) {
					continue
				}
				var w *why
				var made *whyRef // the memory of w, given back if no cell keeps it
				if x.From != nil {
					made = s.newHop(desc, x.From.Cell, x.From.Orig)
					w = &made.w
				} else {
					w = &why{fn: s.fn, desc: desc}
				}
				if x.Unguarded || len(extra) > 0 || len(oe.Guards) > 0 {
					s.ownRare(w)
				}
				w.kind = stepCall
				w.mark = mark
				if x.Unguarded {
					w.markUnguarded()
				}
				w.pos = packPos(cc.in.Pos)
				var lead *rope
				w.steps, lead = oe.stepsAfterLead()
				if (o.Kind == OutResult || o.Kind == OutParam) && !oe.KeepShape {
					w.flat = oe.Flat
				}
				if len(notes) > 0 {
					if len(extra) == 0 && len(oe.Guards) == 0 && !x.Unguarded {
						// only the notes of the call: the hops of the call share one value (it is copied by the hop that changes it).
						// Not for a hop that was marked unguarded: the shared value has no such mark, and would replace it
						if callRare == nil {
							callRare = &whyRare{notes: notes, shared: true}
						}
						w.rare = callRare
					} else {
						w.setNotes(notes)
					}
				}
				w.setLead(lead)
				if len(extra) > 0 {
					w.setGuards(extra)
					s.guarded = true
				}
				if len(oe.Guards) > 0 {
					w.setCallee(oe.Guards, info)
					s.guarded = true
				}
				if o.standsForMerged(oe) {
					if widenedNotes == nil {
						// the same for every hop of this call: made once, shared (the notes of a call are shared already)
						widenedNotes = appendNote(notes, s.pathNote(KindDepthLimit, outWidenedDetail, cc.in.Pos))
					}
					w.setNotes(widenedNotes)
				}
				if x.From != nil && hasElementSegment(oe.E.Path()) && foundIsElement(*x.From) {
					// the callee reads any element ("[]") of what it was given, and the caller has the cell of one element ("[k]"): the
					// element is any of them, a union (withContainerNote).
					// fixed case: testdata/rust-flow/src/container_note.rs, any_element_of_one
					w = s.withContainerNote(w, "/[]", "", "")
				}
				own := writeHopsOf(w, cc.in.Pos)
				var elem writeHops // for the destinations of an element
				if len(list.elems) > 0 {
					elem = s.elemWriteHops(w, cc.in.Pos)
				}
				var chain chainAnswer
				// a write that the callee cut already carries what it dropped: a cut here drops what is above it (noteCut)
				s.inCutNames = oe.CutNames
				for _, d := range list.locs {
					if ptrCut[d] && (isFuncElem(x.E) || selfCopy) {
						// a function value in a cut cell is a closure stored there, and a cell copied into itself (`st.count = st.count`,
						// cut: the whole of the cell) adds nothing to what the pointer points to: neither is held by that object
						continue
					}
					hops := &own
					if list.element(d) {
						hops = &elem
					}
					if mirrored[d] > 0 && !plainDst(counts, mirrored, d) {
						if s.spec != nil {
							s.makeAlias(&hops.mirrored) // writeOverFuncSeed may mark w later, and the copy is of w as it is here
						}
						s.addShared(&chain, d, x.E, hops.plain, &hops.mirrored)
						continue
					}
					if aliased.covers(d) {
						if s.spec != nil {
							s.makeAlias(&hops.told)
						}
						s.addShared(&chain, d, x.E, hops.plain, &hops.told)
						continue
					}
					s.addShared(&chain, d, x.E, hops.plain, nil)
				}
				s.inCutNames = nil
				if made != nil {
					s.release(made)
				}
			}
		}
	}
	for _, sr := range sum.Sinks {
		sr, ok := s.atProjectCall(cc, fn, sr)
		if !ok {
			continue
		}
		if s.outOfTime() {
			return
		}
		if len(sr.Guards) > 0 && !info.feasible(sr.Guards) {
			continue
		}
		srGuards := s.instantiate(info, sr.Guards)
		callGuards := unionGuards(s.blockGuards(cc.in.Block), extra)
		var xs []expanded
		if sr.Field == "" {
			xs = s.expandElem(sr.Elem, argv)
		} else {
			xs = s.expandParam(sr.Elem, argv, true)
		}
		if len(xs) == 0 && sr.Elem.Kind == Param {
			s.pendUnfilled(sr, argv)
		}
		for _, x := range xs {
			if s.outOfTime() {
				return
			}
			if x.From != nil && hasCapSeg(x.Rel) {
				continue // what a closure captured is not read by a sink that reads the closure (capcells.go)
			}
			// the part of the value that the sink reads: what is found in the caller is matched against it
			field, unsure := "", sr.Unsure
			var fnote *Uncertainty
			if sr.Field != "" {
				names := strings.Split(sr.Field, ".")
				kind, rest := partAbove, names
				if !x.Enclosing {
					kind, rest = matchParts(names, x.Rel)
				}
				switch {
				case kind == partNone:
					continue
				case kind == partAbove && x.E.Kind == Param:
					field = strings.Join(rest, ".")
				case kind == partAbove:
					// (what the callee's unread calls were given is marked and noted here already, above, at this call: every mark
					// counts, this instruction's too)
					if read := strings.Join(rest, "."); x.From != nil && s.emptyWhenReceived(*x.From, read, nil) {
						s.noteReceivedSent(s.eng.siteOf(sr.Site), *x.From, read)
						continue
					}
					unsure = true
					cell := ""
					if x.From != nil {
						cell = x.From.Cell.Path
					}
					fnote = s.fieldNote(cc.in.Pos, "the sink", sr.Field, s.whyUnsure(cell), cell)
				}
			}
			var steps *rope
			if x.From != nil {
				steps = s.trace(x.From.Cell, x.From.Orig)
			}
			// The length the path will have, which is all that the flows that
			// are dropped need; the path itself is made for the one that is kept.
			stepsLen := steps.len() + 1 + sr.Steps.len()
			if stepsLen > maxRopeLen {
				stepsLen = maxRopeLen
			}
			// The guards are worked out only for a flow that is kept: one
			// that is not shorter than what is already known is dropped, and
			// only its label counts.
			var writer writerCond
			if sr.Writer != writer {
				var keep bool
				if writer, keep = s.writerAtCall(s.eng.siteOf(sr.Site), sr.Writer, cc, argv); !keep {
					continue
				}
			}
			decision := writer.decision
			if x.E.Kind == Real {
				decision = writer.onReal()
			}
			mark := s.besideMark(x.E, s.arrivedMark(x.E, x.mark.then(sr.mark), cc.in), sr.Elem, sum.Had, argv)
			switch x.E.Kind {
			case Real:
				if !s.eng.table.finds(sr.Site, x.E.Label()) {
					continue
				}
				// A flow that is not shorter is dropped, unless the guards of
				// the one kept could differ from it: then they are compared.
				if rf := s.findings[findingKey{x.E.Origin(), sr.Site}]; rf != nil && rf.steps != nil && stepsLen >= rf.steps.len() && len(rf.guards) == 0 && !(rf.unsure && !unsure) && decision <= rf.decision {
					rf.labels[x.E.Label()] = true
					rf.mark = rf.mark.meet(mark)
					continue
				}
			case Param:
				if old, ok := s.sinkReaches[sinkKeyOf(x.E, sr.Site, field, unsure, writer, nil)]; ok && stepsLen >= old.Steps.len() && len(old.Guards) == 0 && old.Writer.covers(writer) && old.mark.meet(mark) == old.mark {
					continue
				}
			}
			hopNotes := notes
			if cc.in.IR.Go && s.eng.copiedParam(fn, *sr) {
				hopNotes = withoutGoNote(notes)
			} else if cc.goEnv != nil && s.eng.copiedFreeVar(cc.goEnv, fn, *sr) {
				hopNotes = withoutBackgroundNote(notes)
			}
			var guess *Uncertainty
			if decision == writerGuessed && sr.Writer.decision != writerGuessed {
				guess = s.guessNote(s.eng.siteOf(sr.Site), cc.in)
			}
			call := newRec(s.eng.funcID(s.fn), desc, packPos(cc.in.Pos), nil, appendNote(appendNote(hopNotes, fnote), guess))
			call.kind = stepCall
			steps = cat(cat(steps, leaf(call)), sr.Steps)
			var chain []Guard
			var over bool
			if x.From != nil && !x.Unguarded {
				chain, over = s.guardsOfChain(x.From.Cell, x.From.Orig)
			}
			var gs []Guard
			// Far more guards than are kept: do not merge them just to drop
			// them (the flow is kept without guards: under any condition).
			if !over && len(srGuards)+len(chain)+len(callGuards) <= 4*maxGuards {
				gs = unionGuards(srGuards, chain, callGuards)
			} else {
				over = true
			}
			if over || len(gs) > maxGuards {
				s.guardOverflow = true
				gs = nil
			}
			switch x.E.Kind {
			case Real:
				if s.eng.table.finds(sr.Site, x.E.Label()) {
					s.recordFinding(x.E.Origin(), s.eng.siteOf(sr.Site), x.E.Label(), steps, gs, unsure, decision, mark)
				}
			case Param:
				s.noteSinkReach(sinkKeyOf(x.E, sr.Site, field, unsure, writer, gs), &SinkReach{mark: mark, Elem: x.E, Site: sr.Site, Steps: steps, Guards: gs, Field: field, Unsure: unsure, Writer: writer})
			}
		}
	}
}

// fieldPrefix is the leading steps of rel that are fields (no element of a container, no step that stands for a
// pointer or a captured value): where the callee returns a part of its parameter below such steps, the caller's cell at
// those steps goes to the same steps of the result. An element step is left out with what follows it, because a callee
// may move the elements (a sub-slice, a copy with another index) and the place of "[1]" in the argument is not the
// place of "[1]" in the result.
//
// Go goes on to the fields of the elements of a list, without the index (goFieldPrefix).
//
// In Dart the "*" after a field is the object that the field holds (every object is a pointer), and the callee does not move it
// the way it may move the elements of a container: the steps go on through it (`/message/*/httpRequest/*`), where the rest was
// dropped after the first field, and the whole of an object that was handed through two constructors (`CreateTask(task:
// Task(message: ...))`) was lifted to its first field.
func (s *state) fieldPrefix(rel string) string {
	if s.fn != nil && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangGo {
		return goFieldPrefix(rel)
	}
	if s.fn == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return fieldPrefix(rel)
	}
	end := 0
	for i := 0; i < len(rel); {
		j := strings.IndexByte(rel[i+1:], '/')
		if j < 0 {
			j = len(rel)
		} else {
			j += i + 1
		}
		seg := rel[i+1 : j]
		if strings.HasPrefix(seg, kindTagPrefix) {
			i = j // as in fieldPrefix
			continue
		}
		if seg == "" || seg[0] == '[' || strings.ContainsAny(seg, ":.") {
			break
		}
		end = j
		i = j
	}
	return rel[:end]
}

// goFieldPrefix is fieldPrefix that goes on, in Go, through pointers and elements down to the last field of a list element:
// the elements of a list that a field holds keep their fields apart (`rows/*/[]/Name` is not `rows`, which `rows/*/[]/Qty`
// reads too). The index of an element is left out ("[]"), because the callee may move the elements. With no field of an
// element, it is fieldPrefix: a field behind a pointer alone does not go on (it makes many more cells, and the analysis of
// a large program reaches its work limit). A leading "*" goes on only for a pointer to a list ("/*/[..."): a method that
// hands back its receiver as an interface would add one step to the path at each call of a chain.
func goFieldPrefix(rel string) string {
	prefix := fieldPrefix(rel)
	if prefix == "" && !strings.HasPrefix(rel, "/*/[") {
		return ""
	}
	out, kept := prefix, prefix
	for i := len(prefix); i < len(rel); {
		seg, end := segAt(rel, i)
		i = end
		switch {
		case isIdxSeg(seg) || seg == "[]":
			out += "/[]"
		case seg == "*" || strings.HasPrefix(seg, kindTagPrefix):
			out += "/" + seg
		case isFieldSeg(seg) && !strings.ContainsAny(seg, ":."):
			out += "/" + seg
			if strings.Contains(out, "/[]/") {
				kept = out
			}
		default:
			return kept
		}
	}
	return kept
}

func fieldPrefix(rel string) string {
	end := 0
	for i := 0; i < len(rel); {
		j := strings.IndexByte(rel[i+1:], '/')
		if j < 0 {
			j = len(rel)
		} else {
			j += i + 1
		}
		seg := rel[i+1 : j]
		if strings.HasPrefix(seg, kindTagPrefix) {
			i = j // the field after it ends the prefix, with the tag
			continue
		}
		if seg == "" || seg[0] == '[' || seg[0] == '*' || strings.ContainsAny(seg, ":.") {
			break
		}
		end = j
		i = j
	}
	return rel[:end]
}

// flatCauseOf says whether the element got into the cell by copies only (flatNone), and if not, why. Copies only: every reason on
// the way back to the parameter is a plain step (a return, a param, a copy, a phi, a load, a read field, a store, an `append`, a
// call that was read from a summary), a capture by a closure that only reads fields of what it captured (capfields.go), and, in Go only, a read of an element of a container (by index or key, or by a range), a
// closure capture and any conversion (`convert`: the conversions are not told apart by their step, so a conversion to an interface or
// between a string and a byte slice counts too). In the languages of tellsContainerCells, a hop whose notes are all
// container_element_imprecision is still plain: the note says the elements are not told apart, not that the
// fields of one are mixed. A call through an interface (dynamic_dispatch) counts too when dynamicOK (the cell is small:
// maxDynamicKeepCell). A write through a pointer that is followed by its alias (pointer_alias) does not: counting these as plain
// made KeepShape true for the output of almost every function of a large program, and the analysis became slower with the same
// findings. The note that applying a summary adds is not read (aliasTold): it says what a path went through and leaves
// the shape as it was. None of a model, an unmodeled call or the like is plain: they carry the whole of what they read
// into one cell.
func (s *state) flatCauseOf(l Loc, e Elem, dynamicOK bool) flatCause {
	cur := ref{l, e}
	lang := ir.LangOf(ir.FuncID(s.fn.ID))
	goFn := lang == ir.LangGo
	for n := 0; n < maxPathSteps; n++ {
		w := s.whyOf(cur)
		if w == nil {
			return flatNoWhy
		}
		if w.flat != flatNone {
			return w.flat
		}
		keptByModel := false
		if w.rare != nil {
			if w.rare.model != nil {
				if !w.rare.keepsShape {
					return flatModel
				}
				keptByModel = true
			}
			if c := flatCauseOfNotes(w.rare.notes, lang, dynamicOK, w.rare.aliasTold); c != flatNone {
				return c
			}
		}
		switch d := w.desc; {
		case keptByModel:
		case d == "return", d == "param", d == "load", d == "store", d == "copy", d == "phi", d == "read field", d == "append", d == "put element":
		case goFn && (d == "read element" || d == "range value"):
			// an element read is a copy of the element: its fields keep their places (`return m["a"]`)
		case w.rare != nil && w.rare.keepsShape:
			// a copy of the captured fields of a closure, or of what a call hands out of a collection (readElems)
		case d == "closure capture" || d == "convert":
			if !goFn {
				if d == "convert" {
					return flatGoOnly
				}
				return flatClosure
			}
		case w.kind == stepCall && !strings.Contains(d, "unmodeled"):
		case strings.Contains(d, "unmodeled"):
			return flatUnmodeled
		case d == "operation":
			return flatOperation
		default:
			return flatOtherStep
		}
		if w.from == nil {
			return flatNone
		}
		cur = *w.from
	}
	return flatPathLong
}

// maxDynamicKeepCell is how many elements a cell of a summary may hold for a hop with a dynamic_dispatch note to still count as
// plain in flatCauseOf (the number of elements of the cell of the output, not of the whole function). A cell of a few elements is a
// record that is passed through an interface call (`Receiver.Receive(rec)`), and its fields have to stay apart; a cell of many is
// a large configuration or message that goes through the functions of a client library, where keeping the fields apart makes a
// cell for each of them and the analysis of the Google Cloud clients (testdata/gcp) became visibly slower and used more memory, with the same findings.
const maxDynamicKeepCell = 16
