package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// Which calls with no model stop a flow (Options.FlowStops, for "rivus models coverage").
//
// The conservative default of such a call takes the receiver and the arguments to its results, and writes nothing into the
// receiver or the arguments. So the flow stops there when the call has no result that carries it on: none, a Bool, or one that
// nothing reads (buffer.add(x), a Set's add that returns whether it added).
//
// Whether data of a source reaches the call is often not known where the call is: the data is the parameter of the function.
// Each function keeps, of its own analysis, which of its parameters reach which of these notes, which pass into which
// parameter of a function it calls, and which parameters of a callee it gives data of a source. After the last pass the three
// make a graph, and a walk from the parameters that got data of a source marks the notes (markFlowStops). No summary holds any
// of it, so the findings and the summaries are the same with and without it.

type flowParam struct {
	fn    *sg.Func
	param int
}

type flowPass struct {
	from int
	to   flowParam
}

type flowNote struct {
	param int
	note  *Uncertainty
}

// flowStops is what one function's analysis says (nil unless Options.FlowStops).
type flowStops struct {
	at    map[flowNote]bool
	pass  map[flowPass]bool
	given map[flowParam]bool
	read  map[*sg.Value]bool // the values that an instruction of the function reads; made on the first use
}

// with adds the records of o to f and returns the result: either of the two may be nil (none yet).
func (f *flowStops) with(o *flowStops) *flowStops {
	if o == nil {
		return f
	}
	if f == nil {
		f = newFlowStops()
	}
	for k := range o.at {
		f.at[k] = true
	}
	for k := range o.pass {
		f.pass[k] = true
	}
	for k := range o.given {
		f.given[k] = true
	}
	return f
}

func newFlowStops() *flowStops {
	return &flowStops{at: map[flowNote]bool{}, pass: map[flowPass]bool{}, given: map[flowParam]bool{}}
}

func (s *state) flowRecord() *flowStops {
	if s.flow == nil {
		s.flow = newFlowStops()
	}
	return s.flow
}

// noteFlowStop is called for a call with no model, with the note of it.
func (s *state) noteFlowStop(cc *callCtx, note *Uncertainty) {
	if !s.eng.opts.FlowStops || note.Kind == "" || s.carriedOn(cc) {
		return
	}
	for _, f := range s.flatten(valuesLocs(s, cc.argv())) {
		switch {
		case f.E.Kind == Real:
			note.StopsFlow = true
		case f.E.Param >= 0:
			s.flowRecord().at[flowNote{int(f.E.Param), note}] = true
		}
	}
}

// carriedOn says that what goes into the call is not lost there: a result of it is read, or a rule or a model stands for what
// the call does with it (it is a place of a rule, a sink for one; a function given to it is taken to be called with the rest).
func (s *state) carriedOn(cc *callCtx) bool {
	ci := cc.in
	if len(s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: ci.IRBlock, Instr: ci.IRIndex}]) > 0 {
		return true
	}
	for _, r := range s.eng.noModelRows(ci) {
		if sel, err := model.ParseSelector(r.row().Fn); err == nil {
			if _, ok := s.eng.callbacksOf(pick(cc.recv, cc.args, sel)); ok {
				return true
			}
		}
	}
	read := s.readValues()
	for i, d := range ci.Dsts {
		if i < len(cc.roots) && d.Class != ir.ClassBool && read[d] {
			return true
		}
	}
	return false
}

func (s *state) readValues() map[*sg.Value]bool {
	f := s.flowRecord()
	if f.read == nil {
		f.read = map[*sg.Value]bool{}
		for _, b := range s.fn.Blocks {
			for _, in := range b.Instrs {
				for _, a := range in.Args {
					f.read[a] = true
				}
			}
		}
	}
	return f.read
}

// noteFlowPass records what a call of a function with a body gives to its parameters.
func (s *state) noteFlowPass(fn *sg.Func, argv []*sg.Value) {
	if !s.eng.opts.FlowStops {
		return
	}
	for i := range argv {
		to := flowParam{fn, i}
		for _, x := range s.expandElem(ParamElem(i, ""), argv) {
			switch {
			case x.E.Kind == Real:
				s.flowRecord().given[to] = true
			case x.E.Param >= 0:
				s.flowRecord().pass[flowPass{int(x.E.Param), to}] = true
			}
		}
	}
}

// markFlowStops sets StopsFlow on the notes that data of a source reaches through the parameters. The result is the same in
// any order: a walk only adds marks.
func (e *Engine) markFlowStops() {
	if !e.opts.FlowStops {
		return
	}
	reached := map[flowParam]bool{}
	var work []flowParam
	visit := func(p flowParam) {
		if !reached[p] {
			reached[p] = true
			work = append(work, p)
		}
	}
	at := map[flowParam][]*Uncertainty{}
	pass := map[flowParam][]flowParam{}
	for fn, s := range e.states {
		if s.flow == nil {
			continue
		}
		for k := range s.flow.at {
			p := flowParam{fn, k.param}
			at[p] = append(at[p], k.note)
		}
		for k := range s.flow.pass {
			p := flowParam{fn, k.from}
			pass[p] = append(pass[p], k.to)
		}
		for p := range s.flow.given {
			visit(p)
		}
	}
	for len(work) > 0 {
		p := work[len(work)-1]
		work = work[:len(work)-1]
		for _, u := range at[p] {
			u.StopsFlow = true
		}
		for _, q := range pass[p] {
			visit(q)
		}
	}
}
