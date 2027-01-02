package taint

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/libfacts"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// --- builtins ---

func (s *state) builtin(cc *callCtx, name string) {
	args := cc.args
	switch name {
	case "append":
		if len(args) == 0 || len(cc.roots) == 0 {
			return
		}
		res := []Loc{{cc.roots[0], ""}}
		s.copyLocs(s.locs(args[0]), res, "append", cc.in)
		if len(args) > 1 {
			if pointerLike(args[1]) {
				// the elements come after the ones of the first argument: they are not at the places they were
				s.shifted = true
				if cc.in.IR != nil {
					s.shiftAt = cc.in.IR.Elem // the length of the first argument + 1, when known (goir/slicelen.go)
				}
				s.shiftKey = s.appendKeySeg(cc.in) // the element has the key of a search: its cell (keyindex.go)
				s.copyLocs(s.locs(args[1]), res, "append", cc.in)
				s.shifted, s.shiftAt, s.shiftKey = false, 0, ""
			} else {
				s.put(Loc{cc.roots[0], "/[]"}, s.flatten(s.locs(args[1])), s.whyFn(cc.in, "append"))
			}
		}
	case "copy":
		if len(args) < 2 {
			return
		}
		dst := s.locs(args[0])
		reached := s.addWriteAlias(nil, args[0])
		if pointerLike(args[1]) {
			told := map[Loc]bool{}
			for _, d := range dst {
				told[d] = reached.covers(d)
			}
			s.copyLocsTold(s.locs(args[1]), dst, "copy", cc.in, nil, told)
		} else {
			hop := s.whyFn(cc.in, "copy")
			for _, d := range dst {
				s.put(Loc{d.Root, pathJoin(d.Path, "[]")}, s.flatten(s.locs(args[1])), func(f found) *why {
					if reached.covers(d) {
						return s.withToldAliasNote(hop(f), cc.in.Pos)
					}
					return hop(f)
				})
			}
		}
	case "ssa:wrapnilchk":
		if len(args) > 0 && len(cc.roots) > 0 {
			s.copyLocs(s.locs(args[0]), []Loc{{cc.roots[0], ""}}, "alias", cc.in)
		}
	case "min", "max":
		// the result is one of the arguments (a string compared, a number: the number stops where it does)
		for _, a := range args {
			if len(cc.roots) > 0 {
				s.copyLocs(s.locs(a), []Loc{{cc.roots[0], ""}}, name, cc.in)
			}
		}
	case "unsafe.String", "unsafe.Slice", "unsafe.StringData", "unsafe.SliceData", "unsafe.Add":
		// unsafe.String / Slice / StringData / SliceData / Add (the Go extractor names them with the package): the result is made of the first argument (the
		// pointer, or the data); the length does not flow
		if len(args) > 0 && len(cc.roots) > 0 {
			s.copyLocs(s.locs(args[0]), []Loc{{cc.roots[0], ""}}, "unsafe."+name, cc.in)
		}
	case "len", "cap":
		// the length of what is measured depends on it. A number is followed only with -numeric-taint (the sink of a rule that asks for a size
		// or a count): without it the number stops where a number does and nothing needs to flow
		// The structure of the argument is kept on the number (copyLocs, not flatten): a number has no paths, so every read of it collects all
		// below its root and the shape changes nothing that is found
		if s.eng.opts.NumericTaint && len(args) > 0 && len(cc.roots) > 0 {
			s.copyLocs(s.locs(args[0]), []Loc{{cc.roots[0], ""}}, name, cc.in)
		}
	case "complex", "real", "imag", "delete", "clear", "close", "print", "println", "ssa:deferstack":
		// a number, or no result: nothing flows (the number stops where a number does)
	case "recover":
		// the value of the panic of the frame that defers this function (recover.go)
		s.recoverCall(cc)
	default:
		// a builtin that this version does not know (a Go that has more of them): the result is taken to come from the
		// arguments, more than the truth and never less, and it is said, on the way of the flow
		note := s.newNote(cc.in, KindUnsupported, "an unknown builtin function (builtin."+name+"): its result is taken to come from its arguments", "")
		if len(cc.roots) > 0 && len(args) > 0 {
			s.put(Loc{cc.roots[0], ""}, s.flatten(valuesLocs(s, args)), s.whyNote(cc.in, "builtin "+name+" (not known)", note))
		}
	}
}

// --- models ---

