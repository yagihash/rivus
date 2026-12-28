package taint

import (
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// The calls of recheck (recheck.go): the sources and sinks of the finding, the builtins, the rules, and the walk of a
// function of the path in the place of the call. Which arguments a sink reads, which operands a row of the rules counts
// and what a source gives are asked of the functions that the first analysis uses.

// sourceElems are what the source site of the finding gives a value of type typ.
func (f *reFrame) sourceElems(site *sites.Site, typ ir.TypeID) map[Elem]bool {
	f.w.sourced = true
	out := map[Elem]bool{}
	for _, label := range site.Labels {
		values, _ := f.probe.checkedSource(f.probe.sourceElem(label, site.ID, typ), site.Src, label)
		for _, x := range values {
			out[x] = true
		}
	}
	return out
}

// sitesAt are the sites of the finding at the instruction in, of the role.
func (f *reFrame) sitesAt(in *sg.Instr, role string) []*sites.Site {
	want := f.w.f.Source.ID
	if role == sites.RoleSink {
		want = f.w.f.Sink.ID
	}
	var out []*sites.Site
	for _, site := range f.w.e.sites.ByIRInstr[sites.IRInstr{Func: f.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}] {
		if site.ID == want && site.Role == role {
			out = append(out, site)
		}
	}
	return out
}

// fieldSource is what the source of the finding gives when in reads, writes or takes the address of a field.
func (f *reFrame) fieldSource(in *sg.Instr, v *sg.Value) map[Elem]bool {
	for _, site := range f.sitesAt(in, sites.RoleSource) {
		return f.sourceElems(site, typeOf(v))
	}
	return nil
}

// arrive takes the values that the sink of site reads.
func (f *reFrame) arrive(site *sites.Site, elems map[Elem]bool) {
	for e := range elems {
		if e.Kind == Real && e.Origin() == f.w.f.Source.ID && f.w.e.table.finds(site.ID, e.Label()) {
			f.w.labels[e.Label()] = true
		}
	}
}

// fieldSink is the sink of the finding that is an assignment to a field.
func (f *reFrame) fieldSink(in *sg.Instr, h reHeap, v reVal) {
	for _, site := range f.sitesAt(in, sites.RoleSink) {
		if site.Kind != sites.KindFieldWrite {
			continue
		}
		f.w.sinkSeen = true
		for i := range site.Sink {
			read := v
			if field := site.Sink[i].Field; field != "" {
				read = f.fields(h, v, field)
			}
			f.arrive(site, h.elems(read))
		}
	}
}

// fields is the value of the fields named by field ("a.b") below v.
func (f *reFrame) fields(h reHeap, v reVal, field string) reVal {
	path := "/" + strings.Join(model.FieldNames(field), "/")
	out := reVal{}
	if !h.overwritten(v.own().refs, path) {
		out = v.sub(path)
	}
	for r := range v.own().refs {
		r.path += path
		out.addAll(h.read(r), "")
	}
	return out
}

func (f *reFrame) call(in *sg.Instr, h reHeap) bool {
	switch in.Callee.Symbol {
	case symChanSend:
		if reservedShapeOK(in) {
			f.store(in, h, f.value(in.Args[0]).own().refs, "/[]", f.value(in.Args[1]))
			return false
		}
	case symChanRecv:
		if reservedShapeOK(in) {
			v := f.load(h, f.value(in.Args[0]).own().refs, "/[]", in.Dsts[0])
			return f.set(in, in.Dsts[0], v)
		}
	case symRangeStart:
		if reservedShapeOK(in) {
			return f.set(in, in.Dsts[0], f.value(in.Args[0]))
		}
	case symRangeNext, symRangeNextS:
		if reservedShapeOK(in) {
			iter := f.value(in.Args[0])
			key := f.load(h, iter.own().refs, "/~k", in.Dsts[1])
			changed := f.set(in, in.Dsts[1], key)
			var val reVal
			if in.Callee.Symbol == symRangeNextS {
				val = elemsVal(h.elems(iter))
			} else {
				val = f.load(h, iter.own().refs, "/[]", in.Dsts[2])
				val.addAll(iter.sub("/[]"), "")
				val.add("", &reCell{elems: iter.own().elems})
			}
			return f.set(in, in.Dsts[2], val) || changed
		}
	case symRunDefers:
		changed := false
		for i := len(f.defers) - 1; i >= 0; i-- {
			changed = f.apply(f.defers[i], h) || changed
		}
		return changed
	}
	if in.IR != nil && in.IR.Defer {
		if !slices.Contains(f.defers, in) {
			f.defers = append(f.defers, in)
		}
		return false
	}
	return f.apply(in, h)
}

// apply walks a call where it runs.
func (f *reFrame) apply(in *sg.Instr, h reHeap) bool {

	cc := &callCtx{in: in, sym: in.Callee.Symbol}
	if builtinName(in) != "" {
		return f.builtin(in, h, builtinName(in))
	}
	if cc.sym == "" {
		cc.sym = f.probe.replacedClosureName(in)
	}
	cc.recv, cc.args = in.Recv(), in.CallArgs()
	cc.roots = callRoots(in)
	if vc := in.Callee.ValueCands; in.Callee.Kind == ir.CalleeValue && len(vc) == 1 {
		cc = f.probe.valueCtx(cc, vc[0])
	}

	changed := f.callSites(cc, h)
	changed = f.callRows(cc, h) || changed

	rules := f.w.e.rules
	modelled := cc.sym != "" && rules.HasModel(cc.sym) && !ownImplStandsForModel(in)
	fns, bindings := f.probe.callees(in)
	var closures []*reClosure
	if in.Callee.Kind == ir.CalleeValue && len(in.Args) > 0 {
		for c := range f.value(in.Args[0]).own().funcs {
			closures = append(closures, c)
		}
		slices.SortFunc(closures, func(a, b *reClosure) int { return strings.Compare(a.fn.ID, b.fn.ID) })
		if len(closures) > 0 {
			fns = nil
			for _, c := range closures {
				fns = append(fns, callee{c.fn.ID, c.fn})
			}
		}
	}
	changed = f.implicit(cc, h) || changed
	if modelled {
		changed = f.model(cc, h) || changed
		fns = f.probe.bodiesRead(cc.sym, fns)
		if len(fns) == 0 {
			return f.ownObjects(in) || changed
		}
	}

	external := len(fns) == 0
	var ways []func(reHeap)
	skipped := false
	for i, c := range fns {
		if c.fn == nil || len(c.fn.Blocks) == 0 {
			external, skipped = true, true
			continue
		}
		// a function of the path, and one of the project that a pointer goes into or comes out of: it may make the objects
		// that the path reads and writes
		if !f.w.funcs[c.fn.ID] && (c.fn.Dep || !passesPointers(in)) {
			skipped = true
			continue
		}
		// what each way that runs the function captured: a function value has its own with each closure that it holds
		var captured [][]reVal
		if len(closures) > 0 {
			if slices.ContainsFunc(fns[:i], func(x callee) bool { return x.fn == c.fn }) {
				continue
			}
			for _, cl := range closures {
				if cl.fn == c.fn {
					captured = append(captured, cl.bindings)
				}
			}
		} else {
			b := bindings
			if cb, ok := in.CandidateBindings[c.fn]; ok {
				b = cb
			}
			var free []reVal
			for _, v := range b {
				free = append(free, f.value(v))
			}
			captured = [][]reVal{free}
		}
		for _, free := range captured {
			ways = append(ways, func(h reHeap) {
				var args []reVal
				for _, a := range cc.argv() {
					args = append(args, f.value(a))
				}
				for i, r := range f.inline(in, h, c.fn, args, free) {
					if i < len(in.Dsts) {
						changed = f.set(in, in.Dsts[i], r) || changed
					}
				}
			})
		}
	}
	either(h, ways, skipped)
	ruleOnly := cc.sym != "" && len(rules.CallSources[cc.sym]) > 0
	if external && !modelled && !ruleOnly {
		changed = f.unmodeled(cc, h) || changed
	}
	return f.ownObjects(in) || changed
}

// passesPointers says whether an operand or a result of the call is a pointer or a container.
func passesPointers(in *sg.Instr) bool {
	return slices.ContainsFunc(in.Args, pointerLike) || slices.ContainsFunc(in.Dsts, pointerLike)
}

// ownObjects gives each pointer that a call returns and that no walk says where it points an object of its own, so that
// what is written through it is read through it.
func (f *reFrame) ownObjects(in *sg.Instr) bool {
	changed := false
	for i, d := range in.Dsts {
		if !pointerLike(d) || len(f.env[d].own().refs) > 0 {
			continue
		}
		id := f.w.obj(reObjKey{kind: "call", ctx: f.ctx, in: in, name: strconv.Itoa(i)})
		if f.loops[in.Block] {
			f.w.summaryO[id] = true
		}
		changed = f.set(in, d, refVal(reRef{obj: id})) || changed
	}
	return changed
}

// inline walks fn in the place of the call in, with the values of its parameters, and returns what it returns.
func (f *reFrame) inline(in *sg.Instr, h reHeap, fn *sg.Func, args, free []reVal) []reVal {
	times := 0
	for _, s := range f.stack {
		if s == fn {
			times++
		}
	}
	if times >= recheckRepeat-1 {
		f.w.unfollowed["recursion of "+fn.ID] = true
		return nil
	}
	ctx := f.ctx + ">" + strconv.Itoa(in.IRBlock) + "." + strconv.Itoa(in.IRIndex) + ":" + fn.ID
	rets, after := f.w.run(fn, ctx, f.stack, f.loops[in.Block], args, free, h, f.budget, f.evals)
	h.replace(after)
	return rets
}

// either walks ways, of which one runs at this place (the functions that one call may reach): each from the memory
// before it, so that what one writes another does not read. h gets what any of them leaves, and what was there before
// where none of them may be what runs (more).
func either(h reHeap, ways []func(reHeap), more bool) {
	if len(ways) == 0 {
		return
	}
	after := reHeap{}
	for _, way := range ways {
		branch := h.clone()
		way(branch)
		after.join(branch)
	}
	if more {
		after.join(h)
	}
	h.replace(after)
}

// callSites applies the source and the sink of the finding that are at the call.
func (f *reFrame) callSites(cc *callCtx, h reHeap) bool {
	changed := false
	for _, site := range f.sitesAt(cc.in, sites.RoleSource) {
		if site.Given != nil {
			f.w.unfollowed["a source that the call is given and calls"] = true
			continue
		}
		outOnly := false
		for _, src := range site.Src {
			outOnly = outOnly || len(src.Out) > 0
		}
		if !outOnly {
			for _, d := range cc.in.Dsts {
				changed = f.set(cc.in, d, elemsVal(f.sourceElems(site, typeOf(d)))) || changed
			}
		}
		for _, src := range site.Src {
			args := cc.argsAs(src.SelfFirst)
			for _, i := range src.Out {
				if i >= len(args) {
					continue
				}
				dsts := []*sg.Value{args[i]}
				dsts = append(dsts, f.probe.variadicElems(args[i])...)
				for _, v := range dsts {
					f.store(cc.in, h, f.value(v).own().refs, "", elemsVal(f.sourceElems(site, typeOf(v))))
				}
			}
		}
	}
	for _, site := range f.sitesAt(cc.in, sites.RoleSink) {
		if site.Given != nil {
			f.w.unfollowed["a sink that the call is given and calls"] = true
			continue
		}
		f.w.sinkSeen = true
		sc := cc
		if site.Callee != "" && cc.in.Callee.Kind == ir.CalleeDynamic {
			x := *cc
			x.sym = site.Symbol
			sc = &x
		} else if site.Callee != "" {
			for _, c := range cc.in.Callee.ValueCands {
				if string(c.ID) == site.Callee {
					sc = f.probe.valueCtx(cc, c)
				}
			}
		}
		f.checkSink(sc, h, site)
	}
	return changed
}

func (f *reFrame) checkSink(cc *callCtx, h reHeap, site *sites.Site) {
	ops, shape := cc.argv(), cc.shape()
	var vals []*sg.Value
	for _, i := range sites.SinkArgOperands(site.Sink, shape) {
		vals = append(vals, ops[i])
	}
	for i := range site.Sink {
		if site.Sink[i].WholeRecv() && cc.recv != nil {
			vals = append(vals, cc.recv)
			break
		}
	}
	more, _ := f.probe.varargSinkVals(cc, site)
	for _, v := range append(vals, more...) {
		f.arrive(site, h.elems(f.value(v)))
	}
	for _, p := range sites.SinkPartsAt(site.Sink, shape) {
		var v *sg.Value
		switch {
		case p.Recv:
			v = cc.recv
		case p.Arg != nil && *p.Arg < len(ops):
			v = ops[*p.Arg]
		}
		if v != nil {
			f.arrive(site, h.elems(f.fields(h, f.value(v), p.Field)))
		}
	}
}

// results puts v into each result of the call that can hold data.
func (f *reFrame) results(in *sg.Instr, v reVal) bool {
	changed := false
	for _, d := range in.Dsts {
		if d != nil && d.Class != ir.ClassBool {
			changed = f.set(in, d, v) || changed
		}
	}
	return changed
}

// unmodeled is what the first analysis does with a call that is not read and has no model: the operands go into the
// results.
func (f *reFrame) unmodeled(cc *callCtx, h reHeap) bool {
	elems := map[Elem]bool{}
	for _, a := range cc.argv() {
		for e := range h.elems(f.value(a)) {
			elems[e] = true
		}
	}
	return f.results(cc.in, elemsVal(elems))
}

func (f *reFrame) builtin(in *sg.Instr, h reHeap, name string) bool {
	args := in.CallArgs()
	switch name {
	case "append":
		if len(args) == 0 || len(in.Dsts) == 0 {
			return false
		}
		// the result is a slice of its own that holds what both hold
		obj := reRef{obj: f.w.obj(reObjKey{kind: "call", ctx: f.ctx, in: in})}
		if f.loops[in.Block] {
			f.w.summaryO[obj.obj] = true
		}
		out := refVal(obj)
		for i, a := range args {
			v := f.value(a)
			if i > 0 && !a.IsPointerLike() {
				h.write(reRef{obj: obj.obj, path: "/[]"}, v, false)
				continue
			}
			for r := range v.own().refs {
				s := h.read(r)
				if i > 0 {
					// the elements come after those of the first argument: not at the places they were
					s = shifted(s)
				}
				if len(s) > 0 {
					h.write(obj, s, false)
				}
			}
			out.add("", &reCell{elems: v.own().elems})
		}
		return f.set(in, in.Dsts[0], out)
	case "copy":
		if len(args) < 2 {
			return false
		}
		src := f.value(args[1])
		for d := range f.value(args[0]).own().refs {
			if !args[1].IsPointerLike() {
				h.write(reRef{obj: d.obj, path: d.path + "/[]"}, src, false)
				continue
			}
			for s := range src.own().refs {
				h.write(d, h.read(s), false)
			}
		}
		return false
	case "len", "cap":
		if !f.w.e.opts.NumericTaint || len(args) == 0 {
			return false
		}
		return f.results(in, elemsVal(h.elems(f.value(args[0]))))
	case "recover":
		return f.results(in, elemsVal(f.w.thrown))
	case "complex", "real", "imag", "delete", "clear", "close", "print", "println", "ssa:deferstack":
		return false
	case "ssa:wrapnilchk", "min", "max", "unsafe.String", "unsafe.Slice", "unsafe.StringData", "unsafe.SliceData", "unsafe.Add":
		if len(in.Dsts) == 0 {
			return false
		}
		changed := false
		for i, a := range args {
			if i > 0 && name != "min" && name != "max" {
				break
			}
			changed = f.set(in, in.Dsts[0], f.value(a)) || changed
		}
		return changed
	}
	f.w.unfollowed["builtin."+name] = true
	return false
}

// shifted is the elements of a slice at places that are not known.
func shifted(v reVal) reVal {
	out := reVal{}
	for rel, c := range v {
		if seg := segments(rel); len(seg) > 0 && strings.HasPrefix(seg[0], "[") {
			seg[0] = "[]"
			rel = "/" + strings.Join(seg, "/")
		}
		out.add(rel, c)
	}
	return out
}
