package taint

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// --- sinks ---

type findingKey struct{ origin, sink string }

type rawFinding struct {
	origin string
	site   *sites.Site
	labels map[string]bool
	steps  *rope
	guards []Guard
	// unsure: the only ways known to reach the sink are ones that do not tell the field (field_imprecision):
	// a way that does tell it is the finding, and the ones that do not are dropped (a sure flow wins).
	unsure bool
	// decision: of a sink that is not one in itself (writercond.go): a way that was decided wins over the ways that
	// only give a note, and one that a caller gave over a guess.
	decision writerDecision
	// mark: what every way found so far has in common (flowmark.go), whichever of them the steps are of.
	mark flowMark
}

// sinkKey is what a summary keeps apart: the element, the sink, the part of the value that is read below
// it (field: dotted names, "" for all of it), and whether the way is a sure one or an unsure one (the
// sure one is not mixed into the unsure one, or a flow that is known would be reported as a guess).
type sinkKey struct {
	e      Elem
	site   string
	field  string
	unsure bool
	// guards: of a way with a writer condition, so that the union of the conditions (writercond.go) never
	// puts ways under different guards together. "" for every other way.
	guards string
}

// sinkKeyOf is the key of a way: the writer condition is not in it (ways of one key are joined).
func sinkKeyOf(e Elem, site, field string, unsure bool, w writerCond, guards []Guard) sinkKey {
	k := sinkKey{e: e, site: site, field: field, unsure: unsure}
	if w != (writerCond{}) {
		k.guards = guardsKey(guards)
	}
	return k
}

func lessSinkKey(a, b sinkKey) bool {
	if a.site != b.site {
		return a.site < b.site
	}
	if a.e != b.e {
		return lessElem(a.e, b.e)
	}
	if a.field != b.field {
		return a.field < b.field
	}
	if a.unsure != b.unsure {
		return b.unsure
	}
	return a.guards < b.guards
}

// SinkReach says: taint coming from the symbolic element reaches a sink site.
type SinkReach struct {
	Elem   Elem
	Site   string
	Steps  *rope
	Guards []Guard
	// Field is the part of the value that the sink reads, below Elem, still to be matched against the
	// cells of the caller (names separated by dots; "" for all of it). The
	// summary does not know the steps of the path of the caller (the pointers), so the caller matches.
	Field string
	// Unsure: the way does not tell the field (field_imprecision), and the step of the sink carries it.
	Unsure bool
	// Writer is what a caller has to say before the sink is one (writercond.go).
	Writer writerCond
	// mark: what happened to the value on the way (flowmark.go); what every way of this key has in common.
	mark flowMark
}

func (s *state) checkSink(cc *callCtx, site *sites.Site) {
	s.sinkInside = true
	var vals []*sg.Value
	ops, shape := cc.argv(), cc.shape()
	for _, i := range sites.SinkArgOperands(site.Sink, shape) {
		vals = append(vals, ops[i])
	}
	for i := range site.Sink {
		if site.Sink[i].WholeRecv() && cc.recv != nil {
			vals = append(vals, cc.recv)
			break
		}
	}
	more, varargNote := s.varargSinkVals(cc, site)
	for _, v := range more {
		for _, f := range s.printedReads(cc.sym, v, s.flatten(s.locs(v))) {
			s.reach(site, f, cc.in, varargNote, "")
		}
	}
	var note *Uncertainty
	for i := range site.Sink {
		if bad := site.Sink[i].NamedUnresolved; len(bad) > 0 {
			note = s.newNote(cc.in, KindNamedUnresolved,
				fmt.Sprintf("the sink %s names the parameter %s, which no call of it in the program has: the sink reads the whole call", site.Symbol, strings.Join(bad, ", ")), site.Symbol)
			break
		}
	}
	for _, v := range vals {
		for _, f := range s.printedReads(cc.sym, v, s.flatten(s.locs(v))) {
			s.reach(site, f, cc.in, note, "")
		}
	}
	for _, p := range sites.SinkPartsAt(site.Sink, shape) {
		s.checkPart(cc, site, p)
	}
}

// reach says that the element f, found in a value that the sink reads, reaches the sink. note is the
// uncertainty of a way that does not tell the field (field_imprecision, field_unresolved): nil for a sure
// one. field is the part still to be matched by the caller, for a symbolic element ("" for all of it).
func (s *state) reach(site *sites.Site, f found, in *sg.Instr, note *Uncertainty, field string) {
	if s.emptyWhenReceived(f, field, in) {
		s.noteReceivedSent(site, f, field)
		return
	}
	s.reachWith(site, f, in, note, field, s.writerAtSink(site, in))
}

