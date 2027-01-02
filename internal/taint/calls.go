package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"

	"github.com/yagihash/rivus/internal/sites"
)

// callCtx is a call with its operands laid out.
type callCtx struct {
	in    *sg.Instr
	recv  *sg.Value   // nil for plain functions
	args  []*sg.Value // receiver excluded
	roots []Root      // one per result
	sym   string
	// written: recv and args are the operands of in as the code writes them (callOf), not values that stand for what a
	// function that is not read, or a row of calls, hands to a function (which may be another value than the one named).
	written bool
	// made: the closure's summary is applied where the closure is made (C-7), not at a call: what
	// it throws goes to no handler here, and it has no result to give.
	made bool
	// throwsUp: a panic of the function applied (OutThrow) goes to the caller's handler although the call is made(): the
	// standard library function that calls it does not recover it (ir.StdCallRecoversPanic).
	throwsUp bool
	// rd: the callback of a row of calls, whose outputs go where the row says (callrows.go)
	rd *redirect
	// noResult: the body is read for what it does to the sinks, the arguments, the receiver and
	// the globals, and what it returns is dropped (the rule is a sanitizer: it says the result is clean)
	noResult bool
	// clean: the places of the operands that the rows of a sanitizer write, in a direct call: what the body writes there is
	// dropped as what it returns is (sanitized.go)
	clean []Loc
	// checkedElems: the single variadic arguments that the rows name, told apart at each destination (sanitized.go)
	checkedElems checkedElems
	// cellCands: the cell of the called value gave candidates (applyFuncCells), so the call is told apart from one that nothing is known of
	cellCands bool
	// goEnv: the alloc of the environment of the closure (Rust) that a callback of mode go runs, nil for the others
	goEnv *sg.Value
	// only: the call is seen as a call of this one function, not of all that the instruction may run (calledFns).
	only *callee
	// standard: the move that is applied is one of a standard library model of rivus (ofMove)
	standard bool
}

// throwsHere says whether what the call throws is thrown by the function that has the call: not where a callback row says
// that it does not leave, and not from a go statement (a panic of another goroutine).
func (c *callCtx) throwsHere() bool {
	return (c.rd == nil || !c.rd.noThrow) && (!c.made || c.throwsUp) && (c.in.IR == nil || !c.in.IR.Go)
}

// ofMove is c while a move of a row is applied (model.Flow.Standard).
func (c *callCtx) ofMove(fl model.Flow) *callCtx {
	c2 := *c
	c2.standard = fl.Standard
	return &c2
}

// argv lists the operands in parameter order (receiver first).
func (c *callCtx) argv() []*sg.Value {
	var out []*sg.Value
	if c.recv != nil {
		out = append(out, c.recv)
	}
	return append(out, c.args...)
}

// shape is the call as sites.Arg0 counts its operands (argv).
func (c *callCtx) shape() sites.CallShape {
	s := sites.CallShape{N: len(c.args), Dynamic: c.in.Callee != nil && c.in.Callee.Kind == ir.CalleeDynamic, HasRecv: c.recv != nil}
	if c.recv != nil {
		s.N++
	}
	return s
}

// argsAs are the arguments of the call as a row counts them, from its arg0: with self first where the row says so.
func (c *callCtx) argsAs(selfFirst bool) []*sg.Value {
	if c.recv != nil && sites.Arg0(c.shape().Dynamic, true, selfFirst) == 0 {
		return c.argv()
	}
	return c.args
}

// builtinName is the name of the builtin a call is of, or "".
func builtinName(ci *sg.Instr) string {
	if ci.Callee.Kind == ir.CalleeStatic && ci.Callee.Func == "" && strings.HasPrefix(ci.Callee.Symbol, "builtin.") {
		return strings.TrimPrefix(ci.Callee.Symbol, "builtin.")
	}
	return ""
}

func (s *state) call(ci *sg.Instr) {
	cc := s.callOf(ci)

	// A call only reads the cells its operands point to. If none of them
	// changed since the last time, applying the callee again would add
	// nothing: skip it. This matters for functions with many calls, which
	// are otherwise revisited in every iteration of the fixed point.
	before := s.callSig(cc)
	if s.skips(ci, before) {
		return
	}
	prev, ok := s.callSigs[ci]
	s.hadOnly = ok && before.onlyHadSince(prev)
	s.callBody(cc)
	s.hadOnly = false
	s.applied(ci, before, s.callSig(cc))
}

