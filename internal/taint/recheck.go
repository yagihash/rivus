package taint

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// recheck walks the functions of the path of a finding again, without cutting or merging an access path, and says
// whether the value of its source reaches its sink. It is an interpretation of those functions alone: every
// instruction is followed with the object (which allocation, parameter or global) and the path of fields that it reads
// and writes, a call of a function of the path is walked in the place of the call, and a call that is not read and has no
// model moves what the first analysis moves, its operands into its results (recheck_rules.go says what is done with the
// rows of the rules). The answer is
// "reaches" or "unknown": it never says that the value does not reach.
//
// The memory is flow sensitive (a strong write only to the one object of an address that no loop makes), so a value that
// was overwritten before the sink is not found.

// recheckBudget is the number of instructions, each in its context, that may move something before the walk is given up
// ("unknown"). It is counted, not timed, so that the answer of a finding is the same on every machine.
const recheckBudget = 200

// recheckRepeat is how many times one struct type may be in a path.
const recheckRepeat = 3

type recheckReason string

const (
	recheckTypeRepeated recheckReason = "type_repeated" // a path had one type recheckRepeat times
	recheckOverBudget   recheckReason = "budget"
	recheckUnfollowed   recheckReason = "unfollowed"   // an instruction or a call that the walk does not follow
	recheckOtherObject  recheckReason = "other_object" // the value was put in memory, but not where the sink reads
	recheckNotReached   recheckReason = "not_reached"  // the walk did not come to the source or the sink
)

type recheckResult struct {
	reaches bool
	// labels are the labels that the value has where it arrives, sorted (for judging the rules of the sink again).
	labels []string
	// reason is why the answer is unknown, with what it was (detail).
	reason recheckReason
	detail string
	// instrs is the instructions that moved something (the unit of recheckBudget).
	instrs int
}

type reInstr struct {
	ctx string
	in  *sg.Instr
}

type reObjKey struct {
	kind string // "alloc", "param", "global", "lazy", "free", "call"
	ctx  string
	in   *sg.Instr
	name string
}

type walker struct {
	e *Engine
	f *Finding
	// funcs are the functions of the path.
	funcs map[string]bool

	objs     map[reObjKey]reObj
	summaryO map[reObj]bool // an object that stands for more than one (made in a loop)
	closures map[reInstr]*reClosure
	made     []*reClosure
	entered  map[*sg.Func]bool

	moved  map[reInstr]bool
	budget int
	evals  int
	over   bool
	labels map[string]bool
	// sourced and sinkSeen: the walk came to the source and to the sink.
	sourced, sinkSeen bool
	stored            bool // taint was written to memory
	repeated          string
	// thrown is the taint of the values that are panicked, which recover() gives (not told apart by where)
	thrown     map[Elem]bool
	unfollowed map[string]bool
}

func (e *Engine) recheck(f *Finding) recheckResult { return e.recheckWith(f, recheckBudget) }

func (e *Engine) recheckWith(f *Finding, budget int) recheckResult {
	w := &walker{
		e: e, f: f, budget: budget, funcs: map[string]bool{f.Source.Func: true, f.Sink.Func: true},
		objs: map[reObjKey]reObj{}, summaryO: map[reObj]bool{}, closures: map[reInstr]*reClosure{},
		thrown: map[Elem]bool{}, entered: map[*sg.Func]bool{}, moved: map[reInstr]bool{}, labels: map[string]bool{}, unfollowed: map[string]bool{},
	}
	var order []string
	if len(f.Paths) > 0 {
		for _, st := range f.Paths[0].StepList() {
			if st.Func != "" && !w.funcs[st.Func] {
				w.funcs[st.Func] = true
				order = append(order, st.Func)
			}
		}
	}
	order = append([]string{f.Source.Func}, append(order, f.Sink.Func)...)
	heap := reHeap{}
	budgetEvals := budget * 100
	for _, id := range w.roots(order) {
		if w.over {
			break
		}
		if fn := e.prog.ByID[id]; fn != nil && !w.entered[fn] {
			heap = w.runRoot(fn, nil, heap, budget, budgetEvals)
		}
	}
	// a closure that nothing on the path calls is run after what made it, with what it captured
	for i := 0; i < len(w.made) && !w.over; i++ {
		if c := w.made[i]; w.funcs[c.fn.ID] && !w.entered[c.fn] {
			heap = w.runRoot(c.fn, c.bindings, heap, budget, budgetEvals)
		}
	}
	// a function of the path that no root calls
	for _, id := range order {
		if fn := e.prog.ByID[id]; fn != nil && !w.entered[fn] && !w.over {
			heap = w.runRoot(fn, nil, heap, budget, budgetEvals)
		}
	}
	return w.result()
}