func (s *state) applyModel(cc *callCtx) {
	s.noteStreamCall(cc)
	rules := s.eng.rules
	// a call through a trait whose model names the receiver arg0 (Rust): the receiver is the first of the
	// operands, as it is for a call of the function itself (Iterator::next, IntoIterator::into_iter). A row of
	// checks counts so by its own set too: a function that only has checks has no flow row that marks it.
	counted := func(selfFirst bool) *callCtx {
		args := cc.argsAs(selfFirst)
		if len(args) == len(cc.args) {
			return cc
		}
		c2 := *cc
		c2.recv, c2.args = nil, args
		return &c2
	}
	flowsCtx := counted(rules.SelfFirst[cc.sym])
	for _, san := range rules.Sanitizers[cc.sym] {
		cc := counted(san.SelfFirst || rules.SelfFirst[cc.sym])
		flows := san.FlowsFor(cc.recv != nil)
		o := opOf(san)
		s.applyFlows(cc, flows, &o, "sanitized by "+cc.sym, modelRef(cc.sym, model.RoleSanitizer, san.Provenance))
	}
	cc = flowsCtx
	for _, p := range rules.Propagators[cc.sym] {
		p := p
		if p.Boundary != "" {
			s.newNote(cc.in, KindStoredDataBoundary, "data moves between the code and a data store here; what is read back is not followed unless a source rule says what comes from it", cc.sym)
		}
		s.suppressedByCut(cc, &p, modelRef(cc.sym, model.RolePropagator, p.Provenance))
		if s.vecOfKeyedElems(cc, modelRef(cc.sym, model.RolePropagator, p.Provenance)) {
			continue
		}
		if p.Reorders {
			s.mixElems(cc)
		}
		if p.Pure {
			// nothing flows: that is the model. When what comes out is a number or a bool, and what went
			// in came from a source, this is where the input becomes a number: said, where it happens
			if len(p.NumericFlows) == 0 || !s.eng.opts.NumericTaint {
				s.noteNumericStopOfPure(cc)
			}
			// ... but a function that is pure may still move the elements it was given (a sort)
			s.mixElems(cc)
		} else if len(p.Flows) > 0 && !(p.FlowsUnlessBody && s.calleeHasBody(cc)) {
			// FlowsUnlessBody: a callee whose body is read says what happens (the join of calls.go reads it, a dependency's too: a path
			// dependency of the workspace is one, with the same impl): nothing is added here. The std types have no body: the
			// model is theirs. Only Flows are skipped here: validation refuses a row with the flag that has NumericFlows, Calls, Pure, Reorders
			// or Boundary, so nothing else of the row is applied to a callee with a body
			if mref := modelRef(cc.sym, model.RolePropagator, p.Provenance); !s.applyURLString(cc, p.Flows, mref) {
				s.applyFlows(cc, s.handOutElems(cc, s.holdInElems(cc, p.Flows)), nil, "", mref)
			}
			if len(p.NumericFlows) == 0 || !s.eng.opts.NumericTaint {
				s.noteNumericStopOfUncovered(cc, p.Flows)
			}
			s.markUnreadParsed(cc, p.Flows)
		}
		if s.eng.opts.NumericTaint && len(p.NumericFlows) > 0 {
			s.applyFlows(cc, p.NumericFlows, nil, "", modelRef(cc.sym, model.RolePropagator, p.Provenance))
		}
		for i := range p.Calls {
			s.applyCallRow(cc, &p, i, modelRef(cc.sym, model.RolePropagator, p.Provenance))
		}
	}
}

// holdInElems returns the flows of a propagator that are still to be applied at a call that says the receiver holds one of
// its arguments as an element (ir.Instr.HeldArg): the model's move of it to the receiver as a whole is replaced by a copy
// into the elements, field by field. The pointer that the element holds is enough for a read of the element as an object,
// but a read of it as a value that names no class (Dart's Object or dynamic, a type parameter) reads the element cell, which
// has to hold the fields itself. Only a move of a model of rivus's own with nothing else said is replaced:
// a move that a user or a pack wrote is made as written.
func (s *state) holdInElems(cc *callCtx, flows []model.Flow) []model.Flow {
	in := cc.in
	if in.HeldArg == 0 {
		return flows
	}
	whole := model.Flow{From: "arg" + strconv.Itoa(in.HeldArg-1), To: "recv", Standard: true}
	if !slices.Contains(flows, whole) {
		return flows
	}
	s.copyLocs(s.locs(in.Args[in.HeldArg]), suffix(s.writeLocs(in.Args[0]), "[]"), "put element", in)
	return slices.DeleteFunc(slices.Clone(flows), func(fl model.Flow) bool { return fl == whole })
}

// handOutElems returns the flows of a propagator that are still to be applied at a call that hands out what its operand
// holds (ir.Instr.Elems): a model of rivus's own that moves the operand or its elements as a whole would add every field of
// every element to where they go, so what the operand holds is moved field by field instead. A move that a user or a pack
// wrote is made as written.
func (s *state) handOutElems(cc *callCtx, flows []model.Flow) []model.Flow {
	if !cc.in.Elems.HandsOut() {
		return flows
	}
	// the operand as a model names it, and where the model moves it
	names, to := []string{"recv", "recv[]"}, "result"
	switch {
	case cc.in.Elems == ir.ElemsEntries && cc.recv != nil:
		names, to = []string{"arg0"}, "recv"
	case cc.recv == nil:
		// the argument of a constructor (whose rows may say `args`: the other arguments are flags)
		names = []string{"arg0", "arg0[]", "args"}
	}
	rest := slices.DeleteFunc(slices.Clone(flows), func(fl model.Flow) bool {
		return fl.Standard && fl.To == to && slices.Contains(names, fl.From)
	})
	if len(rest) < len(flows) {
		s.readElems(cc)
	}
	return rest
}

// elemsOperand is the operand whose holdings a call hands out: the first one, but for a call that puts the entries of
// its argument in the receiver (`o.addAll(m)`).
func elemsOperand(cc *callCtx) *sg.Value {
	if cc.in.Elems == ir.ElemsEntries && cc.recv != nil && len(cc.in.Args) > 1 {
		return cc.in.Args[1]
	}
	return cc.in.Args[0]
}

