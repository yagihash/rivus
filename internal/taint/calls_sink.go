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
	// decided: a caller gave a response to a sink that is not one in itself (writercond.go): a way that was decided
	// wins over the ways that only give a note.
	decided bool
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
	Elem    Elem
	Site    string
	Accepts []string
	Steps   *rope
	Guards  []Guard
	// Field is the part of the value that the sink reads, below Elem, still to be matched against the
	// cells of the caller (names separated by dots; "" for all of it). The
	// summary does not know the steps of the path of the caller (the pointers), so the caller matches.
	Field string
	// Unsure: the way does not tell the field (field_imprecision), and the step of the sink carries it.
	Unsure bool
	// Writer is what a caller has to say before the sink is one (writercond.go).
	Writer writerCond
}

func (s *state) checkSink(cc *callCtx, site *sites.Site) {
	s.sinkInside = true
	var vals []*sg.Value
	for _, i := range sites.SinkArgs(site.Sink, len(cc.args)) {
		vals = append(vals, cc.args[i])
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
	for _, p := range sites.SinkPartsAt(site.Sink, len(cc.args)) {
		s.checkPart(cc, site, p)
	}
}

// acceptedAt says whether the sink site reacts to a value of the label: the labels the rules of the sink accept, and for a label
// that a sanitizer gave with `neutralises`, the category of the site.
func (s *state) acceptedAt(accepts []string, label, siteID string) bool {
	if len(s.eng.rules.Derived) == 0 {
		return accepted(accepts, label)
	}
	var cats []string
	if site := s.eng.sites.ByID[siteID]; site != nil {
		if len(site.Categories) > 0 {
			cats = site.Categories
		} else if site.Category != "" {
			cats = []string{site.Category}
		}
	}
	return s.eng.rules.AcceptsLabel(accepts, label, cats)
}

func accepted(accepts []string, label string) bool {
	if len(accepts) == 0 {
		return true
	}
	for _, a := range accepts {
		if a == label {
			return true
		}
	}
	return false
}

// reach says that the element f, found in a value that the sink reads, reaches the sink. note is the
// uncertainty of a way that does not tell the field (field_imprecision, field_unresolved): nil for a sure
// one. field is the part still to be matched by the caller, for a symbolic element ("" for all of it).
func (s *state) reach(site *sites.Site, f found, in *sg.Instr, note *Uncertainty, field string) {
	steps := cat(s.trace(f.Cell, f.Orig), leaf(s.sinkStep(site, in, note)))
	gs := s.guardsAtSink(in, f)
	if site.Callee != "" && f.E.Kind == Param {
		if vg := s.valueGuards(in)[site.Callee]; len(vg) > 0 {
			if gs = unionGuards(gs, vg); len(gs) > maxGuards {
				s.guardOverflow = true
				gs = nil
			}
		}
	}
	switch f.E.Kind {
	case Real:
		if !s.acceptedAt(site.Labels, f.E.Label(), site.ID) {
			return
		}
		s.recordFinding(f.E.Origin(), site, f.E.Label(), steps, gs, note != nil, false)
	case Param:
		w := s.writerAtSink(site, in)
		k := sinkKeyOf(f.E, site.ID, field, note != nil, w, gs)
		s.noteSinkReach(k, &SinkReach{Elem: f.E, Site: site.ID, Accepts: site.Labels, Steps: steps, Guards: gs, Field: field, Unsure: note != nil, Writer: w})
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
	case old.Writer.decided != nw.Writer.decided:
		// the path shown is one that a caller decided
		if nw.Writer.decided {
			keep = nw
		}
	case nw.Steps.len() < old.Steps.len():
		keep = nw
	}
	w := old.Writer.union(nw.Writer)
	dropGuards := !sameGuards(old.Guards, nw.Guards) && len(keep.Guards) > 0
	if !dropGuards && w == keep.Writer {
		return keep
	}
	c := *keep
	c.Writer = w
	if dropGuards {
		c.Guards = nil
	}
	return &c
}

func (s *state) sinkStep(site *sites.Site, in *sg.Instr, note *Uncertainty) stepRec {
	notes := appendNote(s.sinkNotes, note)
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
// of the block with the call, and those along the way. More than maxGuards
// of them are dropped, and the function is marked.
func (s *state) guardsAtSink(in *sg.Instr, f found) []Guard {
	chain, over := s.guardsOfChain(f.Cell, f.Orig)
	all := unionGuards(s.blockGuards(in.Block), chain)
	if over || len(all) > maxGuards {
		s.guardOverflow = true
		return nil
	}
	return all
}

func (s *state) recordFinding(origin string, site *sites.Site, label string, steps *rope, guards []Guard, unsure, decided bool) {
	k := findingKey{origin, site.ID}
	rf := s.findings[k]
	if rf == nil {
		rf = &rawFinding{origin: origin, site: site, labels: map[string]bool{}}
		s.findings[k] = rf
	}
	rf.labels[label] = true
	switch {
	case rf.steps == nil:
		rf.steps = steps
		rf.guards = guards
		rf.unsure = unsure
		rf.decided = decided
	case decided != rf.decided:
		if decided {
			rf.steps, rf.guards, rf.unsure, rf.decided = steps, guards, unsure, true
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