// roots are the functions of the path that no other function of the path calls or makes, in the order of the path.
func (w *walker) roots(order []string) []string {
	called := map[string]bool{}
	for id := range w.funcs {
		fn := w.e.prog.ByID[id]
		if fn == nil {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Static != nil && in.Static != fn {
					called[in.Static.ID] = true
				}
				if in.Op == ir.OpMakeClosure && string(in.IR.Func) != fn.ID {
					called[string(in.IR.Func)] = true
				}
				for _, a := range in.Args {
					if a != nil && a.Kind == sg.KFunc && a.Fn != nil && a.Fn != fn {
						called[a.Fn.ID] = true
					}
				}
				for _, c := range in.CandidateFns {
					if c != fn {
						called[c.ID] = true
					}
				}
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, id := range order {
		if !called[id] && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (w *walker) result() recheckResult {
	res := recheckResult{instrs: len(w.moved)}
	switch {
	case len(w.labels) > 0 && !w.over:
		res.reaches = true
		for l := range w.labels {
			res.labels = append(res.labels, l)
		}
		sort.Strings(res.labels)
	case w.over:
		res.reason, res.detail = recheckOverBudget, "more than "+strconv.Itoa(w.budget)+" instructions"
	case w.repeated != "":
		res.reason, res.detail = recheckTypeRepeated, w.repeated
	case len(w.unfollowed) > 0:
		var list []string
		for k := range w.unfollowed {
			list = append(list, k)
		}
		sort.Strings(list)
		res.reason, res.detail = recheckUnfollowed, strings.Join(list, ", ")
	case !w.sourced:
		res.reason, res.detail = recheckNotReached, "source"
	case !w.sinkSeen:
		res.reason, res.detail = recheckNotReached, "sink"
	case w.stored:
		res.reason, res.detail = recheckOtherObject, "the value was written to memory that the sink does not read"
	default:
		res.reason, res.detail = recheckUnfollowed, "the value is lost on the way"
	}
	return res
}

func (w *walker) obj(k reObjKey) reObj {
	id, ok := w.objs[k]
	if !ok {
		id = reObj(len(w.objs) + 1)
		w.objs[k] = id
	}
	return id
}

// reFrame is one walk of one function.
type reFrame struct {
	w     *walker
	probe *state // the state of the function, for the engine's own questions about it
	fn    *sg.Func
	ctx   string
	stack []*sg.Func
	env   map[*sg.Value]reVal
	loops map[*sg.Block]bool // the blocks that can run again
	rets  []reVal
	// defers are the deferred calls, which are walked where the function runs them
	defers []*sg.Instr
	budget int
	evals  int // the most evaluations before the walk is given up
}

func (w *walker) runRoot(fn *sg.Func, bindings []reVal, heap reHeap, budget, evals int) reHeap {
	args := make([]reVal, len(fn.Params))
	for i, p := range fn.Params {
		args[i] = reVal{}
		if p.IsPointerLike() {
			args[i] = refVal(reRef{obj: w.obj(reObjKey{kind: "param", name: fn.ID + "#" + strconv.Itoa(i)})})
		}
	}
	free := make([]reVal, len(fn.FreeVars))
	for i := range free {
		if i < len(bindings) {
			free[i] = bindings[i]
		} else {
			free[i] = refVal(reRef{obj: w.obj(reObjKey{kind: "free", name: fn.ID + "#" + strconv.Itoa(i)})})
		}
	}
	_, out := w.run(fn, fn.ID, nil, false, args, free, heap, budget, evals)
	return out
}

// run walks fn with the values of its parameters and free variables, and returns what it returns and the memory after.
// inLoop says that the call of fn can run again, so that all of fn can.
func (w *walker) run(fn *sg.Func, ctx string, stack []*sg.Func, inLoop bool, args, free []reVal, heap reHeap, budget, evals int) ([]reVal, reHeap) {
	w.entered[fn] = true
	if len(fn.Blocks) == 0 {
		return nil, heap
	}
	f := &reFrame{w: w, probe: w.e.newState(fn), fn: fn, ctx: ctx, stack: append(stack[:len(stack):len(stack)], fn),
		env: map[*sg.Value]reVal{}, loops: map[*sg.Block]bool{}, budget: budget, evals: evals}
	for _, b := range fn.Blocks {
		f.loops[b] = inLoop || slices.ContainsFunc(b.Succs, func(s *sg.Block) bool {
			return anyBlock(s, nil, func(x *sg.Block) bool { return x == b })
		})
	}
	for i, p := range fn.Params {
		v := reVal{}
		if i < len(args) {
			v.addAll(args[i], "")
		}
		for _, site := range w.e.sites.ByIRParam[sites.IRParam{Func: fn.IR.ID, Index: i}] {
			if site.ID == w.f.Source.ID && site.Role == sites.RoleSource {
				v.add("", &reCell{elems: f.sourceElems(site, p.Type)})
			}
		}
		f.env[p] = v
	}
	for i, p := range fn.FreeVars {
		if i < len(free) {
			f.env[p] = free[i]
		}
	}

	in := map[*sg.Block]reHeap{fn.Blocks[0]: heap.clone()}
	out := map[*sg.Block]reHeap{}
	work := []*sg.Block{fn.Blocks[0]}
	queued := map[*sg.Block]bool{fn.Blocks[0]: true}
	for len(work) > 0 && !w.over {
		b := work[0]
		work, queued[b] = work[1:], false
		h := in[b].clone()
		grew := false
		for _, ins := range b.Instrs {
			grew = f.step(ins, h) || grew
			if w.over {
				break
			}
		}
		changed := out[b] == nil || grew
		if out[b] == nil {
			out[b] = h
		} else if out[b].join(h) {
			changed = true
		}
		for _, s := range b.Succs {
			first := in[s] == nil
			if first {
				in[s] = reHeap{}
			}
			if in[s].join(out[b]) || first || changed && first {
				if !queued[s] {
					queued[s] = true
					work = append(work, s)
				}
			}
		}
		// the values of a loop can grow while the memory does not: the blocks that follow are walked again
		if grew {
			for _, s := range b.Succs {
				if !queued[s] {
					queued[s] = true
					work = append(work, s)
				}
			}
		}
	}

	end := reHeap{}
	returned := false
	for _, b := range fn.Blocks {
		t := b.Terminator()
		if t != nil && t.Op == sg.OpReturn && out[b] != nil {
			end.join(out[b])
			returned = true
		}
	}
	if !returned {
		for _, h := range out {
			end.join(h)
		}
	}
	return f.rets, end
}

// count notes that an instruction moved something, and gives the walk up over the budget.
func (f *reFrame) count(in *sg.Instr) {
	k := reInstr{f.ctx, in}
	if !f.w.moved[k] {
		f.w.moved[k] = true
		if len(f.w.moved) > f.budget {
			f.w.over = true
		}
	}
}

// value is what the operand v holds.
func (f *reFrame) value(v *sg.Value) reVal {
	switch v.Kind {
	case sg.KConst, sg.KUndef:
		return reVal{}
	case sg.KFunc:
		if v.Fn != nil {
			return reVal{"": {funcs: map[*reClosure]bool{f.w.closure(reInstr{"func:" + v.Fn.ID, nil}, v.Fn): true}}}
		}
		return reVal{}
	case sg.KGlobal:
		return refVal(reRef{obj: f.w.obj(reObjKey{kind: "global", name: v.Name})})
	}
	return f.env[v]
}

func (w *walker) closure(at reInstr, fn *sg.Func) *reClosure {
	c := w.closures[at]
	if c == nil {
		c = &reClosure{fn: fn}
		w.closures[at] = c
		w.made = append(w.made, c)
	}
	return c
}

// set puts v into the destination d. A number or a bool holds no taint, as in the first analysis.
func (f *reFrame) set(in *sg.Instr, d *sg.Value, v reVal) bool {
	if d == nil || len(v) == 0 {
		return false
	}
	if f.probe.numericRoot(own(d)) {
		kept := reVal{}
		for rel, c := range v {
			if len(c.refs)+len(c.funcs) > 0 {
				kept[rel] = &reCell{refs: c.refs, funcs: c.funcs}
			}
		}
		v = kept
	}
	cur := f.env[d]
	if cur == nil {
		cur = reVal{}
		f.env[d] = cur
	}
	changed := cur.addAll(v, "")
	if changed {
		f.count(in)
	}
	return changed
}

// store writes v to the places of refs, followed by the path suffix.
func (f *reFrame) store(in *sg.Instr, h reHeap, refs map[reRef]bool, suffix string, v reVal) {
	strong := len(refs) == 1
	for r := range refs {
		r.path += suffix
		h.write(r, v, strong && !f.loops[in.Block] && !f.w.summaryO[r.obj] && !strings.Contains(r.path, "["))
	}
	if len(refs) > 0 && len(v) > 0 {
		f.count(in)
		for _, c := range v {
			if len(c.elems) > 0 {
				f.w.stored = true
			}
		}
	}
}

// load reads the places of refs, followed by the path suffix. What is not there, of a pointer, is an object of its own.
func (f *reFrame) load(h reHeap, refs map[reRef]bool, suffix string, d *sg.Value) reVal {
	out := reVal{}
	for r := range refs {
		r.path += suffix
		v := h.read(r)
		if d != nil && d.IsPointerLike() && len(v.own().refs)+len(v.own().funcs) == 0 {
			id := f.w.obj(reObjKey{kind: "lazy", name: strconv.Itoa(int(r.obj)) + r.path})
			v.add("", &reCell{refs: map[reRef]bool{{obj: id}: true}})
		}
		for rel, c := range v {
			if len(c.refs) > 0 {
				refs := make(map[reRef]bool, len(c.refs))
				for x := range c.refs {
					x.chain = r.chain
					refs[x] = true
				}
				c = &reCell{c.elems, refs, c.funcs, c.over}
			}
			out.add(rel, c)
		}
	}
	return out
}

// through is the places that the fields path below base are at, with the type of the struct in the chain of each. A path
// that would have one type recheckRepeat times is left.
func (f *reFrame) through(base *sg.Value, refs map[reRef]bool) map[reRef]bool {
	t := "\x00" + strings.TrimPrefix(string(base.Type), "*") + "\x00"
	out := map[reRef]bool{}
	for r := range refs {
		if strings.Count(r.chain, t) >= recheckRepeat-1 {
			f.w.repeated = strings.Trim(t, "\x00")
			continue
		}
		r.chain += t
		out[r] = true
	}
	return out
}

func (f *reFrame) step(in *sg.Instr, h reHeap) bool {
	f.w.evals++
	if f.w.evals > f.evals {
		f.w.over = true
		return false
	}
	var dst *sg.Value
	if len(in.Dsts) > 0 {
		dst = in.Dsts[0]
	}
	changed := false
	switch in.Op {
	case sg.OpPhi, ir.OpCopy, ir.OpConvert, ir.OpTypeAssert, ir.OpUnop:
		for _, a := range in.Args {
			v := f.value(a)
			if in.Op == ir.OpCopy || in.Op == ir.OpConvert {
				v = f.textOf(h, a, dst, v)
			}
			changed = f.set(in, dst, v) || changed
		}
	case ir.OpBinop:
		if isComparison(in.IR.Operator) && !f.w.e.opts.NumericTaint {
			return false
		}
		elems := map[Elem]bool{}
		for _, a := range in.Args {
			for e := range h.elems(f.value(a)) {
				elems[e] = true
			}
		}
		changed = f.set(in, dst, elemsVal(elems))
	case ir.OpAlloc:
		id := f.w.obj(reObjKey{kind: "alloc", ctx: f.ctx, in: in})
		if f.loops[in.Block] {
			f.w.summaryO[id] = true
		}
		changed = f.set(in, dst, refVal(reRef{obj: id}))
	case ir.OpLoad:
		v := f.value(in.Args[0])
		out := f.load(h, v.own().refs, "", dst)
		// the taint of the pointer and what is kept below it go with what is read; where it points is not what is read
		if !h.overwritten(v.own().refs, "") {
			for rel, c := range v.sub("") {
				if rel == "" {
					c = &reCell{elems: c.elems}
				}
				out.add(rel, c)
			}
		}
		changed = f.set(in, dst, out)
	case ir.OpGlobalLoad:
		g := reRef{obj: f.w.obj(reObjKey{kind: "global", name: in.IR.Global})}
		changed = f.set(in, dst, f.load(h, map[reRef]bool{g: true}, "", dst))
	case ir.OpGlobalStore:
		g := reRef{obj: f.w.obj(reObjKey{kind: "global", name: in.IR.Global})}
		f.store(in, h, map[reRef]bool{g: true}, "", f.value(in.Args[0]))
	case ir.OpStore:
		f.store(in, h, f.value(in.Args[0]).own().refs, "", f.value(in.Args[1]))
	case ir.OpFieldLoad:
		base := f.value(in.Args[0])
		field := "/" + in.IR.Field
		var out reVal
		if in.Args[0].Class == ir.ClassPointer {
			out = f.load(h, f.through(in.Args[0], base.own().refs), field, dst)
			// what a rule put below a pointer is kept with the value, and a tainted pointer taints what is read through it
			if !h.overwritten(base.own().refs, field) {
				out.addAll(base.sub(field), "")
			}
		} else {
			out = base.sub(field)
			if dst.IsPointerLike() && len(out.own().refs) == 0 {
				out = f.load(h, map[reRef]bool{{obj: f.w.obj(reObjKey{kind: "lazy", ctx: f.ctx, in: in})}: true}, field, dst)
			}
		}
		if elems := f.fieldSource(in, dst); len(elems) > 0 {
			out.add("", &reCell{elems: elems})
		}
		changed = f.set(in, dst, out)
	case ir.OpFieldStore:
		v := f.value(in.Args[1])
		if elems := f.fieldSource(in, in.Args[1]); len(elems) > 0 {
			v = reVal{"": {elems: elems}}
		}
		f.fieldSink(in, h, v)
		f.store(in, h, f.through(in.Args[0], f.value(in.Args[0]).own().refs), "/"+in.IR.Field, v)
	case ir.OpAddrOf:
		refs, ok := f.addr(in)
		if !ok {
			f.w.unfollowed["addr_of"] = true
			return false
		}
		v := reVal{}
		if len(refs) > 0 {
			v[""] = &reCell{refs: refs}
		}
		if len(in.Args) > 0 {
			v.add("", &reCell{elems: f.value(in.Args[0]).own().elems})
		}
		if elems := f.fieldSource(in, dst); len(elems) > 0 {
			v.add("", &reCell{elems: elems})
		}
		changed = f.set(in, dst, v)
	case ir.OpIndexLoad:
		base := f.value(in.Args[0])
		seg := elemSeg(in.Args[1])
		out := f.load(h, base.own().refs, "/"+seg, dst)
		if !h.overwritten(base.own().refs, "/"+seg) {
			out.addAll(base.sub("/"+seg), "")
			out.add("", &reCell{elems: base.own().elems})
		}
		changed = f.set(in, dst, out)
	case ir.OpIndexStore:
		refs := f.value(in.Args[0]).own().refs
		if in.IR.Keyed {
			f.store(in, h, refs, "/~k", f.value(in.Args[1]))
		}
		f.store(in, h, refs, "/"+elemSeg(in.Args[1]), f.value(in.Args[2]))
	case ir.OpMakeClosure:
		fn := f.w.e.prog.ByID[string(in.IR.Func)]
		if fn == nil {
			f.w.unfollowed["make_closure"] = true
			return false
		}
		c := f.w.closure(reInstr{f.ctx, in}, fn)
		for i, b := range in.Args {
			if i >= len(c.bindings) {
				c.bindings = append(c.bindings, reVal{})
			}
			c.bindings[i].addAll(f.value(b), "")
		}
		changed = f.set(in, dst, reVal{"": {funcs: map[*reClosure]bool{c: true}}})
	case ir.OpCall:
		changed = f.call(in, h)
	case sg.OpReturn:
		for i, a := range in.Args {
			if i >= len(f.rets) {
				f.rets = append(f.rets, reVal{})
			}
			f.rets[i].addAll(f.value(a), "")
		}
	case sg.OpThrow:
		for _, a := range in.Args {
			for e := range h.elems(f.value(a)) {
				f.w.thrown[e] = true
			}
		}
	case ir.OpExceptionValue, ir.OpUnsupported:
		f.w.unfollowed[string(in.Op)] = true
	case sg.OpJump, sg.OpBranch, sg.OpUnreachable, ir.OpConst, ir.OpParam:
	default:
		f.w.unfollowed[string(in.Op)] = true
	}
	return changed
}

// textOf is v as a copy or a conversion of a makes it: a text made of a slice, or a slice made of a text, is the taint of
// what a holds. Every other one (a pointer put into an interface) is the value itself.
func (f *reFrame) textOf(h reHeap, a, d *sg.Value, v reVal) reVal {
	if d != nil && (a.Type == "string" && d.Class == ir.ClassContainer || d.Type == "string" && a.Class == ir.ClassContainer) {
		return elemsVal(h.elems(v))
	}
	return v
}

// addr is the places that the address of in (&x.f, &x[i]) points to.
func (f *reFrame) addr(in *sg.Instr) (map[reRef]bool, bool) {
	var refs map[reRef]bool
	switch {
	case in.IR.Global != "":
		refs = map[reRef]bool{{obj: f.w.obj(reObjKey{kind: "global", name: in.IR.Global})}: true}
	case len(in.Args) > 0:
		refs = f.value(in.Args[0]).own().refs
	default:
		return nil, false
	}
	next := 1
	for i, st := range in.IR.Path {
		seg := ""
		switch st.Kind {
		case ir.StepField:
			if i == 0 && in.IR.Global == "" {
				refs = f.through(in.Args[0], refs)
			}
			seg = st.Field
		case ir.StepIndex:
			seg = "[]"
			if k, ok := st.ElemNumber(); ok {
				seg = "[" + strconv.Itoa(k-1) + "]"
			} else if next < len(in.Args) {
				seg = elemSeg(in.Args[next])
				next++
			}
		default:
			return nil, false
		}
		moved := make(map[reRef]bool, len(refs))
		for r := range refs {
			r.path += "/" + seg
			moved[r] = true
		}
		refs = moved
	}
	return refs, true
}

// elemSeg is the segment of the element that the index i names.
func elemSeg(i *sg.Value) string {
	if i != nil && i.Kind == sg.KConst && i.Const != nil {
		return "[" + strings.ReplaceAll(i.Const.Value, "/", "\\") + "]"
	}
	return "[]"
}
