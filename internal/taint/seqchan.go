package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A channel that is made in one function and given to others (a `go` statement, a call, a closure that captures it) has its
// sends in several functions. To tell whether the order of the sends can matter (seqdrop.go), the sends are counted across
// the functions, by the shape of the instructions alone (no fixed point, no order of the iteration: the same in every run).
//
// chanSendSets follows a channel from the place it is made: through the arguments of static calls (also `go` and `defer`) of
// a function with a body, and through the values that a closure made right there captured, where the closure is called once,
// in the same function. Each function is entered once for a channel, and the call that enters it is not in a loop, so a send
// that is found is run once for the channel at most, unless it is itself in a loop (that is left to the caller to see: it is
// recorded, and the walk goes on). What the walk cannot follow ends it with "not decided" (the caller keeps the note):
// a store, a return, a use by an interface or a function value, a call without a body, a function entered twice (a
// recursion, two calls), too many steps.
//
// A variable that holds a channel and is captured by a closure is a cell (an alloc of type *chan): the channel is stored
// into it, the closure gets the cell, and loads it. The cell is followed like the channel, and it may be the root of a hop.
//
// The root of the hop of a note is the value as the function of the hop has it: the channel made there, or a parameter or a
// captured value of it. For these, the channels that can be there are found backwards, through every static call of the
// function; one that is called some other way (exported, an entry, held as a value, a candidate of a dynamic call) is not
// decided, for a channel that is not seen from here may come in.

const (
	maxChanSteps   = 256 // the functions entered and the call sites looked at, for one channel
	maxChanCallers = 16  // the static calls of a function that the search of the origins looks at
)

// chanIndex is what the program says of who calls whom (made once, from the instructions).
type chanIndex struct {
	calls  map[*sg.Func][]*sg.Instr // the calls of a static callee (a closure made right there is included)
	refd   map[*sg.Func]bool        // a function that is used in a way other than a static call: as a value or as a candidate
	makers map[*sg.Func][]*sg.Instr // the make_closure that makes each closure
	prog   *sg.Program
}

func (e *Engine) chanIdx() *chanIndex {
	e.chanOnce.Do(func() {
		ix := &chanIndex{prog: e.prog, calls: map[*sg.Func][]*sg.Instr{}, refd: map[*sg.Func]bool{}, makers: map[*sg.Func][]*sg.Instr{}}
		p := e.prog
		for _, fn := range p.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					for _, a := range in.Args {
						if r := a.FuncRef(); r != nil {
							ix.refd[p.ByID[string(r.FuncID)]] = true
						}
					}
					for _, c := range in.CandidateFns {
						ix.refd[c] = true
					}
					if in.Callee != nil {
						for _, vc := range in.Callee.ValueCands {
							ix.refd[p.ByID[string(vc.ID)]] = true
						}
						for _, id := range in.Callee.Candidates {
							ix.refd[p.ByID[string(id)]] = true
						}
					}
					switch {
					case in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "":
						if c := p.ByID[string(in.IR.Func)]; c != nil {
							ix.makers[c] = append(ix.makers[c], in)
						}
					case in.Op == ir.OpCall && in.Static != nil && in.Callee != nil:
						if in.Callee.Kind == ir.CalleeStatic || (in.Callee.Kind == ir.CalleeValue && in.Bindings != nil) {
							ix.calls[in.Static] = append(ix.calls[in.Static], in)
						} else {
							ix.refd[in.Static] = true
						}
					}
				}
			}
		}
		e.chanIx = ix
	})
	return e.chanIx
}

// chanSendSets returns, for each channel that can be at the root (a value of a function: the channel made there, or a
// parameter or a captured value of it), the instructions that send to it, over the functions it is given to. ok is false
// when that cannot be said (see above). A send that is in a loop is in the set (the caller counts and looks at the loops).
func (e *Engine) chanSendSets(root *sg.Value) (sets [][]*sg.Instr, ok bool) {
	if e.prog.HasExceptions || e.prog.HasEnv || root == nil {
		return nil, false
	}
	ix := e.chanIdx()
	budget := maxChanSteps
	origins, ok := ix.origins(root, map[*sg.Value]bool{}, &budget)
	if !ok {
		return nil, false
	}
	for _, o := range origins {
		w := chanWalk{prog: e.prog, ix: ix, seen: map[*sg.Func]bool{}, left: maxChanSteps}
		if !w.enter(o.Instr.Block.Func, []*sg.Value{o}) {
			return nil, false
		}
		sets = append(sets, w.sends)
	}
	return sets, len(sets) > 0
}

