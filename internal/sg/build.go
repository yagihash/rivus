package sg

import (
	"context"
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/valuecalls"
)

// Build makes the SSA graph of every function of the program.
func Build(src ir.Source) (*Program, error) { return build(context.Background(), src, false) }

// BuildConsuming is Build that lets the source go of the functions as it
// goes (the source is released afterwards): the graph keeps what it needs, and
// the program is not in memory twice.
func BuildConsuming(src ir.Source) (*Program, error) {
	return build(context.Background(), src, true)
}

// BuildConsumingContext is BuildConsuming that gives up, with the error of ctx, between two functions once ctx ended.
func BuildConsumingContext(ctx context.Context, src ir.Source) (*Program, error) {
	return build(ctx, src, true)
}

func build(ctx context.Context, src ir.Source, consume bool) (*Program, error) {
	valuecalls.Resolve(src)
	p := src.Header()
	out := &Program{IR: p, ByID: map[string]*Func{}, Globals: map[string]*Value{}, GlobalPos: map[string]ir.Pos{}, GlobalType: map[string]ir.TypeID{}}
	for _, g := range p.Globals {
		out.GlobalPos[g.Name] = g.Pos
		if _, ok := out.GlobalType[g.Name]; !ok {
			out.GlobalType[g.Name] = g.Type
		}
	}
	for i, n := 0, src.Len(); i < n; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		h := src.Head(i)
		if h.Gone {
			continue
		}
		ref := ir.Ref{ID: h.ID, Seq: i}
		f, err := src.Func(ref)
		if err != nil {
			return nil, &ir.ReadError{Ref: ref, Err: err}
		}
		for bi := range f.Blocks {
			for _, e := range f.Blocks[bi].Succs {
				if e.Kind == ir.EdgeException {
					out.HasExceptions = true
				}
			}
		}
		fn, err := buildFunc(out, f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.ID, err)
		}
		out.Funcs = append(out.Funcs, fn)
		out.ByID[fn.ID] = fn
		if consume {
			src.Drop(ref)
		}
	}
	if consume {
		src.Release()
	}
	out.infos = nil
	out.link()
	out.linkEnvClosures()
	out.resolveValueCalls()
	return out, nil
}

// link resolves the functions that calls and function values name.
func (p *Program) link() {
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for _, v := range in.Args {
					if v.Kind == KFunc && v.Fn == nil {
						v.Fn = p.ByID[string(v.FuncID)]
					}
				}
				if in.Callee == nil {
					continue
				}
				switch in.Callee.Kind {
				case ir.CalleeStatic:
					in.StaticID = in.Callee.Func
					in.Static = p.ByID[string(in.Callee.Func)]
				case ir.CalleeValue:
					// A closure made right there is a static call with the
					// captured values (as go/ssa has it). It may have been
					// copied into a variable on the way.
					fn := (*Value)(nil)
					if len(in.Args) > 0 {
						fn = in.Args[0]
						for i := 0; i < 8 && fn.Kind == KResult && fn.Instr != nil && fn.Instr.Op == ir.OpCopy && !fn.Instr.IR.View && len(fn.Instr.Args) == 1; i++ {
							fn = fn.Instr.Args[0]
						}
					}
					if fn != nil && fn.Kind == KFunc {
						// A function with nothing captured, held in a variable.
						in.StaticID = fn.FuncID
						in.Static = p.ByID[string(fn.FuncID)]
					} else if fn != nil && fn.Kind == KResult && fn.Instr != nil &&
						fn.Instr.Op == ir.OpMakeClosure && fn.Instr.IR != nil {
						mc := fn.Instr
						in.StaticID = mc.IR.Func
						in.Static = p.ByID[string(mc.IR.Func)]
						in.Bindings = mc.Args
					}
				}
				in.Candidates = in.Callee.Candidates
				for _, id := range in.Callee.Candidates {
					if f := p.ByID[string(id)]; f != nil {
						in.CandidateFns = append(in.CandidateFns, f)
					}
				}
			}
		}
	}
}