// callOf is the call as what is applied at it sees it: the name the rules know the callee by, and its operands.
func (s *state) callOf(ci *sg.Instr) *callCtx {
	cc := &callCtx{in: ci, sym: ci.Callee.Symbol, written: true}
	if builtinName(ci) != "" {
		cc.sym = "" // a builtin has no symbol the rules could name
	}
	if cc.sym == "" {
		cc.sym = s.replacedClosureName(ci)
	}
	cc.recv, cc.args = ci.Recv(), ci.CallArgs()
	cc.roots = callRoots(ci)
	if vc := ci.Callee.ValueCands; ci.Callee.Kind == ir.CalleeValue && len(vc) == 1 {
		// A call of a function value that can reach one function is a call of it.
		cc = s.valueCtx(cc, vc[0])
	}
	return cc
}

// paramOperands are the operands of the call in the order of the parameters of fn (the values its closure captured follow them):
// the one that is the value being called is not among them.
func (c *callCtx) paramOperands(fn *sg.Func) []*sg.Value {
	args := c.argv()
	if callee := c.in.Callee; callee != nil && callee.RecvBox && len(args) > 0 && !ir.IsClosureID(fn.ID) {
		// a function item that a box holds takes the arguments of the call, not the box (a closure takes it as its environment)
		args = args[1:]
	}
	return args
}

// paramValues is what the parameters of fn, and then the values it captured (bindings), are at the call: the list that an
// index of a summary (AliasOut.Param, Index) counts in. The operands of the instruction (sg.Instr.Args) are not that list:
// of a call of a function value they begin with the value that is called.
func (c *callCtx) paramValues(fn *sg.Func, bindings []*sg.Value) []*sg.Value {
	return append(c.paramOperands(fn), bindings...)
}

// valueCtx is the call seen as a call of the candidate: the rules name it, and
// a method taken as a function has the receiver as its first argument.
func (s *state) valueCtx(cc *callCtx, c ir.ValueCand) *callCtx {
	x := *cc
	x.sym = c.Symbol
	x.only = &callee{string(c.ID), s.eng.prog.ByID[string(c.ID)]}
	if c.Recv && cc.recv == nil && len(cc.args) > 0 {
		x.recv, x.args = cc.args[0], cc.args[1:]
	}
	return &x
}

// callSignature is what is compared to tell whether applying a call again could add or lower anything.
type callSignature struct {
	elems  int // changes whenever something is added to a cell the call reads; the versions only grow, so their sum is enough
	lowers int // changes whenever a mark gets lower in one (flowmark.go), which adds nothing
	had    int // state.hadVer: whose data a function that is not read had
}

// onlyHadSince says whether prev and g differ in what a function that is not read had, and in nothing else.
func (g callSignature) onlyHadSince(prev callSignature) bool {
	return g.had != prev.had && g.elems == prev.elems && g.lowers == prev.lowers
}

func (g *callSignature) read(s *state, r Root) {
	g.elems += s.rootVer[r]
	g.lowers += s.lowerVer[r]
}

// skips says whether the call at in is not applied: nothing it reads got an element since it was, and no mark got lower
// there. Applying it again for a lower mark joins reasons once more, so the reasons of a run with marks may differ a
// little from those of one without.
func (s *state) skips(in *sg.Instr, now callSignature) bool {
	prev, ok := s.callSigs[in]
	return ok && prev == now
}

// applied remembers what the call at in was applied to, unless applying it added to what it reads. What a function that
// is not read had may have grown meanwhile: the signature from before is kept, which does not skip the next application.
func (s *state) applied(in *sg.Instr, before, after callSignature) {
	if before.elems != after.elems {
		delete(s.callSigs, in)
		return
	}
	if s.callSigs == nil {
		s.callSigs = map[*sg.Instr]callSignature{}
	}
	s.callSigs[in] = before
}