// readElems puts what a call hands out where it goes. The operand is moved field by field, its root too: a value tainted as
// a whole is there, and so is what a model put into the result itself and not in the cells (`List.filled`). The copies keep
// the shape, so that the fields of the elements stay apart where the operand is a parameter or a field too. An element is
// also what a cell of the operand holds. The entries of a map keep their places.
func (s *state) readElems(cc *callCtx) {
	base, dst := s.locs(elemsOperand(cc)), []Loc{{cc.roots[0], ""}}
	if cc.in.Elems == ir.ElemsEntries && cc.recv != nil {
		dst = s.writeLocs(cc.in.Args[0])
	}
	s.copyLocsKeepingShape(base, dst, "copy elements", cc.in, nil)
	switch cc.in.Elems {
	case ir.ElemsElement:
		s.copyLocsKeepingShape(suffix(base, "[]"), dst, "read element", cc.in, nil)
	case ir.ElemsCopy:
		// a step of a loop and an index read what the cells of the new collection point to: what is at the root of the operand
		// goes there too
		s.copyLocsKeepingShape(base, suffix(suffix(dst, "[]"), "*"), "copy elements", cc.in, nil)
	}
}

// noteNumericStopOfUncovered is noteNumericStopOfPure for a model that has flows, none of them to a result that is
// a number or a bool (strconv.Atoi: the input goes to the error only): the number is where the input stops (R-03).
// A flow to a named part of a result (`result0.value`) does not cover that result: it writes below it.
func (s *state) noteNumericStopOfUncovered(cc *callCtx, flows []model.Flow) {
	toResult, toOperand := false, false
	for _, fl := range flows {
		to, err := model.ParseDest(fl.To)
		switch {
		case err != nil || to.Kind == model.SelThrow: // what is thrown says nothing of what the call returns
		case to.Kind == model.SelResult:
			toResult = true
		default:
			toOperand = true
		}
	}
	if toOperand && !toResult {
		return // a model that writes to an argument (Buffer.Write) is not one that turns its input into a number
	}
	var numeric *sg.Value
	for i, d := range cc.in.Dsts {
		if d == nil || (d.Class != ir.ClassNumber && d.Class != ir.ClassBool) {
			continue
		}
		covered := false
		for _, fl := range flows {
			if to, err := model.ParseDest(fl.To); err == nil && to.Kind == model.SelResult && to.Part == "" && (to.All || to.Index == i) {
				covered = true
			}
		}
		if !covered {
			numeric = d
			break
		}
	}
	if numeric == nil {
		return
	}
	for _, f := range s.flatten(valuesLocs(s, cc.argv())) {
		s.countNumericStop(numeric, f.E)
		if f.E.Kind == Real {
			s.noteNumericStop(f.E, nil, numeric)
		} else if f.E.Kind == Param {
			s.paramStoppedAtModel(int(f.E.Param))
		}
	}
}

// paramStoppedAtModel records that the data of the parameter p went into a number or a bool that a model gives nothing.
// Without -numeric-taint that is a stop at a number like any other. With it, the callers are not told, but with
// TrackUnread the absence of a flow from p is still not one the body was seen to have.
func (s *state) paramStoppedAtModel(p int) {
	if !s.eng.opts.NumericTaint {
		s.noteNumStopped(p, s.eng.funcID(s.fn))
	} else if s.eng.opts.TrackUnread {
		s.addUnsure(p)
	}
}

// noteNumericStopOfPure records the data of the sources that goes into a call that the model
// says is pure, and comes out as a number or a bool (strconv.Atoi, len-like functions).
func (s *state) noteNumericStopOfPure(cc *callCtx) {
	var numeric *sg.Value
	for _, d := range cc.in.Dsts {
		if d != nil && (d.Class == ir.ClassNumber || d.Class == ir.ClassBool) {
			numeric = d
			break
		}
	}
	if numeric == nil {
		return
	}
	for _, f := range s.flatten(valuesLocs(s, cc.argv())) {
		s.countNumericStop(numeric, f.E)
		if f.E.Kind == Real {
			s.noteNumericStop(f.E, nil, numeric)
		} else if f.E.Kind == Param {
			s.paramStoppedAtModel(int(f.E.Param))
		}
	}
}

func (s *state) selectVals(cc *callCtx, sel model.Selector) []*sg.Value {
	switch sel.Kind {
	case model.SelRecv:
		if cc.recv != nil {
			return []*sg.Value{cc.recv}
		}
	case model.SelArg:
		if sel.All {
			return cc.args
		}
		if sel.Index < len(cc.args) {
			return []*sg.Value{cc.args[sel.Index]}
		}
	case model.SelVararg:
		vals, _ := s.varargVals(cc, sel)
		return vals
	}
	return nil
}

// suppressed records that a model removed a label, one record for each model (symbol, role and origin) and place.
// Every record feeds the counts of Result.ModelStops; Suppression.listed says which are rows of
// Result.Suppressions too.
func (s *state) suppressed(cc *callCtx, m *ModelRef, e Elem) {
	if isUnchecked(e.Origin()) {
		return
	}
	if s.suppressions == nil {
		s.suppressions = map[string]*Suppression{}
	}
	key := m.Symbol + "|" + m.Role + "|" + m.Origin + "|" + posKey(cc.in.Pos)
	sp := s.suppressions[key]
	if sp == nil {
		sp = &Suppression{Model: *m, Func: s.eng.funcID(s.fn), pos: cc.in.Pos}
		s.suppressions[key] = sp
	}
	sp.Labels = addSorted(sp.Labels, e.Label())
	sp.Origins = addSorted(sp.Origins, e.Origin())
}