type valueKey struct{ block, instr, dst int }

type builder struct {
	prog *Program
	f    *ir.Func
	fn   *Func
	form *irssa.Form

	values map[valueKey]*Value
	alias  map[valueKey]irssa.Ref
	phis   map[[2]int]*Value // block, var
	zeros  map[ir.LocalID]*Value
	undef  *Value
}

func buildFunc(p *Program, f *ir.Func) (*Func, error) {
	f = ir.PruneConstBranches(f) // a branch that a constant decides has one side (ir/constbranch.go)
	form, err := irssa.Build(f)
	if err != nil {
		return nil, err
	}
	b := &builder{
		prog: p, f: f, form: form,
		fn: &Func{
			ID: string(f.ID), IR: slimFunc(f), Prog: p, Symbol: f.Symbol, Recv: f.Recv, Dep: f.Dep,
			Exported: f.Exported, Entry: f.Entry, Init: f.Init, Pos: f.Pos,
		},
		values: map[valueKey]*Value{},
		alias:  map[valueKey]irssa.Ref{},
		phis:   map[[2]int]*Value{},
		zeros:  map[ir.LocalID]*Value{},
	}
	b.fn.Blocks = make([]*Block, len(f.Blocks))
	for i := range f.Blocks {
		b.fn.Blocks[i] = &Block{Func: b.fn, Index: i}
	}
	for i, blk := range f.Blocks {
		sb := b.fn.Blocks[i]
		for _, e := range blk.Succs {
			sb.Succs = append(sb.Succs, b.fn.Blocks[e.To])
			sb.Edges = append(sb.Edges, e)
		}
		for _, pi := range form.Preds[i] {
			sb.Preds = append(sb.Preds, b.fn.Blocks[pi])
		}
		if id := form.Idom(i); id >= 0 {
			sb.Idom = b.fn.Blocks[id]
		}
	}
	b.defineValues()
	b.buildInstrs()
	markEscapes(b.fn)
	b.fn.ParamBranches = ir.ParamBranches(f)
	return b.fn, nil
}

// markEscapes sets Instr.Escapes of the make_closure instructions that capture values: whether
// the closure is used in a way other than a call right here (the call, a go statement, a defer:
// the callee position of a call of a function value). The decision is by the uses of the value
// in the function, not by what the call resolution found.
func markEscapes(fn *Func) {
	var mcs []*Instr
	for _, blk := range fn.Blocks {
		for _, in := range blk.Instrs {
			if in.Op == ir.OpMakeClosure && len(in.Args) > 0 && len(in.Dsts) == 1 {
				mcs = append(mcs, in)
			}
		}
	}
	if len(mcs) == 0 {
		return
	}
	uses := map[*Value][]*Instr{}
	for _, blk := range fn.Blocks {
		for _, in := range blk.Instrs {
			for _, a := range in.Args {
				if a != nil {
					uses[a] = append(uses[a], in)
				}
			}
		}
	}
	for _, mc := range mcs {
		mc.Escapes = escapes(mc.Dsts[0], uses)
	}
}

func escapes(v *Value, uses map[*Value][]*Instr) bool {
	seen := map[*Value]bool{}
	work := []*Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range uses[x] {
			switch {
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue &&
				len(u.Args) > 0 && u.Args[0] == x && !argAgain(u.Args[1:], x):
				// called right here
			case u.Op == OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && len(u.Args) == 1:
				work = append(work, u.Dsts...)
			default:
				return true
			}
		}
	}
	return false
}

func argAgain(args []*Value, x *Value) bool {
	for _, a := range args {
		if a == x {
			return true
		}
	}
	return false
}

func (b *builder) local(l ir.LocalID) (name string, t ir.TypeID, c ir.TypeClass) {
	loc := b.f.Locals[l]
	if loc.Class == ir.ClassStruct && channelEnds[string(loc.Type)] {
		return loc.Name, loc.Type, ir.ClassPointer
	}
	return loc.Name, loc.Type, loc.Class
}