func (s *state) callSig(cc *callCtx) callSignature {
	sig := callSignature{elems: 1, had: s.hadVer}
	add := func(v *sg.Value) {
		for _, l := range s.locs(v) {
			sig.read(s, l.Root)
		}
		sig.elems += s.markSig(v, cc.in)
	}
	for _, v := range cc.argv() {
		add(v)
	}
	if s.resWatch[cc.in] {
		// the callee reads what is put into its result later (resultseed.go)
		for _, r := range cc.roots {
			sig.read(s, r)
		}
	}
	for _, b := range cc.in.Bindings {
		add(b)
	}
	// the values that the closures given to a callback row captured are read by the call too
	for _, b := range s.callBindings(cc) {
		add(b)
	}
	// the value that is called is read for the function values it holds (funccells.go), and for the values that the
	// closures it holds captured (capcells.go)
	if s.funcCellCall(cc.in) || ((s.capCellsOn() || s.inGoDep() && len(s.eng.returnedCaps().closures) > 0) && cc.in.Callee.Kind == ir.CalleeValue && len(cc.in.Args) > 0) {
		add(cc.in.Args[0])
	}
	// a deferred call reads what this function throws: what recover() in the callee returns (recover.go)
	if cc.in.IR != nil && cc.in.IR.Defer {
		sig.read(s, excRoot())
	}
	return sig
}

// callee is a function a call may reach; fn is nil when it has no body in
// the program.
type callee struct {
	id string
	fn *sg.Func
}