func isChanType(v *sg.Value) bool { return strings.HasPrefix(string(v.Type), "chan ") }

// isCellType is a variable that holds a channel (the address of one).
func isCellType(v *sg.Value) bool { return strings.HasPrefix(string(v.Type), "*chan ") }

// origins are the channels made by `make` that the value can be.
func (ix *chanIndex) origins(v *sg.Value, visiting map[*sg.Value]bool, budget *int) ([]*sg.Value, bool) {
	if *budget--; *budget < 0 || visiting[v] || !(isChanType(v) || isCellType(v)) {
		return nil, false
	}
	visiting[v] = true
	defer delete(visiting, v)
	switch v.Kind {
	case sg.KResult:
		if v.Instr != nil && v.Instr.Op == ir.OpLoad && len(v.Instr.Args) == 1 && isCellType(v.Instr.Args[0]) {
			// read from a variable: what the variable holds
			return ix.origins(v.Instr.Args[0], visiting, budget)
		}
		if v.Instr == nil || v.Instr.Op != ir.OpAlloc || v.Instr.Block == nil || v.Instr.Block.Func == nil {
			return nil, false
		}
		if isChanType(v) {
			return []*sg.Value{v}, true
		}
		return ix.cellOrigins(v, visiting, budget)
	case sg.KParam:
		fn := v.Func
		if !isChanType(v) || fn == nil || fn.Exported || fn.Entry || ix.refd[fn] || len(ix.calls[fn]) == 0 || len(ix.calls[fn]) > maxChanCallers {
			return nil, false
		}
		var out []*sg.Value
		for _, c := range ix.calls[fn] {
			k := v.Param
			if c.Callee.Kind == ir.CalleeValue {
				k++ // the closure is the first argument
			}
			if k < 0 || k >= len(c.Args) {
				return nil, false
			}
			os, ok := ix.origins(c.Args[k], visiting, budget)
			if !ok {
				return nil, false
			}
			out = append(out, os...)
		}
		return out, true
	case sg.KFreeVar:
		fn := v.Func
		if fn == nil || len(ix.makers[fn]) != 1 {
			return nil, false
		}
		mk := ix.makers[fn][0]
		j := v.Param - len(fn.Params)
		if j < 0 || j >= len(mk.Args) || len(mk.Args) != len(fn.FreeVars) {
			return nil, false
		}
		return ix.origins(mk.Args[j], visiting, budget)
	}
	return nil, false
}

// cellOrigins are the channels that are stored into the variable (the alloc of the cell): every use of it is a load, a store
// or a capture by a closure that only loads it, so that what it holds is what is stored here.
func (ix *chanIndex) cellOrigins(cell *sg.Value, visiting map[*sg.Value]bool, budget *int) ([]*sg.Value, bool) {
	fn := cell.Instr.Block.Func
	var out []*sg.Value
	for _, b := range fn.Blocks {
		for _, u := range b.Instrs {
			if !hasValue(u.Args, cell) {
				continue
			}
			switch u.Op {
			case ir.OpLoad:
				if u.Args[0] != cell {
					return nil, false
				}
			case ir.OpStore:
				if u.Args[0] != cell || u.Args[1] == cell {
					return nil, false
				}
				os, ok := ix.origins(u.Args[1], visiting, budget)
				if !ok {
					return nil, false
				}
				out = append(out, os...)
			case ir.OpMakeClosure:
				if u.IR == nil {
					return nil, false
				}
				c := ix.prog.ByID[string(u.IR.Func)]
				if c == nil || len(u.Args) != len(c.FreeVars) {
					return nil, false
				}
				for j, a := range u.Args {
					if a == cell && !onlyLoaded(c, c.FreeVars[j]) {
						return nil, false
					}
				}
			default:
				return nil, false
			}
		}
	}
	return out, len(out) > 0
}

// chanWalk follows one channel from where it is made.
type chanWalk struct {
	prog  *sg.Program
	ix    *chanIndex
	seen  map[*sg.Func]bool
	sends []*sg.Instr
	left  int
}