// channelEnds are the types of the two ends of a Rust channel. An end is a handle to the queue that its other ends
// share, as an Arc is a handle: a copy of it (into a closure that is moved to a thread, a field, an argument) is the
// same queue. The extractor says "struct" for them, so a copy would not be followed; they are read as a pointer here, as
// it says of an Arc. The model says the same of the ends from the other side: `shared_fields` of channel() and `channel: true`
// of send and recv in internal/model/builtin/models/rust-misc.yaml; a new end type is added there and here.
var channelEnds = map[string]bool{
	"std::sync::mpsc::Sender":     true,
	"std::sync::mpsc::SyncSender": true,
	"std::sync::mpsc::Receiver":   true,
}

// defineValues makes the Values of everything an instruction defines, before
// any operand is resolved (an operand may be defined later in the block
// order).
func (b *builder) defineValues() {
	declared := 0
	for _, p := range b.f.Params {
		if !p.Captured {
			declared++
		}
	}
	b.fn.Params = make([]*Value, declared)
	b.fn.FreeVars = make([]*Value, len(b.f.Params)-declared)
	for bi, blk := range b.f.Blocks {
		for ii, in := range blk.Instrs {
			if b.form.IsPromotedAccess(in) {
				continue
			}
			for k, d := range in.Dsts {
				name, typ, cls := b.local(d)
				v := &Value{Name: name, Type: typ, Class: cls, Func: b.fn, Pos: in.Pos, Index: k}
				key := valueKey{bi, ii, k}
				switch {
				case in.Op == ir.OpConst:
					v.Kind, v.Const = KConst, in.Const
				case in.Op == ir.OpParam:
					v.Param = in.Index
					if in.Index < declared {
						v.Kind = KParam
						b.fn.Params[in.Index] = v
						if in.Const != nil {
							if b.fn.ParamDefaults == nil {
								b.fn.ParamDefaults = map[int]*ir.Const{}
							}
							b.fn.ParamDefaults[in.Index] = in.Const
						}
					} else {
						v.Kind = KFreeVar
						b.fn.FreeVars[in.Index-declared] = v
					}
				case in.Op == ir.OpMakeClosure && len(in.Args) == 0:
					v.Kind, v.FuncID, v.Func = KFunc, in.Func, nil
				case in.Op == ir.OpAddrOf && in.Global != "":
					b.values[key] = b.prog.Global(in.Global)
					continue
				case in.Op == ir.OpCopy && !in.View && b.form.Variables[d]:
					// The copy that lowers a φ: the φ takes the copied value.
					b.alias[key] = b.form.Operand(bi, ii, 0)
					continue
				default:
					v.Kind = KResult
				}
				b.values[key] = v
			}
		}
	}
	// The φ functions.
	for bi, phis := range b.form.Phis {
		for _, ph := range phis {
			v := &Value{Kind: KPhi, Func: b.fn}
			if b.f.Locals[ph.Var].Name != "" {
				v.Name = b.f.Locals[ph.Var].Name
			}
			if b.form.Promoted[ph.Var] {
				v.Type, v.Class = b.allocElem(ph.Var)
			} else {
				_, v.Type, v.Class = b.local(ph.Var)
			}
			b.phis[[2]int{bi, int(ph.Var)}] = v
		}
	}
}

// allocElem is the type of what a promoted variable holds.
func (b *builder) allocElem(l ir.LocalID) (ir.TypeID, ir.TypeClass) {
	d := b.form.AllocInstr(l)
	return d.Type, d.Class
}

