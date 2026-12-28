package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The rules that recheck follows (recheck.go): the rows of a sanitizer or a propagator, the rows of calls (a function
// that the call is given), and the methods that the standard library calls on what it is given.

// callRows applies the rows of calls of the models of the symbol: a function that the call is given is walked with what
// the row says it is called with, and what it returns goes where the row says.
func (f *reFrame) callRows(cc *callCtx, h reHeap) bool {
	changed := false
	for _, r := range f.w.e.callRowsFor(cc.in, cc.sym) {
		row := r.row()
		if row.On != "" || row.Method != "" || row.Throw != "" {
			f.w.unfollowed["a row of calls of "+cc.sym] = true
			continue
		}
		sel, err := model.ParseSelector(row.Fn)
		if err != nil {
			continue
		}
		fnv := pick(cc.recv, cc.args, sel)
		if fnv == nil {
			continue
		}
		var closures []*reClosure
		for c := range f.value(fnv).own().funcs {
			closures = append(closures, c)
		}
		if len(closures) == 0 {
			changed = f.flows(cc, h, r.p.DerivedFlows(r.i), nil) || changed
			continue
		}
		slices.SortFunc(closures, func(a, b *reClosure) int { return strings.Compare(a.fn.ID, b.fn.ID) })
		var ways []func(reHeap)
		for _, c := range closures {
			if !f.w.funcs[c.fn.ID] {
				continue
			}
			ways = append(ways, func(h reHeap) {
				args := make([]reVal, len(c.fn.Params))
				for k, t := range row.With {
					from, err := model.ParseSource(t)
					if err != nil || k >= len(args) {
						continue
					}
					if v := pick(cc.recv, cc.args, from); v != nil {
						args[k] = f.read(h, v, model.Flow{Alias: true}, from)
					}
				}
				rets := f.inline(cc.in, h, c.fn, args, c.bindings)
				if to, err := model.ParseDest(row.Ret); err == nil && len(rets) > 0 {
					changed = f.put(cc, h, to, rets[0]) || changed
				}
				for k, t := range row.Writes {
					to, err := model.ParseDest(t)
					if err != nil || k >= len(args) || args[k] == nil {
						continue
					}
					written := reVal{}
					for x := range args[k].own().refs {
						written.addAll(h.read(x), "")
					}
					changed = f.put(cc, h, to, written) || changed
				}
			})
		}
		either(h, ways, len(ways) < len(closures))
	}
	return changed
}

// implicit walks the methods that the standard library calls on what it is given (fmt, errors, sort), as applyImplicit
// does: what the method returns goes to the results of the call.
func (f *reFrame) implicit(cc *callCtx, h reHeap) bool {
	c := cc.in.Callee
	if len(c.Implicit) == 0 || cc.recv != nil || len(f.w.e.callRowsOf(cc.sym)) > 0 ||
		c.ImplicitOperand < 0 || c.ImplicitOperand >= len(cc.args) || cc.args[c.ImplicitOperand] == nil {
		return false
	}
	op := cc.args[c.ImplicitOperand]
	ops := f.probe.variadicElems(op)
	if len(ops) == 0 {
		ops = []*sg.Value{op}
	}
	changed := false
	ids := slices.Clone(c.Implicit)
	slices.Sort(ids)
	for _, o := range ops {
		var ways []func(reHeap)
		for _, id := range ids {
			fn := f.w.e.prog.ByID[string(id)]
			if !hasReadBody(fn) {
				continue
			}
			ways = append(ways, func(h reHeap) {
				args := make([]reVal, len(fn.Params))
				args[0] = f.value(o)
				for _, r := range f.inline(cc.in, h, fn, args, nil) {
					changed = f.results(cc.in, elemsVal(h.elems(r))) || changed
				}
			})
		}
		either(h, ways, len(ways) < len(ids))
	}
	return changed
}

// model applies the rows of the rules to the call, as applyModel does.
func (f *reFrame) model(cc *callCtx, h reHeap) bool {
	rules := f.w.e.rules
	changed := false
	for _, san := range rules.Sanitizers[cc.sym] {
		c := cc.counted(san.SelfFirst || rules.SelfFirst[cc.sym])
		o := opOf(san)
		changed = f.flows(c, h, san.FlowsFor(c.recv != nil), &o) || changed
	}
	c := cc.counted(rules.SelfFirst[cc.sym])
	for _, p := range rules.Propagators[cc.sym] {
		if p.Pure || p.FlowsUnlessBody && f.probe.calleeHasBody(c) {
			continue
		}
		changed = f.flows(c, h, p.Flows, nil) || changed
		if f.w.e.opts.NumericTaint {
			changed = f.flows(c, h, p.NumericFlows, nil) || changed
		}
	}
	return changed
}

// flows moves what the rows say, with what a sanitizer's operation o does to it.
func (f *reFrame) flows(call *callCtx, h reHeap, flows []model.Flow, o *op) bool {
	changed := false
	for _, fl := range flows {
		cc := call.ofMove(fl)
		from, err1 := model.ParseSource(fl.From)
		to, err2 := model.ParseDest(fl.To)
		if err1 != nil || err2 != nil {
			continue
		}
		moved := reVal{}
		for _, v := range f.probe.selectVals(cc, from) {
			moved.addAll(f.read(h, v, fl, from), "")
		}
		if o != nil {
			for rel, c := range moved {
				var list []Elem
				for e := range c.elems {
					list = append(list, e)
				}
				kept := map[Elem]bool{}
				for _, e := range sanitize(list, *o, f.w.e.rules) {
					kept[e] = true
				}
				moved[rel] = &reCell{kept, c.refs, c.funcs, c.over}
			}
		}
		changed = f.put(cc, h, to, moved) || changed
	}
	return changed
}

// pointees are the places that a row writes through v: what v points to, and, where v is a slice of pointers (a
// variadic destination that the function was given), what its elements point to.
func pointees(h reHeap, v reVal) map[reRef]bool {
	out := map[reRef]bool{}
	for r := range v.own().refs {
		out[r] = true
		for rel, c := range h.read(r) {
			if rel != "" && elementsOnly(rel) {
				for x := range c.refs {
					out[x] = true
				}
			}
		}
	}
	return out
}

// read is what a row reads of the operand v.
func (f *reFrame) read(h reHeap, v *sg.Value, fl model.Flow, from model.Selector) reVal {
	val := f.value(v)
	path := ""
	if from.Field != "" {
		path = "/" + strings.Join(model.FieldNames(from.Field), "/")
	}
	switch {
	case from.Cell == "[k]":
		path += "/~k"
	case from.Cell != "":
		path += "/[]"
	}
	if from.Part != "" {
		path += "/" + model.PartStep(from.Part)
	}
	if path != "" {
		out := val.sub(path)
		for r := range val.own().refs {
			r.path += path
			out.addAll(h.read(r), "")
		}
		val = out
	}
	if fl.KeepShape || fl.SameShape || fl.Alias {
		if !fl.Alias {
			// the copy is of what is below the pointer, not of the pointer
			out := reVal{}
			out.addAll(val, "")
			for r := range val.own().refs {
				out.addAll(h.read(r), "")
			}
			return out
		}
		return val
	}
	return elemsVal(h.elems(val))
}

// put puts what a row moves where it says.
func (f *reFrame) put(cc *callCtx, h reHeap, to model.Selector, v reVal) bool {
	path := ""
	if to.Field != "" {
		path = "/" + strings.Join(model.FieldNames(to.Field), "/")
	}
	switch {
	case to.Cell == "[k]":
		path += "/~k"
	case to.Cell != "":
		path += "/[]"
	}
	if to.Content {
		path += "/" + model.ContentStep
	}
	if to.Part != "" {
		path += "/" + model.PartStep(to.Part)
	}
	at := reVal{}
	at.addAll(v, path)
	if to.Kind == model.SelResult {
		changed := false
		for i, d := range cc.in.Dsts {
			if to.All || i == to.Index {
				changed = f.set(cc.in, d, at) || changed
			}
		}
		return changed
	}
	changed := false
	for _, x := range f.probe.selectVals(cc, to) {
		refs := pointees(h, f.value(x))
		if len(refs) == 0 {
			changed = f.set(cc.in, x, at) || changed
			continue
		}
		for r := range refs {
			h.write(r, at, false)
		}
		if len(v) > 0 {
			f.count(cc.in)
		}
	}
	return changed
}