// enter follows the values vals of fn (the channel, or the cell that holds it, or what they were given as) through the uses
// in fn; false: not decided. A function is entered once.
func (w *chanWalk) enter(fn *sg.Func, vals []*sg.Value) bool {
	if w.seen[fn] || hasExceptionEdge(fn) {
		return false
	}
	w.seen[fn] = true
	if w.left--; w.left < 0 {
		return false
	}
	have := map[*sg.Value]bool{}
	work := append([]*sg.Value(nil), vals...)
	for _, v := range vals {
		have[v] = true
	}
	add := func(x *sg.Value) {
		if !have[x] {
			have[x] = true
			work = append(work, x)
		}
	}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		for _, b := range fn.Blocks {
			for _, u := range b.Instrs {
				if hasValue(u.Args, v) && !w.use(fn, v, u, add) {
					return false
				}
			}
		}
	}
	return true
}

// use follows one instruction that has the channel (or its cell) v as an argument; add takes the values of fn that are
// the channel too.
func (w *chanWalk) use(fn *sg.Func, v *sg.Value, u *sg.Instr, add func(*sg.Value)) bool {
	if isCellType(v) {
		switch u.Op {
		case ir.OpLoad:
			if u.Args[0] != v || len(u.Dsts) != 1 {
				return false
			}
			add(u.Dsts[0])
			return true
		case ir.OpStore:
			return u.Args[0] == v && u.Args[1] != v // what is stored is another channel's business
		}
	} else if u.Op == ir.OpStore {
		// the channel is stored into a variable of this function (that a closure captures)
		c := u.Args[0]
		if u.Args[1] != v || c == v || !isCellType(c) || c.Kind != sg.KResult || c.Instr == nil || c.Instr.Op != ir.OpAlloc || c.Instr.Block.Func != fn {
			return false
		}
		add(c)
		return true
	}
	switch u.Op {
	case ir.OpMakeClosure:
		if u.IR == nil || u.Escapes || len(u.Dsts) != 1 {
			return false
		}
		c := w.prog.ByID[string(u.IR.Func)]
		if c == nil || len(u.Args) != len(c.FreeVars) {
			return false
		}
		// the closure is called once, here, and not in a loop
		var call *sg.Instr
		for _, b := range fn.Blocks {
			for _, x := range b.Instrs {
				if !hasValue(x.Args, u.Dsts[0]) {
					continue
				}
				if call != nil || x.Op != ir.OpCall || x.Callee == nil || x.Callee.Kind != ir.CalleeValue || x.Static != c ||
					len(x.Args) == 0 || x.Args[0] != u.Dsts[0] || hasValue(x.Args[1:], u.Dsts[0]) || inLoop(x.Block) {
					return false
				}
				call = x
			}
		}
		if call == nil {
			return false
		}
		var fv []*sg.Value
		for j, a := range u.Args {
			if a == v {
				fv = append(fv, c.FreeVars[j])
			}
		}
		return w.enter(c, fv)
	case ir.OpCall:
		if u.Callee == nil {
			return false
		}
	default:
		return false
	}
	if isCellType(v) {
		return false
	}
	switch u.Callee.Symbol {
	case symChanSend:
		if u.Args[0] != v || hasValue(u.Args[1:], v) {
			return false
		}
		w.sends = append(w.sends, u)
		return true
	case symChanRecv, "builtin.close", "builtin.len", "builtin.cap":
		return u.Args[0] == v && !hasValue(u.Args[1:], v)
	}
	// a call of a function with a body: the channel is what the callee gets as the parameter
	off := 0
	switch {
	case u.Callee.Kind == ir.CalleeStatic && u.Static != nil:
	case u.Callee.Kind == ir.CalleeValue && u.Static != nil && u.Bindings != nil:
		off = 1
		if u.Args[0] == v {
			return false
		}
	default:
		return false
	}
	if inLoop(u.Block) {
		return false
	}
	var ps []*sg.Value
	for k, a := range u.Args {
		if a != v {
			continue
		}
		if k-off < 0 || k-off >= len(u.Static.Params) {
			return false
		}
		ps = append(ps, u.Static.Params[k-off])
	}
	return w.enter(u.Static, ps)
}

// oneSendEach reports whether each channel of the sets has exactly one send, and it is not in a loop of its function.
func oneSendEach(sets [][]*sg.Instr) bool {
	for _, s := range sets {
		if len(s) != 1 || inLoop(s[0].Block) {
			return false
		}
	}
	return len(sets) > 0
}