// taintFrom tells the data of one source apart from that of another, whatever path holds it.
type taintFrom struct{ label, origin string }

// suppressedByCut records what a model, whatever its origin (built-in ones included), does not let through to a
// result of a call: with `moves: none`, or with moves that leave an operand out of a result, what the call would have
// returned from that operand (the guess of a call that is not modelled) is gone. The finding that this removes
// cannot say so; the record can. A result that is a number or a bool is the business of the numeric stop, not of
// this record, and only the data of a source is recorded (not that of a parameter).
func (s *state) suppressedByCut(cc *callCtx, p *model.Propagator, mref *ModelRef) {
	if len(cc.in.Dsts) == 0 {
		return
	}
	for i, d := range cc.in.Dsts {
		if d == nil || d.Class == ir.ClassNumber || d.Class == ir.ClassBool {
			continue
		}
		// an operand that goes to a named part of the result is kept too: applyFlows writes it there, so it is not gone
		// of an operand that a flow reads a field of (`from: arg0.URL`), only what the field read takes is kept
		kept, keptOfField := map[*sg.Value]bool{}, map[*sg.Value]map[taintFrom]bool{}
		if !p.Pure {
			for _, fl := range p.Flows {
				to, err1 := model.ParseDest(fl.To)
				from, err2 := model.ParseSource(fl.From)
				if err1 != nil || err2 != nil || to.Kind != model.SelResult || !(to.All || to.Index == i) {
					continue
				}
				for _, v := range s.selectVals(cc, from) {
					if from.Field == "" {
						kept[v] = true
						continue
					}
					if keptOfField[v] == nil {
						keptOfField[v] = map[taintFrom]bool{}
					}
					for _, f := range s.flowField(cc.ofMove(fl), from, v, map[found]*Uncertainty{}) {
						keptOfField[v][taintFrom{f.E.Label(), f.E.Origin()}] = true
					}
				}
			}
		}
		for _, v := range s.argvByElement(cc, p) {
			if kept[v] {
				continue
			}
			for _, f := range s.flatten(s.locs(v)) {
				if f.E.Kind == Real && !keptOfField[v][taintFrom{f.E.Label(), f.E.Origin()}] {
					s.suppressed(cc, mref, f.E)
				}
			}
		}
	}
}

func addSorted(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	list = append(list, v)
	sort.Strings(list)
	return list
}

func modelRef(symbol, role string, p model.Provenance) *ModelRef {
	return &ModelRef{Symbol: symbol, Role: role, Origin: p.Origin, Rationale: p.Rationale}
}

// flowNotes are the notes that a move of a model row says of what it moves, for every way that the move is made.
func (s *state) flowNotes(cc *callCtx, fl model.Flow) []*Uncertainty {
	var notes []*Uncertainty
	if fl.Approximate != "" {
		notes = append(notes, s.newNote(cc.in, KindModelApproximation, fl.Approximate, cc.sym))
	}
	if fl.ContextDependent != "" {
		notes = append(notes, s.newNote(cc.in, KindContextDependentSanitizer, fl.ContextDependent, cc.sym))
	}
	if fl.Assumed != "" {
		notes = append(notes, s.newNote(cc.in, KindAssumedCall, fl.Assumed, cc.sym))
	}
	if fl.Channel {
		notes = append(notes, s.channelNote(cc.in.Pos))
	}
	return notes
}

