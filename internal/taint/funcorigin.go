package taint

// Where a function value of Go comes from, when that can be followed to the end, so that a call of it is narrowed to
// the functions it can be.
//
// The origin of a value is the set of the functions it may be, each with the origins of what the closure captured. It is
// read from the instructions alone: a function, a closure, a copy, a φ, a variable of a function that is only stored to
// and loaded (also by the closures that capture it, when they only load it), a parameter whose origin the analysis was
// given, and what a function of the program returns. Anything else (a field, an element, a global variable, a channel,
// a function of a dependency, an interface) is unknown, and an unknown origin narrows nothing. The set holds every
// function the value may be, so what is left out of it cannot be called.

import (
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

const (
	maxOriginAlts  = 64
	maxOriginKey   = 4096
	maxOriginSteps = 2000
)

// originSet is the functions a value may be. A nil *originSet is "unknown".
type originSet struct {
	alts []originAlt
	key  string
}

// originAlt is one function, with the origin of each value it captured (nil: unknown).
type originAlt struct {
	id  string
	env []*originSet
	key string
}

func newOriginAlt(id string, env []*originSet) originAlt {
	var b strings.Builder
	b.WriteString(id)
	if len(env) > 0 {
		b.WriteByte('(')
		for _, e := range env {
			if e == nil {
				b.WriteByte('?')
			} else {
				b.WriteString(e.key)
			}
			b.WriteByte(',')
		}
		b.WriteByte(')')
	}
	return originAlt{id: id, env: env, key: b.String()}
}

// newOriginSet is the set of the alternatives, or nil when it is too large to be kept.
func newOriginSet(alts []originAlt) *originSet {
	sort.Slice(alts, func(i, j int) bool { return alts[i].key < alts[j].key })
	out := alts[:0]
	size := 2
	for _, a := range alts {
		if len(out) > 0 && out[len(out)-1].key == a.key {
			continue
		}
		out = append(out, a)
		size += len(a.key) + 1
	}
	if len(out) > maxOriginAlts || size > maxOriginKey {
		return nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for _, a := range out {
		b.WriteString(a.key)
		b.WriteByte('|')
	}
	b.WriteByte('}')
	return &originSet{alts: out, key: b.String()}
}

// envOf is what the closures of the function id in the set captured: nil when the set does not have the function, and in
// each place the union of the alternatives (unknown if one of them is).
func (o *originSet) envOf(id string) []*originSet {
	var env []*originSet
	first := true
	for _, a := range o.alts {
		if a.id != id {
			continue
		}
		if first {
			env, first = append([]*originSet(nil), a.env...), false
			continue
		}
		for i := range env {
			if env[i] == nil || i >= len(a.env) || a.env[i] == nil {
				env[i] = nil
				continue
			}
			env[i] = newOriginSet(append(append([]originAlt(nil), env[i].alts...), a.env[i].alts...))
		}
	}
	return env
}

// A walk that meets again a value it is on the way of has not the whole set of that value yet. Where the way back is only
// copies, φs, variables and returns, the value's set is what the other ways give, so meeting it adds nothing. Where the way
// back goes into something that is made of the set (what a closure captures, an argument of a call, the function that is
// called), the part that is missing would be kept as if it were all: that is unknown. level counts those places.

// originWalk follows the values of one function. env are the origins the analysis was given for the parameters and,
// after them, for what the captured variables hold.
type originWalk struct {
	eng   *Engine
	env   map[int]*originSet
	on    map[*sg.Value]int // the level each value on the way was met at
	calls map[string]int    // the same for one result of a function with what it is given
	level int
	steps *int
}

func (s *state) originWalk() *originWalk {
	var env map[int]*originSet
	if s.spec != nil {
		env = s.spec.origins
	}
	steps := 0
	return &originWalk{eng: s.eng, env: env, on: map[*sg.Value]int{}, calls: map[string]int{}, steps: &steps}
}

func (s *state) originsOn() bool {
	return !s.fn.Dep && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangGo
}

// of is the functions the value v may be.
func (w *originWalk) of(v *sg.Value) *originSet {
	alts, ok := w.walk(v)
	if !ok {
		return nil
	}
	return newOriginSet(alts)
}

// part is of for a value that something is made of (see originWalk).
func (w *originWalk) part(v *sg.Value) *originSet {
	w.level++
	defer func() { w.level-- }()
	return w.of(v)
}

// captured is what a closure that captures v reads: the content of the variable when v is the variable.
func (w *originWalk) captured(v *sg.Value) *originSet {
	switch {
	case v == nil:
		return nil
	case v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpAlloc:
		alts, ok := w.cell(v)
		if !ok {
			return nil
		}
		return newOriginSet(alts)
	case v.Kind == sg.KFreeVar:
		return w.env[v.Param]
	}
	return w.of(v)
}

// walk returns false when the origin is unknown.
func (w *originWalk) walk(v *sg.Value) ([]originAlt, bool) {
	if v == nil {
		return nil, false
	}
	*w.steps++
	if *w.steps > maxOriginSteps {
		return nil, false
	}
	switch v.Kind {
	case sg.KConst:
		return nil, v.Const == nil // the nil function: a call of it calls nothing
	case sg.KFunc:
		if v.Fn == nil || v.Fn.Dep {
			return nil, false
		}
		return []originAlt{newOriginAlt(string(v.FuncID), nil)}, true
	case sg.KParam, sg.KFreeVar:
		if o := w.env[v.Param]; o != nil {
			return o.alts, true
		}
		return nil, false
	}
	in := v.Instr
	if in == nil {
		return nil, false
	}
	if level, ok := w.on[v]; ok {
		return nil, level == w.level
	}
	w.on[v] = w.level
	defer delete(w.on, v)
	if v.Kind == sg.KPhi {
		return w.union(in.Args)
	}
	if v.Kind != sg.KResult {
		return nil, false
	}
	switch in.Op {
	case ir.OpMakeClosure:
		if in.IR == nil {
			return nil, false
		}
		f := w.eng.prog.ByID[string(in.IR.Func)]
		if f == nil || f.Dep {
			return nil, false
		}
		env := make([]*originSet, len(in.Args))
		w.level++
		for i, a := range in.Args {
			env[i] = w.captured(a)
		}
		w.level--
		return []originAlt{newOriginAlt(f.ID, env)}, true
	case ir.OpCopy, ir.OpConvert:
		if len(in.Args) == 1 && in.Args[0] != nil && v.Class == ir.ClassFunc && in.Args[0].Class == ir.ClassFunc {
			return w.walk(in.Args[0])
		}
	case ir.OpLoad:
		if len(in.Args) != 1 || in.Args[0] == nil {
			return nil, false
		}
		a := in.Args[0]
		if a.Kind == sg.KFreeVar {
			if o := w.env[a.Param]; o != nil {
				return o.alts, true
			}
			return nil, false
		}
		if a.Kind == sg.KResult && a.Instr != nil && a.Instr.Op == ir.OpAlloc {
			return w.cell(a)
		}
	case ir.OpCall:
		return w.returned(in, v.Index)
	}
	return nil, false
}

func (w *originWalk) union(vs []*sg.Value) ([]originAlt, bool) {
	var out []originAlt
	for _, a := range vs {
		if a != nil && a.Kind == sg.KUndef {
			continue
		}
		alts, ok := w.walk(a)
		if !ok {
			return nil, false
		}
		out = append(out, alts...)
		if len(out) > 4*maxOriginAlts {
			return nil, false
		}
	}
	return out, true
}

// cell is what the variable made by the alloc may hold: what is stored to it, when nothing else is done with it than
// stores, loads and captures by closures that only load it.
func (w *originWalk) cell(alloc *sg.Value) ([]originAlt, bool) {
	fn := alloc.Func
	if fn == nil {
		return nil, false
	}
	if level, ok := w.on[alloc]; ok {
		return nil, level == w.level
	}
	w.on[alloc] = w.level
	defer delete(w.on, alloc)
	var stored []*sg.Value
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for k, a := range in.Args {
				if a != alloc {
					continue
				}
				switch {
				case in.Op == ir.OpStore && k == 0:
					stored = append(stored, in.Args[1])
				case in.Op == ir.OpLoad && k == 0:
				case in.Op == ir.OpMakeClosure && in.IR != nil:
					f := w.eng.prog.ByID[string(in.IR.Func)]
					if f == nil || k >= len(f.FreeVars) || f.FreeVars[k] == nil || !onlyLoaded(f, f.FreeVars[k]) {
						return nil, false
					}
				default:
					return nil, false
				}
			}
		}
	}
	return w.union(stored)
}