func (b *builder) valueOf(r irssa.Ref) *Value {
	switch r.Kind {
	case irssa.RefInstr:
		key := valueKey{r.Block, r.Index, r.Dst}
		if a, ok := b.alias[key]; ok {
			return b.valueOf(a)
		}
		if v, ok := b.values[key]; ok {
			return v
		}
	case irssa.RefPhi:
		if v, ok := b.phis[[2]int{r.Block, int(r.Var)}]; ok {
			return v
		}
	case irssa.RefZero:
		if v, ok := b.zeros[r.Var]; ok {
			return v
		}
		typ, cls := b.allocElem(r.Var)
		v := &Value{Kind: KConst, Type: typ, Class: cls, Func: b.fn}
		b.zeros[r.Var] = v
		return v
	}
	if b.undef == nil {
		b.undef = &Value{Kind: KUndef, Func: b.fn}
	}
	return b.undef
}

func (b *builder) buildInstrs() {
	for bi, blk := range b.f.Blocks {
		sb := b.fn.Blocks[bi]
		add := func(in *Instr) {
			in.Block = sb
			in.Index = len(sb.Instrs)
			sb.Instrs = append(sb.Instrs, in)
			for _, d := range in.Dsts {
				if d.Instr == nil && (d.Kind == KResult || d.Kind == KPhi) {
					d.Instr = in
				}
			}
		}
		// φ functions first, in a stable order.
		for _, ph := range b.form.Phis[bi] {
			v := b.phis[[2]int{bi, int(ph.Var)}]
			in := &Instr{Op: OpPhi, Dsts: []*Value{v}, IRBlock: bi, IRIndex: -1}
			v.Instr = in
			for _, a := range ph.Args {
				in.Args = append(in.Args, b.valueOf(a))
			}
			add(in)
		}
		for ii := range blk.Instrs {
			irin := &blk.Instrs[ii]
			if b.form.IsPromotedAccess(*irin) {
				continue
			}
			switch irin.Op {
			case ir.OpConst, ir.OpParam:
				continue
			case ir.OpMakeClosure:
				if len(irin.Args) == 0 {
					continue
				}
			case ir.OpAddrOf:
				if irin.Global != "" {
					continue
				}
			case ir.OpCopy:
				if !irin.View && len(irin.Dsts) == 1 && b.form.Variables[irin.Dsts[0]] {
					continue
				}
			}
			in := &Instr{Op: irin.Op, IR: b.prog.infoOf(irin), IRBlock: bi, IRIndex: ii, Pos: irin.Pos, AddrPos: irin.AddrPos, Callee: irin.Callee, ArgNames: irin.ArgNames, HeldArg: irin.HeldArg, Elems: irin.Elems}
			for k := range irin.Dsts {
				in.Dsts = append(in.Dsts, b.values[valueKey{bi, ii, k}])
			}
			for k := range irin.Args {
				in.Args = append(in.Args, b.valueOf(b.form.Operand(bi, ii, k)))
			}
			if irin.Op == ir.OpCall && irin.Callee != nil && irin.Callee.RecvBox && len(in.Args) > 0 {
				// the receiver is the address of a box, and the closure takes the address of its environment: the box is
				// what the address holds
				box := &Value{Kind: KResult, Class: ir.ClassPointer, Func: b.fn, Pos: irin.Pos}
				add(&Instr{Op: ir.OpLoad, IR: b.prog.infoOf(&ir.Instr{Op: ir.OpLoad}), IRBlock: bi, IRIndex: -1, Pos: irin.Pos, Dsts: []*Value{box}, Args: []*Value{in.Args[0]}})
				in.Args[0] = box
			}
			add(in)
		}
		t := blk.Term
		sb.Suspends = t.Suspends
		term := &Instr{IRBlock: bi, IRIndex: len(blk.Instrs), Pos: t.Pos}
		switch t.Kind {
		case ir.TermJump:
			term.Op = OpJump
		case ir.TermBranch:
			term.Op = OpBranch
			term.Pos = t.CondPos
		case ir.TermReturn:
			term.Op = OpReturn
		case ir.TermThrow:
			term.Op = OpThrow
		default:
			term.Op = OpUnreachable
		}
		n := 0
		switch t.Kind {
		case ir.TermBranch:
			n = 1
		case ir.TermReturn, ir.TermThrow:
			n = len(t.Values)
		}
		for k := 0; k < n; k++ {
			term.Args = append(term.Args, b.valueOf(b.form.Operand(bi, len(blk.Instrs), k)))
		}
		add(term)
	}
}