func (s *state) applyFlows(call *callCtx, flows []model.Flow, o *op, desc string, mref *ModelRef) {
	defer s.follow(false, false)() // each move says what it does to the places (movePlace)
	for _, fl := range flows {
		cc := call.ofMove(fl)
		from, err1 := model.ParseSource(fl.From)
		to, err2 := model.ParseDest(fl.To)
		if err1 != nil || err2 != nil {
			continue
		}
		if fl.Channel {
			if _, unfollowed := s.queueOf(cc, from, to); unfollowed {
				// a queue that is not followed to its other ends (an end that is captured, an argument, or was given to a closure that
				// runs on its own): said, as it was before the channel had a model
				s.unmodeled(cc, s.newNote(cc.in, KindUnmodeledLibraryCall, "the channel of this end is not followed to its other ends here: what is sent may come out elsewhere", cc.sym))
			}
		}
		if fl.ErrorOperands == model.ErrorOperandsParts && !s.eng.namedParts {
			continue // no rule writes a named part: there is none to keep
		}
		s.cutting, s.making = s.movePlace(cc, fl, from, to, o != nil)
		shape := s.receivedMove(cc, fl, from, to, o != nil)
		var src, capSrc []found
		wholeMap := false      // a map is copied whole into the result: each key keeps its cell (mapkeycells.go)
		var keep, copied []Loc // copied: the places of the received value that a copy of it reads
		sameShape := false
		keepsShape := fl.SameShape || (fl.SameShapeIfTarget && s.sourceIsTargetType(cc, from, to))
		var keepSkip func(f found) bool // what the copy of the shape leaves out (readCell)
		var viaIndex *sg.Instr          // the index call that a model stands for, whose result a source is (state_notes.go)
		mapRead := false                // a value that is read is a map (mapkeyalias.go)
		fieldNotes := map[found]*Uncertainty{}
		for _, v := range s.selectVals(cc, from) {
			if isMapType(v.Type) {
				mapRead = true
			}
			if c := indexModelCall(v); c != nil {
				viaIndex = c
			}
			if from.Field != "" {
				fs := s.flowField(cc, from, v, fieldNotes)
				if s.order != nil && s.bodilessStaticCall(cc.in) {
					fs = s.unseenAtCall(fs, cc.in)
				}
				src = append(src, fs...)
				if o == nil {
					capSrc = append(capSrc, s.heldCaps(suffix(s.locs(v), from.Field))...)
				}
				continue
			}
			if fl.KeepShape && o == nil && to.Kind == model.SelResult {
				l, skip := s.readCell(cc, from, v, s.locs(v))
				views := elemViews(l)
				if skip != nil {
					// the map is read whole but what readCell leaves out: the view of "[]" of it is no view of an element (it would say
					// that the elements are not told apart)
					views = views[:len(views)-len(l)]
				}
				keep = append(keep, views...)
				if shape == copyMove {
					copied = append(copied, l...)
				}
				if fl.ThroughPointer {
					s.loadThroughPointer(cc, to, l)
				}
				// what the caller holds in the parameter is not known here, so its shape cannot be kept: it goes to the
				// root of the result, as without keep_shape
				for _, f := range s.flatten(l) {
					if f.E.Kind == Param && (skip == nil || !skip(f)) {
						src = append(src, f)
					}
				}
				keepSkip = skip
				continue
			}
			if keepsShape && o == nil {
				// moved as it is: the cells of the argument are copied to the same places of the destination, with what a parameter
				// holds there (copyLocFiltered), so nothing is collected into the root
				l, skip := s.readCell(cc, from, v, s.locs(v))
				keep = append(keep, l...)
				keepSkip = skip
				sameShape = true
				continue
			}
			l := s.locs(v)
			l, skip := s.readCell(cc, from, v, l)
			if fl.Channel {
				l = s.throughHandle(l)
			}
			if o == nil && to.Kind == model.SelResult && !to.All && to.Cell+to.Field+to.Part == "" && to.Index < len(cc.roots) {
				if at, ok := s.behindAt(cc.sym, fl.From, from.Cell != "", cc.roots[to.Index].V); ok {
					s.readBehind(cc, l, Loc{cc.roots[to.Index], at}, "propagated by "+cc.sym, mref, s.flowNotes(cc, fl), skip)
				}
			}
			fs := s.flatten(l)
			if skip != nil {
				kept := fs[:0:0]
				for _, f := range fs {
					if !skip(f) {
						kept = append(kept, f)
					}
				}
				fs = kept
			}
			fs = s.readParts(fl, v, fs)
			if s.order != nil && s.bodilessStaticCall(cc.in) {
				// the call reads the cells of the function that it is given the address of where it is (cellorder.go: addressStays)
				fs = s.unseenAtCall(fs, cc.in)
			}
			src = append(src, fs...)
			if from.Cell == "" && to.Kind == model.SelResult && isMapType(v.Type) {
				wholeMap = true
			}
			if o == nil && fl.ErrorOperands != model.ErrorOperandsParts {
				capSrc = append(capSrc, s.heldCaps(l)...)
			}
		}
		if len(keep) > 0 {
			var rs []Loc
			if to.Kind == model.SelResult {
				for _, r := range cc.roots {
					rs = append(rs, Loc{r, ""})
				}
				if !to.All && to.Index < len(rs) {
					rs = rs[to.Index : to.Index+1]
				}
				if to.Cell != "" {
					rs = suffix(rs, to.Cell) // `result[]` with same_shape: the elements
				}
			} else {
				// moved into an argument (Vec::push): the places of the argument itself, which a read of it reads
				for _, v := range s.selectVals(cc, to) {
					here := append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...)
					if pointsToContainerVar(s, v) {
						// a reference to the value that holds the container: its cells are below the "/*" of the reference
						here = append(here, suffix(here, "*")...)
					}
					rs = append(rs, here...)
				}
			}
			approx := s.flowNotes(cc, fl)
			base := s.whyFn(cc.in, "propagated by "+cc.sym)
			hop := func(f found) *why {
				w := base(f)
				w.setModel(mref)
				if sameShape {
					w.setKeepsShape()
				}
				if s.readsAliasWrite(cc, from, mapRead, f) {
					w = s.withContainerNote(w, "/[]", "", "") // a write through an alias of the whole map may be to this key
				}
				if approx != nil {
					w.setNotes(append(append([]*Uncertainty(nil), w.notes()...), approx...))
				}
				return w
			}
			if len(s.opaque) > 0 {
				s.carryOpaque(keep, rs)
			}
			alias := s.modelWriteAlias(cc, to)
			hopTo := func(d Loc) func(found) *why {
				return func(f found) *why { return s.aliasHop(alias, d, hop(f), cc.in.Pos) }
			}
			for _, d := range rs {
				for _, sl := range keep {
					s.copyLocSkipping(sl, d, hopTo(d), sameShape, viewSkip(sl, copied, keepSkip), keepSkip != nil)
				}
			}
			outside, future := sameShape && to.Cell != "", sameShape && passesOnFuture(cc.sym, from)
			// hop reads sameShape: what is moved whole below is not a move that kept the shape, where an object that a parameter stands
			// for may hold it in a way of its own, so that the callers of this function take what they passed as a whole too
			sameShape = sameShape && !s.eng.sdkClasses.of(s.eng.prog.IR).any
			if outside {
				s.moveOutsideElements(cc, from, rs, hopTo)
			}
			if future {
				s.moveWrappedFutures(keep, rs, hopTo)
			}
		}
		// what the closures of the elements captured is written even where the elements themselves carry nothing
		if len(src) == 0 && len(capSrc) == 0 {
			continue
		}
		var approx []*Uncertainty
		if s.varargsUnknown(cc, from) || s.varargsUnknown(cc, to) {
			approx = []*Uncertainty{s.newNote(cc.in, KindModelApproximation, varargUnknownText, cc.sym)}
		}
		approx = append(approx, s.flowNotes(cc, fl)...)
		// a cell written to the same kind of cell (`arg0[] -> result[]`, `arg0[k] -> result[k]`: a copy of a container) keeps the
		// elements apart as they were: it adds no container_element_imprecision, which says that they are not told apart
		sameCell := to.Cell != "" && from.Cell == to.Cell && from.KeyArg == to.KeyArg
		pairsToMap := mapMadeOfPairs(cc.in, from, to)
		var pairKeys *pairKeyCells
		if pairsToMap && len(cc.in.Args) > 0 {
			pairKeys = literalPairKeys(cc.in.Args[0], s.fn.Blocks)
		}
		var dsts []Loc
		var fieldNote *Uncertainty // of a destination that names a field that is not there
		var onlyAlias []Loc        // what the destinations of an argument say is reached only by an alias
		if to.Kind == model.SelResult {
			if to.All {
				for _, r := range cc.roots {
					dsts = append(dsts, Loc{r, ""})
				}
			} else if to.Index < len(cc.roots) {
				dsts = append(dsts, Loc{cc.roots[to.Index], ""})
			}
			if to.Part != "" {
				dsts = append(dsts, interfacePointees(cc.in, dsts)...)
			}
			if to.Field != "" && len(dsts) > 0 {
				// a field of the result (`result0.URL`; `result.Some.0.1`: the second field of the tuple in an Option). The type is
				// that of the root, not of cc.in.Dsts: a function that the call is given has a result of its own
				dsts, fieldNote = s.fieldDests(cc, to, cc.roots[to.Index].V, dsts)
			}
			if to.Cell != "" {
				dsts = suffix(dsts, to.Cell) // a cell of the result (`result[]`: the values of the map that is returned)
			}
			if to.Part != "" {
				dsts = suffix(dsts, model.PartStep(to.Part)) // a named part (`result[].value`)
			}
			if pairsToMap {
				dsts = append(suffix(dsts, "[]"), suffix(dsts, "[k]")...)
			}
		} else if to.Kind == model.SelThrow {
			dsts = s.thrownDests(cc, to)
		} else if to.Kind == model.SelVararg {
			dsts, onlyAlias = s.varargDests(cc, to)
			if len(src) > 0 {
				s.noteUnknownVarargs(cc, to)
			}
		} else {
			for _, v := range s.selectVals(cc, to) {
				at, a, note := s.argDests(cc, fl, to, v)
				if to.Content && len(src) > 0 {
					s.rowWrite(cc, v, src)
				}
				dsts, onlyAlias = append(dsts, at...), append(onlyAlias, a...)
				if note != nil {
					fieldNote = note
				}
				// (a destination that names a cell or a part is not written by the pointer it was loaded from)
				if to.Cell == "" && to.Part == "" && len(src) > 0 {
					s.noteUnfollowedWriter(cc.in, cc.sym, v)
					s.noteUnknownDest(cc.in, v)
					s.noteHeldInModelDest(cc.in, v)
					for _, e := range s.variadicElems(v) {
						s.noteUnknownDest(cc.in, e)
						s.noteHeldInModelDest(cc.in, e)
					}
				}
			}
		}
		if to.Kind == model.SelResult && cc.standard {
			dsts, fieldNote = s.fixedURLDests(cc, from, to, dsts, fieldNote)
		}
		if fieldNote != nil {
			approx = append(approx, fieldNote)
		}
		alias := s.addAliasPlaces(s.modelWriteAlias(cc, to), onlyAlias)
		for _, d := range dsts {
			approx := approx // the notes of this destination: what is written below it is reached as it is
			reach := alias.reach(d)
			if reach == aliasCounted {
				approx = appendNote(approx, s.aliasNote(cc.in.Pos))
			}
			s.putHeldCaps(d, capSrc, "propagated by "+cc.sym, cc.in, mref, approx, to.Cell != "" && !sameCell, reach)
			for _, f := range src {
				d := d
				exactPair := false
				if pairKeys != nil {
					if pairKeys.atIteratorRoot(f.Cell.Path) {
						continue
					}
					// a pair of a literal array with a constant key: the value is in the cell of its key, the key in the cell of the keys
					// (map_pairs_keys.rs), as `insert` writes them
					if seg, isKey, ok := pairKeys.cellOf(f.Cell.Path); ok {
						if isKey != strings.HasSuffix(d.Path, "[k]") {
							continue
						}
						if !isKey {
							d = Loc{d.Root, d.Path[:len(d.Path)-len("[]")] + seg}
						}
						exactPair = true
					}
				}
				if sameCell && from.Cell == "[]" {
					d = copyKeepsKeyCell(d, f.Cell.Path) // a copy of a map keeps the cell of each constant key (mapkeycells.go)
				}
				if wholeMap && to.Cell == "" {
					if seg := valueKeySeg(f.Cell.Path); seg != "" {
						d = Loc{d.Root, pathJoin(d.Path, seg)}
					}
				}
				elems := []Elem{s.movedElem(f, shape)}
				kind := "propagated by " + cc.sym
				if o != nil {
					elems = sanitize(elems, *o, s.eng.rules)
					kind = desc
					if mref != nil && f.E.Kind == Real && o.drops1(f.E.Label()) {
						s.suppressed(cc, mref, f.E)
					}
				}
				for _, e := range elems {
					wm := newWhyFrom(s.fn, kind, f.Cell, f.Orig)
					wm.pos = packPos(cc.in.Pos)
					wm.mark = s.markOf(f)
					if f.Cut {
						wm = s.withCutNote(wm, f.Cell.Root, f.E.Path(), -1, "read")
					}
					wm.setModel(mref)
					if (viaIndex != nil && (indexOfVec(viaIndex) || foundIsElementOfIndex(viaIndex, f))) || (mapMadeOfElements(cc.in, f) && !exactPair) {
						wm = s.withContainerNote(wm, "/[]", "", "") // any element of what the index call handed back
					}
					if pairsToMap && !exactPair {
						wm = s.withContainerNote(wm, "/[]", "", "") // the key and the value of a pair are not told apart: the pair is in both cells
					}
					if from.Cell == "[]" && isMapIter(cc.sym) && strings.Contains(f.Cell.Path, "/"+keySegPrefix) {
						wm = s.withContainerNote(wm, "/[]", "", "") // an item of iter is the key and the value in one value: the value of a key is read as the key too
					}
					if from.KeyArg != 0 && s.keyIsUnknown(cc, from) && strings.Contains(f.Cell.Path, "/"+keySegPrefix) {
						wm = s.withContainerNote(wm, "/[]", "", "") // a key that is not a constant finds the value of any constant key
					}
					if s.readsAliasWrite(cc, from, mapRead, f) {
						wm = s.withContainerNote(wm, "/[]", "", "") // a write through an alias of the whole map may be to this key
					}
					if to.Cell != "" && !sameCell {
						wm = s.withMapCellNote(wm, "", f.Cell.Path, d.Path) // written to a cell of a map: the elements are not told apart
					}
					if approx != nil {
						wm.setNotes(append(append([]*Uncertainty(nil), wm.notes()...), approx...))
					}
					if n := fieldNotes[f]; n != nil {
						wm.setNotes(appendNote(wm.notes(), n))
					}
					if reach == aliasTold {
						wm = s.withToldAliasNote(wm, cc.in.Pos)
					}
					s.add(d, e, wm)
				}
			}
		}
	}
}