func (s *state) callBody(cc *callCtx) {
	ci := cc.in
	if s.eng.opts.CharTaint && builtinName(ci) == "" {
		// -char-taint: a call that reads one character of a text gives one; a model or a call with no body makes no
		// character of its operands (a length, a count, a parse); the summary of a function is applied as it is (applySummary)
		prevMark, prevNo := s.markChar, s.noChar
		s.markChar, s.noChar = ci.IR != nil && ci.IR.CharRead, !(ci.IR != nil && ci.IR.CharRead)
		defer func() { s.markChar, s.noChar = prevMark, prevNo }()
	}

	// Sources and sinks matched by the rules at this call.
	sitesHere := s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: ci.IRBlock, Instr: ci.IRIndex}]
	if why, ok := s.eng.sites.UnresolvedCallbacks[sites.IRInstr{Func: s.fn.IR.ID, Block: ci.IRBlock, Instr: ci.IRIndex}]; ok {
		// a callback_param source names this call, and the function it is given was not found
		if !s.inDep() {
			s.newNote(ci, KindUnresolvedCallee, why, cc.sym)
		}
	}
	for _, site := range sitesHere {
		if site.Given != nil && site.Role == sites.RoleSource {
			// a source that the call is given and calls: what the function returns is put where the row sends it
			for _, d := range s.callRowDests(cc, site.RetTo) {
				// only a root is known to have the type of its variable: a place inside it is of another type
				var typ ir.TypeID
				if d.Path == "" {
					typ = typeOf(d.Root.V)
				}
				s.addSource(d, site, site.Src, typ, s.origin(ci.Pos, "source: "+site.Symbol))
			}
			continue
		}
		if site.Given != nil {
			// a sink of the function that the call is given and calls: it reads what the call fills its parameters with
			ops := cc.argv()
			for _, with := range site.Given {
				x := *cc
				x.sym, x.recv = site.Symbol, nil
				x.args = make([]*sg.Value, len(with))
				for k, o := range with {
					if o >= 0 && o < len(ops) {
						x.args[k] = ops[o]
					} else {
						x.args[k] = &sg.Value{Kind: sg.KUndef}
					}
				}
				s.checkSink(&x, site)
			}
			continue
		}
		// a site on a call of a function value is for one of the functions it may reach
		sc := cc
		if site.Callee != "" && ci.Callee.Kind == ir.CalleeDynamic {
			// a site on a call through an interface is for one of its implementations
			x := *cc
			x.sym = site.Symbol
			sc = &x
			if site.Role == sites.RoleSink && !exactCall(ci) {
				// the flow reaches the sink if the call goes to this implementation: the
				// finding says it is one of the candidates
				d := s.newNote(ci, KindDynamicDispatch, "call through an interface or function value", cc.sym)
				for _, id := range ci.Candidates {
					d.Candidates = append(d.Candidates, string(id))
				}
				sort.Strings(d.Candidates)
				s.sinkNotes = []*Uncertainty{d}
				s.checkSink(sc, site)
				s.sinkNotes = nil
				continue
			}
		} else if site.Callee != "" {
			for _, c := range ci.Callee.ValueCands {
				if string(c.ID) == site.Callee {
					sc = s.valueCtx(cc, c)
				}
			}
		}
		switch site.Role {
		case sites.RoleSource:
			outOnly := false
			for _, src := range site.Src {
				outOnly = outOnly || len(src.Out) > 0
			}
			// a source with out: the call fills the arguments it names (the
			// result is the error or the count, not the data)
			if !outOnly {
				// a number or a bool beside the data (`v, ok := src()`) is not an input that became one: it
				// holds nothing that the label could follow, and no stop is recorded for it
				beside := false
				for _, r := range cc.roots {
					if !s.numericRoot(r) {
						beside = true
					}
				}
				for _, r := range cc.roots {
					if beside && s.numericRoot(r) {
						continue
					}
					s.addSource(Loc{r, ""}, site, site.Src, typeOf(r.V), s.origin(ci.Pos, "source: "+site.Symbol))
				}
			}
			for _, src := range site.Src {
				args := sc.argsAs(src.SelfFirst)
				for _, i := range src.Out {
					if i >= len(args) {
						continue
					}
					v := args[i]
					dsts := append(append([]Loc(nil), s.writeLocs(v)...), s.pointeeOfInterface(v)...)
					direct, alias := s.loadedPointees(v)
					dsts = append(append(dsts, direct...), alias...)
					// variadic destinations: the pointers are the elements of
					// the slice the call was given (rows.Scan(&a, &b))
					elems, _ := s.sliceElemDests(v)
					dsts = append(dsts, elems...)
					s.noteUnknownDest(ci, v)
					s.noteHeldInModelDest(ci, v)
					for _, e := range s.variadicElems(v) {
						s.noteUnknownDest(ci, e)
						s.noteHeldInModelDest(ci, e)
					}
					for _, d := range dsts {
						s.addSource(d, site, filling(site.Src, sc, v), typeOf(v), s.origin(ci.Pos, "source: "+site.Symbol+" (fills an argument)"))
					}
				}
			}
		case sites.RoleSink:
			s.checkSink(sc, site)
		}
	}

	if name := builtinName(ci); name != "" {
		s.builtin(cc, name)
		return
	}
	if ci.Callee.Kind == ir.CalleeValue && len(ci.Callee.ValueCands) > 1 {
		s.valueCandidates(cc)
		return
	}
	s.notePause(cc)
	// the function values that the cell of the called value holds are called, besides what follows (funccells.go)
	s.applyFuncCells(cc)
	rules := s.eng.rules
	// a package whose body is not read: what it may call back is applied where the model does not say it
	s.replacedCallbacks(cc)
	// and what it may call back that it is given inside a value (replacedfields.go)
	s.replacedHeldFuncs(cc)
	// the methods that the standard library calls on what it is given (fmt, errors, sort)
	s.applyImplicit(cc)
	// a client that may send through a RoundTripper of the program (roundtripper.go)
	s.noteOwnRoundTripper(cc)
	modelled := cc.sym != "" && rules.HasModel(cc.sym) && !ownImplStandsForModel(ci)
	if modelled {
		s.applyModel(cc)
		// The function may also be code of the project: one that is called directly, or an implementation of a method of
		// an interface or trait that the model describes (Iterator::next, io.Writer.Write, http.Handler.ServeHTTP of a type
		// of the project). The model says what it says of the function (of the implementations outside the code), and the
		// code of the project's own is read (a sanitizer's with its result dropped: noResult; that of its dependencies only
		// where read_anyway keeps the row: the model is what says what they do). The two are joined, so what the model gives is never lost: a model that says
		// `moves: none` leaves the body alone to say what happens.
		fns, _ := s.callees(ci)
		if ci.Callee.Kind == ir.CalleeDynamic || staticImplOfModelledTrait(ci) {
			s.noteDepBodies(ci, cc, fns)
		}
		if ci.Callee.Kind == ir.CalleeDynamic && len(fns) == 0 && ir.LangOf(s.fn.IR.ID) == ir.LangGo {
			// The call has no candidate (the value came out of a library whose body is not read: errors.Unwrap): the model is
			// all that says what happens, and the place says that the callee is not known, as for a call that has no model.
			// Only for the method of an interface of Go (the language of the function that holds the call): the Dart curated cases hold that the model of a method of a class of
			// the SDK (num.toInt) covers the call, and a model of the other languages is read the same way until they say otherwise.
			// It does not depend on what flows in, as the call graph's "no_candidates" does not.
			s.noCandidates(cc)
		}
		if len(s.bodiesRead(cc.sym, fns)) == 0 {
			return
		}
	}

	fns, bindings := s.callees(ci)
	if modelled {
		cc = s.besideRows(cc)
	}
	if modelled {
		fns = s.bodiesRead(cc.sym, fns)
	}
	var withBody []*sg.Func
	for _, c := range fns {
		if c.fn != nil {
			withBody = append(withBody, c.fn)
		}
	}
	if ci.Callee.Kind == ir.CalleeDynamic && cc.written && cc.recv != nil && ir.LangOf(s.fn.IR.ID) == ir.LangDart {
		// the receiver was made as one of the implementations: the others are not run here
		built := s.eng.builtTypes()
		withBody = built.reachable(built.of(cc.recv), withBody, ci.Callee.Inherit)
	}
	// the implementations whose body a rule left out take their rows; the others without a body are guessed
	rowed, bare := s.applyImplRows(cc, fns)
	external := len(bare) > 0
	// A source rule says what the result holds: it is the model. A sink rule says only where a
	// value must not arrive; it says nothing of what the call returns, so a function without a
	// body that has only a sink rule gets the default (what goes in comes out) and the
	// uncertainty of an unmodelled call, like any other (CORE-K).
	ruleOnly := cc.sym != "" && len(rules.CallSources[cc.sym]) > 0

	var notes []*Uncertainty
	var dispatch *Uncertainty
	invoke := ci.Callee.Kind == ir.CalleeDynamic
	if (invoke || len(fns) > 1) && !(exactCall(ci) && len(fns) == 1) {
		dispatch = s.newNote(ci, KindDynamicDispatch, "call through an interface or function value", cc.sym)
		for _, c := range fns {
			dispatch.Candidates = append(dispatch.Candidates, c.id)
		}
		sort.Strings(dispatch.Candidates)
		s.noteNarrowed(dispatch, ci)
		if len(fns) == 0 {
			// The implementations are outside the loaded code (typically
			// the standard library or a dependency). A model for the
			// interface method removes the uncertainty, so this is rivus'
			// to improve, like an unmodeled library call.
			dispatch.Detail = noImplementationKnown + "; a model for the interface method would resolve this"
			dispatch.AttributableTo = AttributableRivus
		}
		notes = append(notes, dispatch)
	}
	if ci.Callee.ClosedWorldDoubt {
		notes = append(notes, s.newNote(ci, KindClosedWorldAssumed, "the call is direct because no other class that is read overrides the member; what was read says that some code was not (a part file, package_config.json, a dependency or the file of a conditional import that was not chosen)", cc.sym))
	}
	if ci.Callee.Kind == ir.CalleeValue && ci.Callee.ValueLimit == ir.ValuePartial {
		// one function was found (several are told by valueCandidates): followed, and said not to be all
		n := s.newNote(ci, KindUnresolvedCallee, ci.Callee.ValueLimitDetail(), "")
		s.keepDepCallers(n, ci.Callee)
		notes = append(notes, n)
	}
	if ci.Callee.Kind == ir.CalleeValue && ci.Callee.ValueElems {
		notes = append(notes, s.newNote(ci, KindContainerImprecision, valueElemsDetail, ""))
	}
	if ci.IR.Go {
		n := s.pathNote(KindConcurrency, goNoteDetail, ci.Pos)
		n.seq = goMark(ci)
		notes = append(notes, n)
	}
	var origin *originSet
	if ci.Callee.Kind == ir.CalleeValue && s.originsOn() && len(ci.Args) > 0 {
		origin = s.originWalk().of(ci.Args[0])
	}
	which := s.dispatchGuards(cc, withBody)
	if n := s.funcIntoDependency(cc, withBody, modelled); n != nil {
		notes = append(notes[:len(notes):len(notes)], n)
	}
	s.droppedNote(cc, withBody)
	s.writtenNote(cc, withBody)
	s.noteReturnImpls(ci, withBody)
	for i, fn := range withBody {
		b := bindings
		if cb, ok := ci.CandidateBindings[fn]; ok {
			b = cb
		}
		if dispatch != nil && s.eng.summaryOf(fn) != nil {
			s.eng.noteApplied(ci, i, len(withBody))
		}
		if origin != nil {
			s.calledEnv = origin.envOf(fn.ID)
		}
		s.applySummary(cc, fn, b, notes, which[fn])
		s.calledEnv = nil
	}
	switch {
	case ruleOnly, modelled:
		// the rule is the model
	case len(fns) == 0 && invoke:
		s.unmodeled(cc, dispatch)
		s.noModelCallbacks(cc)
	case len(fns) == 0 && ci.Callee != nil && ci.Callee.ValueLimit != "":
		// the functions are known and rivus left them out: its limit, not the code's
		note := s.newNote(ci, KindDepthLimit, ci.Callee.ValueLimitDetail(), cc.sym)
		s.unmodeled(cc, note)
		s.keepDepCallers(note, ci.Callee)
		if ci.Callee.ValueLimit == ir.ValueCandidateLimit {
			s.keepDepLimit(note, limitValues, ci.Callee.ValueFound)
			// the callers of this function that pass a function there are told (applySummary)
			for _, p := range ci.Callee.ValueLimitParams {
				if s.limited == nil {
					s.limited = map[int]bool{}
				}
				s.limited[p] = true
			}
		}
	case len(fns) == 0:
		if cc.cellCands {
			s.unmodeledKeepPath(cc, s.newNote(ci, KindUnresolvedCallee, "the called function is not known", cc.sym))
		} else {
			s.unmodeled(cc, s.newNote(ci, KindUnresolvedCallee, "the called function is not known", cc.sym))
		}
		if ci.Callee != nil && ci.Callee.Kind == ir.CalleeValue {
			// the callers of this function that pass something there are told (applySummary)
			for _, p := range ci.Callee.ValueUnresolvedParams {
				if s.unresolved == nil {
					s.unresolved = map[int]bool{}
				}
				s.unresolved[p] = true
			}
		}
	case external:
		ids := externalIDs(fns, rowed, bare)
		kind, detail := externalKind(ids, cc.sym)
		if ci.Callee != nil && ci.Callee.FFI {
			kind, detail = KindFFIBoundary, "the call leaves the language (a foreign function)"
		}
		if sk := s.eng.skippedBody(ids, cc.sym); sk != nil && kind == KindUnmodeledLibraryCall {
			// the function has a body, and the extractor could not read it: not a library call without a model
			kind = KindDependencyBodyUnread
			if !sk.Dependency {
				kind = KindProjectBodyUnread
			}
			detail = "the extractor could not read the body of " + sk.Func + ": " + sk.Why + " (what the function does with the value is not followed)"
		}
		if u := s.eng.replacedUnit(ci); u != "" && kind == KindUnmodeledLibraryCall {
			detail = "the body of the " + u + " is not read (a model file or a flag declares that the models stand for it) and the model has no row for the function"
		}
		detail = namedBare(kind, detail, rowed, bare)
		if !s.implicitStandsForUnmodeled(cc) {
			s.unmodeled(cc, s.newNote(ci, kind, detail, cc.sym))
		}
		// a function value that is given is taken to be called, and its result to reach the result (unmodeledcb.go)
		s.noModelCallbacks(cc)
		if ci.Callee != nil {
			// the function that a parameter holds is called here and no function is known (a box in a field): the callers are told
			s.markUnresolvedParams(ci.Callee.ValueUnresolvedParams)
		}
	case invoke && mayRunSDKImpl(ci):
		// The SDK's own implementations of a member are never among the candidates, so the bodies applied above are not all that
		// may run. Without the default, one class of the code that implements the member (Iterator.current) would drop what
		// every value of the SDK gives through it.
		s.unmodeled(cc, s.newNote(ci, KindUnmodeledLibraryCall, sdkMemberDetail, cc.sym))
		s.noModelCallbacks(cc)
	}
}

