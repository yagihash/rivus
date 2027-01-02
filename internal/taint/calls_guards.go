package taint

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// valueGuards tells, for a call of a function value that the function has from
// one of its parameters (or reads from a field of one, fieldguards.go), which candidate each flow went through. The callers
// know which function they passed: one that made it right there can leave out
// the flows through the other candidates (the call graph does not tell the
// callers apart: the functions every caller passes are the candidates). It is
// the guard of dispatchGuards, for a function value.
func (s *state) valueGuards(ci *sg.Instr) map[string][]Guard {
	cands := ci.Callee.ValueCands
	if len(cands) < 2 {
		return nil
	}
	if m, ok := s.eng.valueGuards.Load(ci); ok {
		return m.(map[string][]Guard)
	}
	var out map[string][]Guard
	// a value read from a field of a parameter: the object is what the caller passes
	var obj *sg.Value
	var field string
	var all []string
	if len(ci.Args) > 0 {
		if o, f, ok := receiverParam(s.fn, ci.Args[0]); ok && f != "" {
			obj, field = o, f
			for _, c := range cands {
				all = append(all, string(c.ID))
			}
		}
	}
	for _, c := range cands {
		d := &dispatchSpec{fnID: string(c.ID)}
		var param int
		var given string
		switch {
		case obj != nil:
			param, given = obj.Param, "held as "+heldName(obj.Name, field)
			d.field, d.all = field, all
		case c.Param >= 0 && c.Param < len(s.fn.Params):
			param, given = c.Param, "given as "+s.fn.Params[c.Param].Name
		default:
			continue
		}
		if out == nil {
			out = map[string][]Guard{}
		}
		out[string(c.ID)] = []Guard{{
			Func:     s.eng.funcID(s.fn),
			Params:   []int{param},
			Cond:     "the function " + given + " is " + string(c.ID),
			Polarity: true,
			disp:     d,
			fn:       s.fn,
			pos:      ci.Pos,
		}}
		out[string(c.ID)][0].k = out[string(c.ID)][0].computeKey() // the key is asked for at every comparison of guards
	}
	s.eng.valueGuards.Store(ci, out)
	return out
}

// dispatchGuards tells, for a call through an interface method on a parameter
// of this function (or on a value read from a field of one, fieldguards.go, or on the value that a method value binds,
// boundguards.go),
// which implementation each flow went through: what the callee does with the
// flow is true only if the value has that type. The caller
// of this function knows what it passed, and can leave out the flows through the
// implementations of other types (the call graph does not tell the callers
// apart: the implementations of every caller are candidates of the call).
func (s *state) dispatchGuards(cc *callCtx, fns []*sg.Func) map[*sg.Func][]Guard {
	if cc.in.Callee != nil && (cc.in.Callee.CandParam != nil || cc.in.Callee.CandEnv != nil) && len(fns) > 1 {
		return s.paramGuards(cc, fns)
	}
	recv := cc.recv
	// (a call on `super` runs what is written there, whatever the class of `this`)
	if cc.in.Callee.Kind != ir.CalleeDynamic || cc.in.Callee.Super || recv == nil || len(fns) < 2 {
		return nil
	}
	param, field, ok := receiverParam(s.fn, recv)
	if !ok && bindsReceiver(s.fn, recv) {
		param, ok = recv, true
	}
	if !ok {
		return nil
	}
	if m, ok := s.eng.dispatch.Load(cc.in); ok {
		return m.(map[*sg.Func][]Guard)
	}
	out := s.makeDispatchGuards(cc, param, field, fns, true)
	s.eng.dispatch.Store(cc.in, out)
	return out
}