// resolveValueCalls takes, for the calls of function values that nothing else
// resolved, the functions that internal/valuecalls found: those that flow to the
// value through copies, φ functions and the parameters of the function (the
// arguments its callers pass). The functions that have no body are candidates
// too (a rule may name them), but there is no summary to apply for them.
func (p *Program) resolveValueCalls() {
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee.Kind != ir.CalleeValue || in.Static != nil || len(in.Callee.ValueCands) == 0 {
					continue
				}
				// The extractor's call graph gave the candidates (by the type of the value): they are kept, and the closures
				// that this function made are bound to what they captured.
				listed := len(in.Callee.Candidates) > 0
				for _, c := range in.Callee.ValueCands {
					f := p.ByID[string(c.ID)]
					if !listed {
						in.Candidates = append(in.Candidates, c.ID)
						if f != nil {
							in.CandidateFns = append(in.CandidateFns, f)
						}
					}
					if f == nil {
						continue
					}
					if c.Bind != nil {
						if mc := fn.instrAt(c.Bind.Block, c.Bind.Instr); mc != nil && len(mc.Args) > 0 {
							if in.CandidateBindings == nil {
								in.CandidateBindings = map[*Func][]*Value{}
							}
							in.CandidateBindings[f] = mc.Args
						}
					}
				}
			}
		}
	}
}

// instrAt is the instruction that came from the instruction of the IR.
func (f *Func) instrAt(block, instr int) *Instr {
	if block < 0 || block >= len(f.Blocks) {
		return nil
	}
	for _, in := range f.Blocks[block].Instrs {
		if in.IRIndex == instr {
			return in
		}
	}
	return nil
}

// ExactFuncs are the functions a value is, when the function it is in
// decides it: a function, or a closure made there, perhaps copied or chosen by
// a φ. ok is false if it may be anything else too (a parameter, a result of a
// call, something read from memory): the callers cannot tell.
func ExactFuncs(v *Value) (ids map[string]bool, ok bool) {
	cs, ok := ExactClosures(v)
	if !ok {
		return nil, false
	}
	ids = map[string]bool{}
	for _, c := range cs {
		if c.Env != nil {
			return nil, false // a closure of Rust: not what ExactFuncs has told (its callers do not bind an environment)
		}
		ids[c.ID] = true
	}
	return ids, true
}

// Closure is a function a value is: Make is the instruction that made it, which has the values it
// captured (its Args: the bindings), or nil for a function that is not a closure. A closure of Rust
// is the alloc of its environment: Env is that value, which the closure takes as its first parameter,
// and the values it captured are its fields.
type Closure struct {
	ID   string
	Make *Instr
	Env  *Value
}

// ExactClosures is ExactFuncs with the closures' make instructions, so that a caller can bind
// the values they captured. The order is the order they were found in, without repeats.
func ExactClosures(v *Value) (out []Closure, ok bool) {
	return exactClosures(v, false)
}

// ExactBoxedClosures is ExactClosures that also sees a function through the conversions to an interface (a function
// given as `any`): for a place that is told to call what it is given, as a row of calls of a model is.
func ExactBoxedClosures(v *Value) (out []Closure, ok bool) {
	return exactClosures(v, true)
}

// Unboxed is the value that v was made an interface from, or v itself when it is not such a conversion.
func Unboxed(v *Value) *Value {
	for i := 0; i < 8; i++ {
		inner := boxedOperand(v)
		if inner == nil {
			break
		}
		v = inner
	}
	return v
}

