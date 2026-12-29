package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// Some rules pair two sinks of one category: a call that makes an object, whose sink reads an argument that a move of its
// model puts in a field of the object (net/http.NewRequest and result0.URL), and a sink that reads that field of an
// object it is given (at: arg0.URL.Host, where the request is sent). A value that goes the whole way as the call put it
// there is one flow, reported where the object is made: the finding where it is read is left out. The value carries
// markMade on that way (flowmark.go). Every other way to the field (the value read out and written elsewhere, another
// value written there, a model or an unread call that made something of the object) leaves it without the mark, and both
// findings are reported. Go only.

// madePairs are the pairs of the rules, by the sink that reads the field: nil where the rules have none, and then no
// mark of a place is made.
type madePairs struct {
	rules *model.Rules
	// reads are the fields, by name, that the sinks of each category read below a value.
	reads map[string][][]string
}

func newMadePairs(rules *model.Rules) *madePairs {
	p := &madePairs{rules: rules, reads: map[string][][]string{}}
	for _, sinks := range rules.Sinks {
		for _, sk := range sinks {
			p.reads[sk.Category] = append(p.reads[sk.Category], partsRead([]model.Sink{sk})...)
		}
	}
	for symbol := range rules.Propagators {
		for _, m := range p.moves(symbol) {
			if p.makes(symbol, m.from, m.to) {
				return p
			}
		}
	}
	return nil
}

// move is one move of a model of a call, parsed.
type move struct{ from, to model.Selector }

func (p *madePairs) moves(symbol string) (out []move) {
	for _, pr := range p.rules.Propagators[symbol] {
		for _, fl := range pr.Flows {
			from, err1 := model.ParseSource(fl.From)
			to, err2 := model.ParseDest(fl.To)
			if err1 == nil && err2 == nil {
				out = append(out, move{from, to})
			}
		}
	}
	return out
}

// isMaker reports whether some move of the symbol's model makes the object of a pair.
func (p *madePairs) isMaker(symbol string) bool {
	return slices.ContainsFunc(p.moves(symbol), func(m move) bool { return p.makes(symbol, m.from, m.to) })
}

// makes reports whether the move of the symbol's model makes a field of the object of a pair: it takes a whole argument
// (or the receiver) that a sink of the symbol reads, and puts it in a field of a result, and one of the moves of the same
// argument into that result puts it in a field that a sink of the same category reads. The other fields that the call
// fills from the argument are of the object too (the URL of a request is also in its Form): where the fields of the value
// are not told apart, they are one entry, which has the mark only if each of them does.
func (p *madePairs) makes(symbol string, from, to model.Selector) bool {
	if to.Kind != model.SelResult || to.Field == "" || from.Field != "" || from.Cell != "" || from.Part != "" {
		return false
	}
	moves := p.moves(symbol)
	return slices.ContainsFunc(p.rules.Sinks[symbol], func(sk model.Sink) bool {
		return sinksWhole(sk, from) && slices.ContainsFunc(moves, func(m move) bool {
			return m.from == from && m.to.Kind == model.SelResult && m.to.Index == to.Index && m.to.Field != "" &&
				slices.ContainsFunc(p.reads[sk.Category], func(read []string) bool { return readsField(read, []string{m.to.Field}) })
		})
	})
}

// sinksWhole reports whether the sink reads all of what the selector takes.
func sinksWhole(sk model.Sink, from model.Selector) bool {
	switch from.Kind {
	case model.SelRecv:
		return sk.WholeRecv()
	case model.SelArg:
		return !from.All && slices.Contains(sk.WholeArgs(from.Index+1), from.Index)
	}
	return false
}

// lowestMark claims nothing about how a value got where it is.
func (s *state) lowestMark() flowMark {
	if s.eng == nil || s.eng.made == nil {
		return 0
	}
	return markCut
}

// placeMark is m after what the instruction or the move that is being followed does to the place of a value.
func (s *state) placeMark(m flowMark) flowMark {
	if s.cutting {
		m = m.then(markCut)
	}
	if s.making {
		m = m.then(markMade)
	}
	return m
}

// follow sets what placeMark does while an instruction or a move is followed, and returns what puts it back.
func (s *state) follow(cutting, making bool) (restore func()) {
	wasCutting, wasMaking := s.cutting, s.making
	s.cutting, s.making = cutting, making
	return func() { s.cutting, s.making = wasCutting, wasMaking }
}

// movePlace is what a move of a model does to the places of what it moves. A copy (moveShapeOf) leaves them as they are.
// The context that a copy is given beside the value is no part of what the copy holds in its fields: what it carries keeps
// the mark, or `q.WithContext(r.Context())` would be a second way for a request made of r.
func (s *state) movePlace(cc *callCtx, fl model.Flow, from, to model.Selector, sanitized bool) (cutting, making bool) {
	if s.eng.made == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return false, false
	}
	if s.eng.made.makes(cc.sym, from, to) {
		return false, s.sinksHere(cc, from)
	}
	switch s.moveShapeOf(cc, fl, from, to, sanitized) {
	case copyMove:
		return false, false
	case besideCopyMove:
		return false, true
	}
	return true, false
}

// moveShape is what a move of a model is to the value that a call returns.
type moveShape uint8

const (
	otherMove moveShape = iota
	// copyMove: only a move of rivus's own of the standard library from a whole value to a whole result of its type is a
	// copy of the value (WithContext, Clone).
	copyMove
	// besideCopyMove moves the context that such a call is given beside the value it copies.
	besideCopyMove
)