// sdkMemberDetail is the detail of the guess at a call of a member of the Dart SDK whose candidates are all code that is read.
const sdkMemberDetail = "the member has no model: the implementations that are read are followed, and those of the Dart SDK are guessed"

// mayRunSDKImpl is ir.MayRunSDKImpl of the call.
func mayRunSDKImpl(ci *sg.Instr) bool {
	var recv ir.TypeID
	if v := ci.Recv(); v != nil {
		recv = v.Type
	}
	return ir.MayRunSDKImpl(ci.Callee.Symbol, recv)
}

// markUnresolvedParams records that the functions held in what is passed at these parameters are called in this function and are not known
// (the callers are told in applySummary).
func (s *state) markUnresolvedParams(params []int) {
	for _, p := range params {
		if s.unresolved == nil {
			s.unresolved = map[int]bool{}
		}
		s.unresolved[p] = true
	}
}

// exactCall says that a call through an interface reaches its one candidate for certain (ir.Callee.Exact): it is
// not a dynamic dispatch.
func exactCall(ci *sg.Instr) bool {
	return ci.Callee != nil && ci.Callee.Kind == ir.CalleeDynamic && ci.Callee.Exact && len(ci.Candidates) == 1
}

// valueCandidates is a call of a function value that may reach several
// functions, found from the function itself (they were copied or chosen in it:
// every one is reached), or from the callers of the function (it is a
// parameter: see valueGuards). What the rules and the models say about each is
// applied, and the call records the uncertainty with the candidates.
func (s *state) valueCandidates(cc *callCtx) {
	ci := cc.in
	rules := s.eng.rules
	cands := ci.Callee.ValueCands
	dispatch := s.newNote(ci, KindDynamicDispatch, "call through an interface or function value", "")
	site := s.eng.candSite(ci)
	dispatch.Candidates = site.shared()
	notes := []*Uncertainty{dispatch}
	if ci.Callee.ValueLimit == ir.ValuePartial {
		// the candidates found are followed, and said not to be all of them
		n := s.newNote(ci, KindUnresolvedCallee, ci.Callee.ValueLimitDetail(), "")
		s.keepDepCallers(n, ci.Callee)
		notes = append(notes, n)
	}
	if ci.Callee.ValueElems {
		notes = append(notes, s.newNote(ci, KindContainerImprecision, valueElemsDetail, ""))
	}
	if ci.IR.Go {
		n := s.pathNote(KindConcurrency, goNoteDetail, ci.Pos)
		n.seq = goMark(ci)
		notes = append(notes, n)
	}
	guards := s.valueGuards(ci)
	var external []string
	// sel are the places of the candidates that are applied, in the order of ValueCands, when not all of them are
	sel, narrowed := s.specCandidates(ci.Callee, site)
	s.noteCandidateParams(site, ci.Callee)
	var origin *originSet
	if s.originsOn() && !ci.Callee.ValueElems && len(ci.Args) > 0 {
		origin = s.originWalk().of(ci.Args[0])
	}
	if origin != nil {
		if of := site.ofOrigin(origin); len(of) == 0 {
			origin = nil // none of the candidates: not what the walk knows of
		} else if narrowed {
			sel = intersect(of, sel)
		} else {
			sel, narrowed = of, true
		}
	}
	n := len(cands)
	if narrowed {
		n = len(sel)
	}
	s.eng.candidatesExamined.Add(int64(n))
	for k := range n {
		i := k
		if narrowed {
			i = sel[k]
		}
		c := cands[i]
		var calledEnv []*originSet
		if origin != nil {
			calledEnv = origin.envOf(string(c.ID))
		}
		if s.spec != nil {
			s.eng.specValueApplies.Add(1)
		}
		cx := s.valueCtx(cc, c)
		modelled := cx.sym != "" && rules.HasModel(cx.sym)
		if modelled {
			s.eng.noteApplied(ci, i, len(cands))
			s.applyModel(cx)
			if !rules.KeepsBody(cx.sym) {
				continue
			}
		}
		if fn := s.eng.prog.ByID[string(c.ID)]; fn != nil {
			b := []*sg.Value(nil)
			if cb, ok := ci.CandidateBindings[fn]; ok {
				b = cb
			}
			if !modelled && s.eng.summaryOf(fn) != nil {
				s.eng.noteApplied(ci, i, len(cands))
			}
			if modelled {
				cx = s.besideRows(cx)
			}
			s.calledEnv = calledEnv
			s.applySummary(cx, fn, b, notes, guards[string(c.ID)])
			s.calledEnv = nil
			continue
		}
		if modelled || cx.sym != "" && len(rules.CallSources[cx.sym]) > 0 {
			continue // the rule is the model
		}
		external = append(external, string(c.ID))
	}
	if len(external) > 0 {
		kind, detail := externalKind(external, "")
		s.unmodeled(cc, s.newNote(ci, kind, detail, ""))
	}
}