// makeDispatchGuards makes the guards of the candidates fns of a call whose receiver is the parameter param, or is read
// from its field (receiverParam). A method of a
// trait of Rust is not marked as one that has a receiver (needRecv is false for it: its first parameter is the receiver).
func (s *state) makeDispatchGuards(cc *callCtx, param *sg.Value, field string, fns []*sg.Func, needRecv bool) map[*sg.Func][]Guard {
	specs := receiverSpecs(fns, needRecv, cc.in.Callee.Inherit)
	if specs == nil {
		return nil // a candidate that does not say what it is a method of: no guard
	}
	out := make(map[*sg.Func][]Guard, len(fns))
	for i, fn := range fns {
		specs[i].field = field
		specs[i].captured = param.Kind == sg.KFreeVar
		out[fn] = []Guard{{
			Func:     s.eng.funcID(s.fn),
			Params:   []int{param.Param},
			Cond:     "the value of " + heldName(param.Name, field) + " has the type " + specs[i].recv,
			Polarity: true,
			disp:     specs[i],
			fn:       s.fn,
			pos:      cc.in.Pos,
		}}
		out[fn][0].k = out[fn][0].computeKey()
	}
	return out
}

// receiverSpecs says, for each of the candidates fns of a call, which classes a value can be of to run it: the type of
// its receiver and the classes that inherit it (inherit: ir.Callee.Inherit). Nil when a candidate has no receiver.
func receiverSpecs(fns []*sg.Func, needRecv bool, inherit map[ir.TypeID]ir.FuncID) []*dispatchSpec {
	var all []string
	for _, fn := range fns {
		if (needRecv && !fn.Recv) || len(fn.Params) == 0 {
			return nil
		}
		all = append(all, string(fn.Params[0].Type))
	}
	heirs := map[ir.FuncID][]string{}
	for _, class := range slices.Sorted(maps.Keys(inherit)) {
		heirs[inherit[class]] = append(heirs[inherit[class]], string(class))
	}
	// only the heirs of a candidate that is here: an object of another would be left out of every one
	for _, fn := range fns {
		all = append(all, heirs[ir.FuncID(fn.ID)]...)
	}
	out := make([]*dispatchSpec, len(fns))
	for i, fn := range fns {
		out[i] = &dispatchSpec{recv: all[i], all: all, heirs: heirs[ir.FuncID(fn.ID)]}
	}
	return out
}

// paramGuards is dispatchGuards for a call of a closure (Rust, Fn::call) whose candidates were narrowed to the
// functions that flow to the receiver: a candidate that came only through one parameter of this function is
// called only if the function given as that parameter is it, and the caller, which knows what it passed, can
// leave out the flows through the other candidates (the guard of valueGuards).
func (s *state) paramGuards(cc *callCtx, fns []*sg.Func) map[*sg.Func][]Guard {
	if m, ok := s.eng.dispatch.Load(cc.in); ok {
		return m.(map[*sg.Func][]Guard)
	}
	var out map[*sg.Func][]Guard
	for _, fn := range fns {
		if field, ok := cc.in.Callee.CandEnv[ir.FuncID(fn.ID)]; ok && len(s.fn.Params) > 0 {
			if out == nil {
				out = map[*sg.Func][]Guard{}
			}
			out[fn] = []Guard{{
				Func:     s.eng.funcID(s.fn),
				Params:   []int{0},
				Cond:     "the function held in the environment of this closure as " + field + " is " + fn.ID,
				Polarity: true,
				disp:     &dispatchSpec{env: field, ids: []string{fn.ID}},
				fn:       s.fn,
				pos:      cc.in.Pos,
			}}
			out[fn][0].k = out[fn][0].computeKey()
			continue
		}
		p, ok := cc.in.Callee.CandParam[ir.FuncID(fn.ID)]
		if !ok || p < 0 || p >= len(s.fn.Params) {
			continue
		}
		if out == nil {
			out = map[*sg.Func][]Guard{}
		}
		out[fn] = []Guard{{
			Func:     s.eng.funcID(s.fn),
			Params:   []int{p},
			Cond:     "the function given as " + s.fn.Params[p].Name + " is " + fn.ID,
			Polarity: true,
			disp:     &dispatchSpec{fnID: fn.ID},
			fn:       s.fn,
			pos:      cc.in.Pos,
		}}
		out[fn][0].k = out[fn][0].computeKey()
	}
	s.eng.dispatch.Store(cc.in, out)
	return out
}