// returned is what the result i of the call may be: what the functions that are called return, with the origins that the
// call gives them.
func (w *originWalk) returned(in *sg.Instr, i int) ([]originAlt, bool) {
	if in.Callee == nil {
		return nil, false
	}
	switch in.Callee.Kind {
	case ir.CalleeStatic:
		if in.Static == nil {
			return nil, false
		}
		var env []*originSet
		w.level++
		for _, b := range in.Bindings {
			env = append(env, w.captured(b))
		}
		w.level--
		return w.returnsOf(in.Static, in.Args, env, i)
	case ir.CalleeValue:
		if len(in.Args) == 0 {
			return nil, false
		}
		w.level++
		called, ok := w.walk(in.Args[0])
		w.level--
		if !ok {
			return nil, false
		}
		var out []originAlt
		for _, c := range called {
			f := w.eng.prog.ByID[c.id]
			if f == nil {
				return nil, false
			}
			alts, ok := w.returnsOf(f, in.Args[1:], c.env, i)
			if !ok {
				return nil, false
			}
			out = append(out, alts...)
		}
		return out, true
	}
	return nil, false
}

func (w *originWalk) returnsOf(f *sg.Func, args []*sg.Value, captured []*originSet, i int) ([]originAlt, bool) {
	if f.Dep || len(f.Blocks) == 0 || len(args) != len(f.Params) {
		return nil, false
	}
	env := map[int]*originSet{}
	var key strings.Builder
	key.WriteString(f.ID)
	add := func(k int, o *originSet) {
		key.WriteByte(',')
		if o != nil {
			env[k] = o
			key.WriteString(o.key)
		}
	}
	for k, a := range args {
		if f.Params[k] != nil && f.Params[k].Class == ir.ClassFunc {
			add(k, w.part(a))
		} else {
			add(k, nil)
		}
	}
	for k := range f.FreeVars {
		var o *originSet
		if k < len(captured) {
			o = captured[k]
		}
		add(len(f.Params)+k, o)
	}
	// Which result is asked for is part of the question: a function may return the results of its own call in another order.
	key.WriteByte('#')
	key.WriteString(strconv.Itoa(i))
	if level, ok := w.calls[key.String()]; ok {
		return nil, level == w.level
	}
	w.calls[key.String()] = w.level
	defer delete(w.calls, key.String())
	inner := &originWalk{eng: w.eng, env: env, on: map[*sg.Value]int{}, calls: w.calls, level: w.level, steps: w.steps}
	var out []originAlt
	for _, b := range f.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpReturn {
			continue
		}
		if i >= len(t.Args) {
			return nil, false
		}
		alts, ok := inner.walk(t.Args[i])
		if !ok {
			return nil, false
		}
		out = append(out, alts...)
	}
	return out, true
}