// contentOnly reports whether what a flow writes goes only below the writer, and not to the
// whole writer as well. The writer itself (`recv.content`: a method of the writer, which the body of
// the project's own implementation is applied for) and a writer of the library that holds what it is
// written in a way its own models read back (libfacts.ContentWriters) are. A writer that is given
// to a function that does not call its Write (`fmt.Fprint(w, x)`, `io.Copy(w, r)`) and that is of a type
// of the project, an interface or any other library type, is not: the body of its Write is not applied,
// so the data must reach the fields it is stored in (`w.data`, `rec.Body`) through the whole writer.
func (s *state) contentOnly(to model.Selector, v *sg.Value, selfFirst bool) bool {
	// in a set with SelfFirst (Rust) the receiver is arg0
	if to.AtReceiver(selfFirst) {
		// a writer of the Rust standard library (`Vec<u8>`, `String`, `File`) has no body to apply, and its
		// models read the whole writer
		if isStdType(string(v.Type)) {
			return false
		}
		return true
	}
	return libfacts.HoldsWritesAsContent(string(v.Type))
}

// unmodeled is the conservative default for a call whose callee is not
// known: everything that goes in may come out. The result is recorded as
// uncertainty so that a reviewer sees the guess.
func (s *state) unmodeled(cc *callCtx, note *Uncertainty) {
	dsts := s.unmodeledPrepare(cc, note)
	argv := cc.argv()
	if cc.in.Elems.HandsOut() {
		// only what the operand holds is handed out (ir.Instr.Elems)
		operand := elemsOperand(cc)
		argv = slices.DeleteFunc(slices.Clone(argv), func(v *sg.Value) bool { return v == operand })
		s.readElems(cc)
	}
	src := s.flatten(valuesLocs(s, argv))
	if guessed := s.markEvent(markGuessed); guessed != 0 {
		for i := range src {
			src[i].then = src[i].then.then(guessed)
		}
	}
	s.countUnmodeled(cc, func() bool { return len(src) > 0 })
	for _, d := range dsts {
		s.put(d, src, s.whyNote(cc.in, unmodeledDesc(cc), note))
	}
	s.behindUnmodeled(cc, note)
}