// externalKind tells why a call to a function without a body cannot be
// followed: a missing model, reflection, or a foreign function interface.
func externalKind(ids []string, sym string) (kind, detail string) {
	for _, id := range ids {
		if strings.HasPrefix(id, "C.") || strings.Contains(id, "._Cfunc_") || strings.Contains(id, "._Cgo_") {
			return KindFFIBoundary, "the call leaves Go (cgo)"
		}
	}
	if strings.HasPrefix(sym, "reflect.") || strings.HasPrefix(sym, "(reflect.") || strings.HasPrefix(sym, "(*reflect.") {
		return KindReflection, "reflection decides at run time what happens"
	}
	return KindUnmodeledLibraryCall, "the function has no body and no model"
}

func callRoots(ci *sg.Instr) []Root {
	out := make([]Root, len(ci.Dsts))
	for i, d := range ci.Dsts {
		out[i] = own(d)
	}
	return out
}

// callees resolves the possible functions called, and the values captured
// by the closure when the callee is a closure created right there.
func (s *state) callees(ci *sg.Instr) ([]callee, []*sg.Value) {
	if ci.StaticID != "" {
		return []callee{{string(ci.StaticID), ci.Static}}, ci.Bindings
	}
	var out []callee
	for _, id := range ci.Candidates {
		out = append(out, callee{string(id), s.eng.prog.ByID[string(id)]})
	}
	return out, nil
}