// originSeeds are the origins that the call gives the parameters and captured variables of fn that decide what fn calls.
// called is what the closure that is called captured (nil when it is not known); bindings are in argv after the arguments.
func (s *state) originSeeds(fn *sg.Func, argv []*sg.Value, called []*originSet) map[int]*originSet {
	if !s.originsOn() || fn.Dep {
		return nil
	}
	var w *originWalk
	var out map[int]*originSet
	for i := 0; i < len(fn.Params)+len(fn.FreeVars) && i < len(argv); i++ {
		if !s.eng.decidesCalls(fn, i) {
			continue
		}
		if w == nil {
			w = s.originWalk()
		}
		var o *originSet
		switch k := i - len(fn.Params); {
		case k < 0:
			o = w.of(argv[i])
		case called != nil:
			if k < len(called) {
				o = called[k]
			}
		default:
			o = w.captured(argv[i])
		}
		if o == nil || len(o.alts) == 0 {
			continue
		}
		if out == nil {
			out = map[int]*originSet{}
		}
		out[i] = o
	}
	return out
}

type originSlot struct {
	fn *sg.Func
	i  int
}

// originMemo keeps what decidesCalls found.
type originMemo struct{ m sync.Map }

// decidesCalls says whether what the parameter or captured variable i of fn holds can reach a call that fn makes: it is
// called, or passed to a function where it can.
func (e *Engine) decidesCalls(fn *sg.Func, i int) bool {
	k := originSlot{fn, i}
	if v, ok := e.originUse.m.Load(k); ok {
		return v.(bool)
	}
	got := e.slotCalled(fn, i, map[originSlot]bool{})
	e.originUse.m.Store(k, got)
	return got
}

func (e *Engine) slotCalled(fn *sg.Func, i int, on map[originSlot]bool) bool {
	k := originSlot{fn, i}
	if on[k] {
		return false
	}
	on[k] = true
	var start *sg.Value
	if i < len(fn.Params) {
		start = fn.Params[i]
	} else if j := i - len(fn.Params); j < len(fn.FreeVars) {
		start = fn.FreeVars[j]
	}
	if start == nil {
		return false
	}
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{start}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for pos, a := range in.Args {
					if a != x {
						continue
					}
					switch {
					case in.Op == ir.OpCall && in.Callee != nil:
						switch {
						case in.Callee.Kind == ir.CalleeStatic && in.Static != nil:
							if !in.Static.Dep && e.slotCalled(in.Static, pos, on) {
								return true
							}
						default:
							return true
						}
					case in.Op == ir.OpStore && pos == 1:
						work = append(work, in.Args[0])
					case in.Op == ir.OpMakeClosure && in.IR != nil:
						f := e.prog.ByID[string(in.IR.Func)]
						if f != nil && usedByCall(fn, in.Dsts) && e.slotCalled(f, len(f.Params)+pos, on) {
							return true
						}
					case in.Op == ir.OpLoad || in.Op == ir.OpCopy || in.Op == ir.OpConvert || in.Op == sg.OpPhi:
						work = append(work, in.Dsts...)
					}
				}
			}
		}
	}
	return false
}

// usedByCall says whether one of the values is an operand of a call of fn, also through copies.
func usedByCall(fn *sg.Func, vals []*sg.Value) bool {
	seen := map[*sg.Value]bool{}
	work := append([]*sg.Value(nil), vals...)
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for _, a := range in.Args {
					if a != x {
						continue
					}
					switch in.Op {
					case ir.OpCall:
						return true
					case ir.OpStore:
						work = append(work, in.Args[0])
					case ir.OpLoad, ir.OpCopy, ir.OpConvert, sg.OpPhi:
						work = append(work, in.Dsts...)
					}
				}
			}
		}
	}
	return false
}