// boxedOperand is the operand of the conversion to an interface that made v, or nil. A conversion between two
// interfaces is a "change_interface", or a plain "convert" when their underlying types are the same (a named empty
// interface to any), so it is told by the classes.
func boxedOperand(v *Value) *Value {
	if v == nil || v.Kind != KResult || v.Instr == nil || v.Instr.IR == nil || v.Instr.Op != ir.OpConvert || len(v.Instr.Args) != 1 {
		return nil
	}
	between := v.Class == ir.ClassInterface && v.Instr.Args[0].Class == ir.ClassInterface
	if v.Instr.IR.Operator != "make_interface" && !between {
		return nil
	}
	return v.Instr.Args[0]
}

func exactClosures(v *Value, boxed bool) (out []Closure, ok bool) {
	seen := map[*Value]bool{}
	have := map[Closure]bool{}
	add := func(c Closure) {
		if !have[c] {
			have[c] = true
			out = append(out, c)
		}
	}
	var walk func(v *Value, depth int) bool
	walk = func(v *Value, depth int) bool {
		if v == nil || depth > 8 {
			return false
		}
		if seen[v] {
			return true
		}
		seen[v] = true
		switch v.Kind {
		case KFunc:
			add(Closure{ID: string(v.FuncID)})
			return true
		case KPhi:
			if v.Instr == nil {
				return false
			}
			for _, a := range v.Instr.Args {
				if !walk(a, depth+1) {
					return false
				}
			}
			return true
		case KResult:
			in := v.Instr
			if in == nil || in.IR == nil {
				return false
			}
			switch in.Op {
			case ir.OpMakeClosure:
				add(Closure{ID: string(in.IR.Func), Make: in})
				return true
			case ir.OpAlloc:
				if inner, ok := transparentCallable(v); ok {
					return walk(inner, depth+1)
				}
				if v.Func != nil && v.Func.Prog != nil && len(in.Dsts) == 1 {
					if f := v.Func.Prog.EnvClosures[in]; f != nil {
						add(Closure{ID: f.ID, Env: in.Dsts[0]})
						return true
					}
				}
			case ir.OpCopy:
				if !in.IR.View && len(in.Args) == 1 {
					return walk(in.Args[0], depth+1)
				}
			case ir.OpConvert:
				if inner := boxedOperand(v); boxed && inner != nil {
					return walk(inner, depth+1)
				}
				// a function of another function type (valuecalls does the same)
				if len(in.Args) == 1 && len(in.Dsts) == 1 && in.Dsts[0].Class == ir.ClassFunc && in.Args[0].Class == ir.ClassFunc {
					return walk(in.Args[0], depth+1)
				}
			}
		}
		return false
	}
	if !walk(v, 0) {
		return nil, false
	}
	return out, true
}

// transparentCallable is the function value that a wrapper hands to the call of itself: a value of one of the types of the
// standard library that only hold a function in field 0 and run it when they are called (`AssertUnwindSafe(|| ..)` given to
// `catch_unwind`). The wrapper is made right there, so the one store of field 0 in its function says what it holds; with
// another store, or none, it is not told.
func transparentCallable(v *Value) (*Value, bool) {
	if v.Type != "std::panic::AssertUnwindSafe" || v.Func == nil {
		return nil, false
	}
	var held *Value
	for _, b := range v.Func.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || in.IR == nil || len(in.Args) != 2 || in.Args[0] != v {
				continue
			}
			if in.IR.Field != "0" || held != nil {
				return nil, false
			}
			held = in.Args[1]
		}
	}
	return held, held != nil
}

// slimFunc is the function without its blocks and locals.
func slimFunc(f *ir.Func) *ir.Func {
	c := *f
	c.Blocks = nil
	c.Locals = nil
	return &c
}

// infoKey is what InstrInfo says, as a key that can be compared (the path as a string).
type infoKey struct {
	operator, field, global, path, env, reason string
	fn                                         ir.FuncID
	view, folded, keyed, charRead, goStmt      bool
	deferStmt, generated, await, notNil        bool
	elem, uncalled                             int
}