// inDep says that this state is of a function of a dependency. What such a function makes as an uncertainty is not
// in the output (collect skips the states of the dependencies, and keepEarlier only adds what was there), so
// the state does not hold it: a note that a call site uses on the way of a flow (the return value of newNote) is still
// made, a note that nobody uses (the call sites that drop the return value) is not made at all, with its detail.
// The exceptions are the notes of a call left out over a limit on function values: the state holds them and they are in
// the output (deplimit.go).
func (s *state) inDep() bool { return s.fn != nil && s.fn.Dep }

func (s *state) newNote(in *sg.Instr, kind, detail, symbol string) *Uncertainty {
	u := newUncertainty(kind, detail, symbol)
	u.Func = s.eng.funcID(s.fn)
	u.pos = in.Pos
	if !s.inDep() {
		s.uncertain = append(s.uncertain, u)
	}
	return u
}

func valuesLocs(s *state, vals []*sg.Value) []Loc {
	var out []Loc
	for _, v := range vals {
		out = append(out, s.locs(v)...)
	}
	return out
}

func orUnknown(s string) string {
	if s == "" {
		return "<unknown>"
	}
	return s
}

// pointeeOfInterface is where a pointer that was converted to an interface
// (json.Unmarshal(b, &x): the argument is any(&x)) points: a model that writes
// to the argument writes to what the pointer refers to. An interface variable that
// holds a pointer of its own in each branch points to what all of them point to.
func (s *state) pointeeOfInterface(v *sg.Value) []Loc {
	var out []Loc
	for _, p := range ifacePointers(v) {
		out = append(out, s.writeLocs(p)...)
	}
	return out
}