func (s *state) moveShapeOf(cc *callCtx, fl model.Flow, from, to model.Selector, sanitized bool) moveShape {
	if !fl.Standard || sanitized || to.Kind != model.SelResult || to.All || to.Index >= len(cc.roots) ||
		from.Field != "" || from.Cell != "" || from.Part != "" || to.Field != "" || to.Cell != "" || to.Part != "" {
		return otherMove
	}
	vals := s.selectVals(cc, from)
	if len(vals) != 1 {
		return otherMove
	}
	if typeOf(vals[0]) == typeOf(cc.roots[to.Index].V) {
		return copyMove
	}
	if typeOf(vals[0]) == "context.Context" && s.copiedValue(cc, to) != nil {
		return besideCopyMove
	}
	return otherMove
}

// sinksHere reports whether this call is a sink of what the selector takes that gives a finding: a row's condition may
// take the use away from one call or leave it undecided, and a call inside a dependency has no site. What such a call
// makes has no mark, so that no finding of another call of the value can stand for the one where it is sent.
func (s *state) sinksHere(cc *callCtx, from model.Selector) bool {
	at := sites.IRInstr{Func: s.fn.IR.ID, Block: cc.in.IRBlock, Instr: cc.in.IRIndex}
	return slices.ContainsFunc(s.eng.sites.ByIRInstr[at], func(site *sites.Site) bool {
		return site.Role == sites.RoleSink && site.Given == nil && !site.Undecided() &&
			slices.ContainsFunc(site.Sink, func(sk model.Sink) bool { return sinksWhole(sk, from) })
	})
}

// copiedValue is the value of the type of the result that the call also copies into it (`to`), nil for none.
func (s *state) copiedValue(cc *callCtx, to model.Selector) *sg.Value {
	result := typeOf(cc.roots[to.Index].V)
	if cc.recv != nil && cc.recv.Type == result {
		return cc.recv
	}
	if i := slices.IndexFunc(cc.args, func(v *sg.Value) bool { return typeOf(v) == result }); i >= 0 {
		return cc.args[i]
	}
	return nil
}

// arrivedMark is the mark m of the element e at a sink that the instruction in reaches, or in what a summary gives (in
// is nil): a function that is not read and had the data may have written the field since (unreadhad.go), and a caller
// does not learn of that from the summary's elements. Said of a parameter's element too, whatever mark it has:
// the caller's mark comes before it.
func (s *state) arrivedMark(e Elem, m flowMark, in *sg.Instr) flowMark {
	if s.eng.made != nil && s.hadByOther(e, in) {
		m = m.then(markCut)
	}
	return m
}

// besideMark is the mark m of the element e at a sink of a callee that reads its parameter own. had are the parameters
// whose data a function that is not read had inside the callee: another one that holds data of e's source may be the
// same object as the one sent (q.URL beside q), which only the caller can tell.
func (s *state) besideMark(e Elem, m flowMark, own Elem, had []int, argv []*sg.Value) flowMark {
	if s.eng.made == nil || own.Kind != Param {
		return m
	}
	for _, i := range had {
		if i == int(own.Param) {
			continue
		}
		for _, given := range s.hadData(i, argv) {
			if hadKeyOf(given) == hadKeyOf(e) {
				return m.then(markCut)
			}
		}
	}
	return m
}

// followInstr is follow for an instruction that is not a call: what it reads out of an object or writes into one has left
// its place, unless it is an object itself (a pointer, a struct, an interface), which takes its fields along.
func (s *state) followInstr(in *sg.Instr) (restore func()) {
	if s.eng.made == nil {
		return func() {}
	}
	var v *sg.Value
	switch in.Op {
	case ir.OpCall:
		return func() {} // movePlace says it for a model, unreadhad.go for a function that is not read, and a summary has it in its marks
	case ir.OpStore:
		v = in.Args[1]
	case ir.OpIndexStore:
		v = in.Args[2]
	case ir.OpGlobalStore:
		v = in.Args[0]
	default:
		if len(in.Dsts) == 0 {
			return func() {}
		}
		v = in.Dsts[0]
	}
	carries := v != nil && (v.Class == ir.ClassPointer || v.Class == ir.ClassStruct || v.Class == ir.ClassInterface)
	return s.follow(!carries, false)
}

// leaveOutMade takes out of the findings those of a sink that reads a field of an object, for a value that the call that
// made the object put there (markMade), where the finding of that call is reported for the same source and labels.
func (e *Engine) leaveOutMade(merged map[findingKey]*rawFinding) {
	if e.made == nil {
		return
	}
	// reported are the source, category and label of the findings of the sinks of the calls that make objects.
	type reported struct{ origin, category, label string }
	made := map[reported]bool{}
	for k, rf := range merged {
		if rf.site.Inside != nil || rf.site.Undecided() || rf.decision == writerGuessed || !e.made.isMaker(rf.site.Symbol) {
			continue
		}
		for _, sk := range rf.site.Sink {
			if sk.Field == "" && !sk.HasParts() {
				for l := range rf.labels {
					made[reported{k.origin, sk.Category, l}] = true
				}
			}
		}
	}
	readsFieldsOnly := func(site *sites.Site) bool {
		return !slices.ContainsFunc(site.Sink, func(sk model.Sink) bool { return sk.Field == "" && !sk.HasParts() })
	}
	for k, rf := range merged {
		if rf.mark&markMade == 0 || rf.site.Inside != nil || !readsFieldsOnly(rf.site) {
			continue
		}
		told := true
		for l := range rf.labels {
			for _, c := range rf.site.AllCategories() {
				told = told && made[reported{k.origin, c, l}]
			}
		}
		if told {
			delete(merged, k)
		}
	}
}