// unmodeledDesc is the description of the hop of an unmodeled call. diagstats.go's unmodeledTop finds the calls on a path by
// its suffix, so every unmodeled hop is written here.
func unmodeledDesc(cc *callCtx) string {
	return "call " + orUnknown(cc.sym) + unmodeledSuffix
}

// unmodeledSuffix ends the description of every unmodeled hop, and of no other.
const unmodeledSuffix = " (unmodeled)"

// unmodeledPrepare fills the operands of the note of an unmodeled call, and returns what the result goes to: the roots of the
// call, except a Bool (a Bool carries no string).
func (s *state) unmodeledPrepare(cc *callCtx, note *Uncertainty) []Loc {
	if cc.recv != nil {
		note.Recv = &Operand{Type: cc.recv.Type, Class: cc.recv.Class}
	}
	note.Operands = nil
	for _, a := range cc.args {
		if a == nil {
			note.Operands = append(note.Operands, Operand{})
			continue
		}
		note.Operands = append(note.Operands, Operand{Type: a.Type, Class: a.Class})
	}
	s.noteOpaque(cc)
	s.markUnread(cc)
	s.noteFlowStop(cc, note)
	var dsts []Loc
	for i, r := range cc.roots {
		if i < len(cc.in.Dsts) && cc.in.Dsts[i].Class == ir.ClassBool {
			continue
		}
		dsts = append(dsts, Loc{r, ""})
	}
	return dsts
}