// variadicElems are the values that were stored into the slice v is a view of,
// when v is the slice of a variadic call made in this function: the pointers a
// call like rows.Scan(&a, &b) is given. Memory does not alias in the
// analysis (a pointer stored in a slice is its content), so the places they
// point to are found here, where they were stored.
func (s *state) variadicElems(v *sg.Value) []*sg.Value { return variadicElems(s.fn, v) }

func variadicElems(fn *sg.Func, v *sg.Value) []*sg.Value {
	for i := 0; i < 4 && v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCopy && len(v.Instr.Args) == 1; i++ {
		v = v.Instr.Args[0]
	}
	if v == nil || v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpAlloc {
		return nil
	}
	var out []*sg.Value
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpIndexStore && len(in.Args) >= 3 && in.Args[0] == v {
				out = append(out, in.Args[2])
			}
		}
	}
	return out
}

// noImplementationKnown is the first half of the detail of a dynamic_dispatch that has no candidate.
const noImplementationKnown = "no implementation is known: the implementations are outside the loaded code"

// noCandidates records, at a call through an interface that has no candidate and whose method has a model, the dynamic_dispatch
// that an unmodelled call gets in callBody (the same attributable_to): the model says what the unknown implementations do, and
// the place says that no implementation is known.
func (s *state) noCandidates(cc *callCtx) {
	d := s.newNote(cc.in, KindDynamicDispatch, "call through an interface or function value", cc.sym)
	d.Detail = noImplementationKnown + "; the model of the interface method says what they do"
	d.AttributableTo = AttributableRivus
}