// infoOf is the InstrInfo of an instruction. Most instructions say the same (a call says nothing, a field
// load says its field), so the equal ones are one value: the analysis only reads it (nothing writes a field
// of Instr.IR or an element of its Path), and the live heap of a large program is smaller by the copies.
// The table is the one of a build; it is dropped when the build ends.
func (p *Program) infoOf(in *ir.Instr) *InstrInfo {
	k := infoKey{operator: in.Operator, field: in.Field, global: in.Global, reason: in.Reason, fn: in.Func,
		view: in.View, folded: in.Folded, keyed: in.Keyed, charRead: in.CharRead, goStmt: in.Go, deferStmt: in.Defer, await: in.Await, uncalled: in.Uncalled}
	if in.Op == ir.OpIndexLoad || in.Op == ir.OpIndexStore || in.Op == ir.OpAlloc || (in.Op == ir.OpCopy && in.View) || in.Op == ir.OpCall {
		k.elem = in.Index
	}
	if in.Op == ir.OpAlloc && strings.HasPrefix(string(in.Type), "{closure@") {
		k.env = string(in.Type)
	}
	k.generated = in.Op == ir.OpAlloc && in.Type == "generated"
	k.notNil = in.Op == ir.OpGlobalLoad && in.Const != nil
	if len(in.Path) > 0 {
		var sb strings.Builder
		for _, st := range in.Path {
			sb.WriteString(string(st.Kind))
			sb.WriteByte(0)
			sb.WriteString(st.Field)
			sb.WriteByte(1)
		}
		k.path = sb.String()
	}
	if info, ok := p.infos[k]; ok {
		return info
	}
	info := &InstrInfo{Operator: in.Operator, Field: in.Field, Global: in.Global, Path: in.Path, Func: in.Func,
		View: in.View, Folded: in.Folded, Keyed: in.Keyed, CharRead: in.CharRead, Elem: k.elem, Go: in.Go, Defer: in.Defer, Await: in.Await, Reason: in.Reason, Env: k.env, Generated: k.generated, Uncalled: in.Uncalled, NotNil: k.notNil}
	if p.infos == nil {
		p.infos = map[infoKey]*InstrInfo{}
	}
	p.infos[k] = info
	return info
}

// SetCellCandidates gives a call of a function value that had no candidate the functions that the taint analysis read
// from the cell of the called value (internal/taint). It is for the graph that is written after the
// analysis; the analysis does not read it again. The candidates are not bound to a closure (Bind is nil) and none is
// chosen by a parameter (Param -1).
func (p *Program) SetCellCandidates(in *Instr, ids []string) {
	c := in.Callee
	if c == nil || c.Kind != ir.CalleeValue || len(in.Candidates) > 0 || len(c.ValueCands) > 0 {
		return
	}
	for _, id := range ids {
		vc := ir.ValueCand{ID: ir.FuncID(id), Symbol: id, Param: -1, Recv: strings.HasPrefix(id, "(")}
		if f := p.ByID[id]; f != nil {
			vc.Symbol, vc.Recv = f.Symbol, f.Recv
			in.CandidateFns = append(in.CandidateFns, f)
		}
		c.ValueCands = append(c.ValueCands, vc)
		in.Candidates = append(in.Candidates, vc.ID)
	}
}

// SetCallMoreCallees says that the call may reach functions that its candidates do not name: the graph shows it with a
// line of "implicit_callee_unknown" on the call. For a call of a function value that the taint analysis followed to functions
// that are not candidates of the call (internal/taint, FuncSpecOnlyCalls).
// found are the functions the analysis followed it to (sorted; empty when it is not known), kept so that the line names them.
func (p *Program) SetCallMoreCallees(in *Instr, found []string) {
	if in.Callee != nil && in.Callee.Kind == ir.CalleeValue {
		in.Callee.ImplicitUnknown = true
		in.FoundCallees = in.FoundCallees[:0]
		for _, id := range found {
			in.FoundCallees = append(in.FoundCallees, ir.FuncID(id))
		}
	}
}