// reachWith is reach for a way whose writer condition is w.
func (s *state) reachWith(site *sites.Site, f found, in *sg.Instr, note *Uncertainty, field string, w writerCond) {
	decision := w.decision
	if f.E.Kind == Real {
		decision = w.onReal()
	}
	var guess *Uncertainty
	if decision == writerGuessed {
		guess = s.guessNote(site, in)
	}
	steps := cat(s.trace(f.Cell, f.Orig), leaf(s.sinkStep(site, in, note, guess)))
	var vg []Guard
	if site.Callee != "" && f.E.Kind == Param {
		vg = s.valueGuards(in)[site.Callee]
	}
	gs := s.guardsAtSink(in, f, vg)
	switch f.E.Kind {
	case Real:
		if !s.eng.table.finds(site.ID, f.E.Label()) {
			return
		}
		s.recordFinding(f.E.Origin(), site, f.E.Label(), steps, gs, note != nil, decision, s.arrivedMark(f.E, s.markOf(f), in))
	case Param:
		k := sinkKeyOf(f.E, site.ID, field, note != nil, w, gs)
		s.noteSinkReach(k, &SinkReach{mark: s.arrivedMark(f.E, s.markOf(f), in), Elem: f.E, Site: site.ID, Steps: steps, Guards: gs, Field: field, Unsure: note != nil, Writer: w})
	}
}

// noteSinkReach records that a parameter element reaches a sink. The shorter
// path is kept; if the flow came under other guards than the one already
// known, the guards are dropped, whatever the lengths.
func (s *state) noteSinkReach(k sinkKey, sr *SinkReach) {
	old, ok := s.sinkReaches[k]
	if !ok {
		s.sinkReaches[k] = sr
		return
	}
	if m := mergeSinkReach(old, sr); m != old {
		s.sinkReaches[k] = m
	}
}

// mergeSinkReach joins two ways of reaching the same sink. It returns old
// itself when nothing changes; it never changes either argument.
func mergeSinkReach(old, nw *SinkReach) *SinkReach {
	keep := old
	switch {
	case old.Writer.decision != nw.Writer.decision:
		// the path shown is one of the higher decision
		if nw.Writer.decision > old.Writer.decision {
			keep = nw
		}
	case nw.Steps.len() < old.Steps.len():
		keep = nw
	}
	w := old.Writer.union(nw.Writer)
	dropGuards := !sameGuards(old.Guards, nw.Guards) && len(keep.Guards) > 0
	m := old.mark.meet(nw.mark)
	if !dropGuards && w == keep.Writer && m == keep.mark {
		return keep
	}
	c := *keep
	c.Writer, c.mark = w, m
	if dropGuards {
		c.Guards = nil
	}
	return &c
}

func (s *state) sinkStep(site *sites.Site, in *sg.Instr, note, guess *Uncertainty) stepRec {
	notes := appendNote(appendNote(s.sinkNotes, note), guess)
	for i := range site.Sink {
		if site.Sink[i].HeaderUnread {
			notes = appendNote(notes, s.newNote(in, KindDynamicDispatch,
				fmt.Sprintf("the writer given to %s may also be a value made elsewhere: the Content-Type set on the responses that are seen does not say what it is", site.Symbol), site.Symbol))
			break
		}
	}
	return newRec(s.eng.funcID(s.fn), "sink: "+site.Symbol, packPos(in.Pos), nil, notes)
}

// guardsAtSink are the conditions under which the flow reaches the sink: those
// of the block with the call, those along the way, and those of the call of a
// function value that is the sink (value). When some are left out (capGuards),
// the function is marked.
func (s *state) guardsAtSink(in *sg.Instr, f found, value []Guard) []Guard {
	chain, over := s.guardsOfChain(f.Cell, f.Orig)
	all, over := capGuards(over, s.blockGuards(in.Block), chain, value)
	if over {
		s.guardOverflow = true
	}
	return all
}

func (s *state) recordFinding(origin string, site *sites.Site, label string, steps *rope, guards []Guard, unsure bool, decision writerDecision, mark flowMark) {
	if s.inDep() && s.eng.deps != nil && s.eng.deps.inside[site.ID] != nil {
		return // data that reaches a sink inside a dependency with no call of the project to report it at
	}
	if s.heldNever(guards) {
		return // no call of the function passes an object that this way can be taken with (heldnever.go)
	}
	k := findingKey{origin, site.ID}
	rf := s.findings[k]
	if rf == nil {
		rf = &rawFinding{origin: origin, site: site, labels: map[string]bool{}, mark: mark}
		s.findings[k] = rf
	}
	rf.labels[label] = true
	rf.mark = rf.mark.meet(mark)
	switch {
	case rf.steps == nil:
		rf.steps = steps
		rf.guards = guards
		rf.unsure = unsure
		rf.decision = decision
	case decision != rf.decision:
		if decision > rf.decision {
			rf.steps, rf.guards, rf.unsure, rf.decision = steps, guards, unsure, decision
		}
	case rf.unsure && !unsure:
		// a way that tells the field: the finding is that one, with no uncertainty of the field
		rf.steps, rf.guards, rf.unsure = steps, guards, false
	case !rf.unsure && unsure:
		// a way that does not tell the field, beside one that does: nothing to add
	default:
		// The same flow came under other guards (or none): the guards of
		// the one kept would not describe it (they are dropped).
		if !sameGuards(rf.guards, guards) {
			guards = nil
		}
		rf.guards = guards
		if steps.len() < rf.steps.len() {
			rf.steps = steps
		}
	}
}