// countUnmodeled counts the call for -pass-stats. Not in the analysis of a function with the function values it was given
// (funcspec.go): the call was counted in the analysis of the function itself, and a count per analysis would grow with the
// number of callers. reached is asked only when the count is kept.
func (s *state) countUnmodeled(cc *callCtx, reached func() bool) {
	if s.eng.opts.PassStats && cc.sym != "" && s.spec == nil {
		s.eng.noteUnmodeled(cc.sym, reached())
	}
}

// calleeHasBody says whether a function that the call runs has a body that is read (readsBody).
// It is true when any one does, not when all do: the candidates of a call through a trait are the impls of the project only (the
// extractor lists no std type's impl, String among them), so a mix of a project impl and a std type cannot be told from the call
// alone, and applying the model per candidate would need the extractor to say which std types the call can reach.
func (s *state) calleeHasBody(cc *callCtx) bool {
	return len(s.bodiesRead(cc.sym, s.calledFns(cc))) > 0
}

// elemViews are the places that a container's elements are found at, for a flow that keeps the shape of what it
// moves (Flow.KeepShape): below the "*" step, below the step of an item that an iterator over it handed out
// ("Some.0/*", where a write through `for p in v.iter_mut()` is kept), below the value of a pair ("1/*"), and the container itself (a write through
// the result of IndexMut::index_mut is the same storage as the container, with no step of its own), below the payload of an Option or a
// Result ("Some.0", "Ok.0": its fields are the fields of the result, with no step of the wrapper), and below a stored element ("[]").
// Every model with keep_shape gets them (unwrap, expect, borrow, lock, ...), not one model. Each is
// copied to the root of the result, so that a field of the element is a field of the result.
//
// "Some.0/1/*" is that value reached through the item of a loop (the Option's payload is the pair).
//
// "1/*" is the value of the pair (key, value) that std::collections::HashMap::iter_mut hands out: the pair's field 1, then the
// "/*" step of the reference it holds. A container of tuples (Vec<(A, B)>) keeps its tuple below the element step, so its field is
// "*/1": the container's own path is not followed by "1/*", and the views of such a Vec do not reach it (elem_views_test.go).
func elemViews(locs []Loc) []Loc {
	out := append([]Loc(nil), locs...)
	out = append(out, suffix(locs, "*")...)
	out = append(out, suffix(locs, "Some.0/*")...)
	out = append(out, suffix(locs, "Some.0")...)
	out = append(out, suffix(locs, "Ok.0")...)
	// the value of an entry that a map's iterator hands out as a pair (`for_each(|e| e.1.g = ..)` on iter_mut)
	out = append(out, suffix(locs, "1/*")...)
	// the same value, when the loop takes the pair out of the Option that `next` returns (`for (_, v) in m.iter_mut()`)
	out = append(out, suffix(locs, "Some.0/1/*")...)
	// and the same, one pair deeper, when `enumerate` wrapped the pair (`for (_, (_, v)) in m.iter_mut().enumerate()`)
	out = append(out, suffix(locs, "Some.0/1/1/*")...)
	// an element that push, insert and extend stored (a cell of any index)
	return append(out, suffix(locs, "[]")...)
}

// pointsToContainerVar reports whether v is a pointer to the variable that holds a container, so that the cells of the
// container are below the pointer's "/*". A Rust reference has no type of its own in the IR (the slot of the variable is
// typed with the container), so any pointer is taken for one; in Go it is a `*[]T` or a `*map[K]V`.
func pointsToContainerVar(s *state, v *sg.Value) bool {
	if !pointerLike(v) {
		return false
	}
	if s.eng.prog.ClosureEnvs(s.fn) {
		return true
	}
	t := string(v.Type)
	return strings.HasPrefix(t, "*[]") || strings.HasPrefix(t, "*map[")
}
