package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A function that overwrites a place of what a parameter points to on every way to its return (`fn set(&mut self, v) { self.0 = v }`)
// takes away what the place held before the call. Its summary can only add (it says "self.0 gets v"), so the caller kept the
// elements of the place that were written before the call. A call of such a function is a strong store of that place for the
// caller (strong.go), when the caller's cell of the pointee keeps its address: the function does not let the address out
// (paramKept), so the call is where the cell is written and read, as a load or a store is.
//
// A function that returns that parameter and nothing else (`func (o *T) w(s string) *T { o.a = s; return o }`) keeps the address
// as well, whether it overwrites anything or not: the result is the argument, so the caller looks at what it does with the result
// as with the address itself (outside Rust). A result that may be anything else (nil, another object, one of two parameters) is not.
//
// What a function overwrites is decided from its own instructions alone (the same in every pass, whatever the summaries say):
// a store or a field store whose address is the parameter itself, of a value that is not a pointer, in a block that
// dominates every return of the function. A write on one branch only, or a write that follows a call, is not one. A call that
// is not awaited counts only the writes whose block also dominates every block where the function suspends (strongPlacesAt).
// What such a call writes may be written after the caller went on (goesOnAfter), so a later store of the caller overwrites it only
// until the caller suspends (strong.go). The body of a Dart generator (`sync*`, `async*`) does not run at the call, awaited or
// not, so a generator overwrites nothing (isGenerator).

// strongPlace is a place that a function overwrites: the path below what the parameter points to.
type strongPlace struct {
	param int
	path  string
	// late says that the function may suspend before it writes the place (a Dart `async` function): a call that is not awaited
	// gives control back before the write.
	late bool
}

// strongPlacesOf are the places the function overwrites on every way to its return (memoized: it depends on the function alone).
func (e *Engine) strongPlacesOf(fn *sg.Func) []strongPlace {
	if v, ok := e.strongPlaces.Load(fn); ok {
		return v.([]strongPlace)
	}
	ps := computeStrongPlaces(fn, e.selfReturned(fn))
	e.strongPlaces.Store(fn, ps)
	return ps
}

// strongPlacesAt are the places that the callee f of the call u has overwritten when the call gives control back: all of
// strongPlacesOf where the call is awaited, and otherwise those written before f may suspend.
func (e *Engine) strongPlacesAt(u *sg.Instr, f *sg.Func) []strongPlace {
	all := e.strongPlacesOf(f)
	late := func(p strongPlace) bool { return p.late }
	if u.IR != nil && u.IR.Await || !slices.ContainsFunc(all, late) {
		return all
	}
	return slices.DeleteFunc(slices.Clone(all), late)
}

// selfReturned is the index of the parameter that every return of the function returns, as its only result, or -1: for Rust, for a
// function that declares another result type (declaresResultAs), for a function with an exception or a defer edge (what it returns is then not what its returns say), for any other result, and where
// a `kind: param` source names the parameter (what it says of it is held by the result and not by the argument).
func (e *Engine) selfReturned(fn *sg.Func) int {
	if e.prog.ClosureEnvs(fn) || hasSideExit(fn) {
		return -1
	}
	self := -1
	for _, b := range fn.Blocks {
		n := len(b.Instrs)
		if n == 0 || b.Instrs[n-1].Op != sg.OpReturn {
			continue
		}
		r := b.Instrs[n-1]
		if len(r.Args) != 1 {
			return -1
		}
		i := slices.Index(fn.Params, madeBy(r.Args[0]))
		if i < 0 || self >= 0 && i != self || !pointerLike(fn.Params[i]) || !declaresResultAs(fn.IR, i) {
			return -1
		}
		self = i
	}
	if self >= 0 && len(e.sites.ByIRParam[sites.IRParam{Func: fn.IR.ID, Index: self}]) > 0 {
		return -1
	}
	return self
}

// declaresResultAs reports whether the one result of the function is declared with the type of its parameter i. A Dart `async`
// function returns a future of what its body returns, and a call that is not awaited may not have run the write yet: it has to
// declare a supertype of Future (never the type of an object that can be written), so it is not taken for one that returns its
// argument.
func declaresResultAs(fn *ir.Func, i int) bool {
	return len(fn.Results) == 1 && fn.Results[0] == fn.Params[i].Type
}

// resultIsExactly reports whether the result of the function is to be taken as the argument itself, with no object of its own
// that would keep what a later overwrite of the argument takes away (Dart): a method that returns `this` and nothing else, or
// a function that returns a parameter it overwrites a place of. Another function that hands its argument back stays an
// approximation that says so (pointer_alias).
func (e *Engine) resultIsExactly(fn *sg.Func) bool {
	self := e.selfReturned(fn)
	return self == 0 && fn.Recv || slices.ContainsFunc(e.strongPlacesOf(fn), func(p strongPlace) bool { return p.param == self })
}

// hasSideExit reports whether control can leave a block of the function by an exception or a defer edge.
func hasSideExit(fn *sg.Func) bool {
	for _, b := range fn.Blocks {
		for _, ed := range b.Edges {
			if ed.Kind == ir.EdgeException || ed.Kind == ir.EdgeDefer {
				return true
			}
		}
	}
	return false
}

func computeStrongPlaces(fn *sg.Func, self int) []strongPlace {
	if len(fn.Params) == 0 || len(fn.FreeVars) > 0 || hasSideExit(fn) || isGenerator(fn) {
		return nil
	}
	var rets, suspends []*sg.Block
	for _, b := range fn.Blocks {
		if b.Suspends {
			suspends = append(suspends, b)
		}
		if n := len(b.Instrs); n > 0 && b.Instrs[n-1].Op == sg.OpReturn {
			rets = append(rets, b)
		}
	}
	if len(rets) == 0 {
		return nil
	}
	index := map[*sg.Value]int{}
	for i, p := range fn.Params {
		index[p] = i
	}
	var uses map[*sg.Value][]*sg.Instr
	kept := map[int]bool{}
	var out []strongPlace
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			var path string
			switch in.Op {
			case ir.OpStore:
			case ir.OpFieldStore:
				if in.IR == nil || in.IR.Field == "" {
					continue
				}
				path = pathJoin("", in.IR.Field)
			default:
				continue
			}
			if len(in.Args) != 2 || pointerLike(in.Args[1]) {
				continue
			}
			j, ok := index[in.Args[0]]
			if !ok || strings.Contains(path, "[") {
				continue
			}
			if !pointerLike(fn.Params[j]) {
				continue // a struct passed by value: the store writes the callee's copy, not the caller's cell
			}
			beforeAll := func(of []*sg.Block) bool {
				return !slices.ContainsFunc(of, func(o *sg.Block) bool { return !b.Dominates(o) })
			}
			if !beforeAll(rets) {
				continue
			}
			if uses == nil {
				uses = useIndexOf(fn)
			}
			k, done := kept[j]
			if !done {
				k = addressStaysIn(uses, fn.Params[j], j == self)
				kept[j] = k
			}
			if k {
				out = append(out, strongPlace{j, path, !beforeAll(suspends)})
			}
		}
	}
	return out
}

func useIndexOf(fn *sg.Func) map[*sg.Value][]*sg.Instr {
	uses := map[*sg.Value][]*sg.Instr{}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a != nil {
					uses[a] = append(uses[a], in)
				}
			}
		}
	}
	return uses
}

// isGenerator reports whether fn is a Dart generator: a call of it makes the Iterable or the Stream and runs none of the body.
func isGenerator(fn *sg.Func) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if len(in.Dsts) == 1 && in.Dsts[0] != nil && isGeneratedResult(in.Dsts[0]) {
				return true
			}
		}
	}
	return false
}

// goesOnAfter reports whether the instruction is a call that is not awaited of a function that may load or store after it has
// suspended: the call gives control back while the function is still at work.
func (s *state) goesOnAfter(u *sg.Instr) bool {
	if u.Op != ir.OpCall || u.IR != nil && u.IR.Await {
		return false
	}
	f := s.strongCallee(u)
	return f != nil && runsAfterSuspend(f, isLoad, isStore)
}

// readsLate reports whether the instruction is a call of a function that may load after it has suspended: what other calls
// still at work write in the meantime is then read, whether the call is awaited or not.
func (s *state) readsLate(r *sg.Instr) bool {
	if r.Op != ir.OpCall {
		return false
	}
	f := s.strongCallee(r)
	return f != nil && runsAfterSuspend(f, isLoad)
}

func isLoad(op ir.Op) bool { return op == ir.OpLoad || op == ir.OpFieldLoad || op == ir.OpIndexLoad }

func isStore(op ir.Op) bool {
	return op == ir.OpStore || op == ir.OpFieldStore || op == ir.OpIndexStore
}

// runsAfterSuspend reports whether an instruction of one of the kinds can run after fn has suspended.
func runsAfterSuspend(fn *sg.Func, kinds ...func(ir.Op) bool) bool {
	var work []*sg.Block
	for _, b := range fn.Blocks {
		if b.Suspends {
			work = append(work, b.Succs...)
		}
	}
	seen := map[*sg.Block]bool{}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[b] {
			continue
		}
		seen[b] = true
		for _, in := range b.Instrs {
			if slices.ContainsFunc(kinds, func(is func(ir.Op) bool) bool { return is(in.Op) }) {
				return true
			}
		}
		work = append(work, b.Succs...)
	}
	return false
}

// addressStaysIn reports whether the function only loads from and stores through the address v, takes a field or an element of it,
// or derives another address from it: it does not hand it to a call, store it or capture it. With returned (selfReturned), it may
// also return v itself; an address derived from v is never let out.
func addressStaysIn(uses map[*sg.Value][]*sg.Instr, v *sg.Value, returned bool) bool {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range uses[x] {
			if len(u.Args) == 0 || u.Args[0] != x || hasValue(u.Args[1:], x) {
				return false
			}
			switch u.Op {
			case ir.OpLoad, ir.OpStore, ir.OpFieldLoad, ir.OpFieldStore, ir.OpIndexLoad, ir.OpIndexStore:
			case sg.OpReturn:
				if !returned || madeBy(x) != v {
					return false
				}
			case ir.OpAddrOf:
				if u.IR == nil || u.IR.Global != "" {
					return false
				}
				work = append(work, u.Dsts...)
			case ir.OpCopy:
				work = append(work, u.Dsts...)
			default:
				return false
			}
		}
	}
	return true
}

// strongCallee is the function that a plain static call of the project reaches with its arguments in step with its parameters, or nil.
// A `go` or `defer` call does not run where the instruction is, so it is neither a write nor a read at that point.
func (s *state) strongCallee(u *sg.Instr) *sg.Func {
	c := u.Callee
	if c == nil || c.Kind != ir.CalleeStatic || u.Static == nil || len(u.Bindings) > 0 {
		return nil
	}
	if u.IR != nil && (u.IR.Go || u.IR.Defer) {
		return nil
	}
	f := u.Static
	if len(f.FreeVars) > 0 || len(u.Args) != len(f.Params) {
		return nil
	}
	return f
}

// selfArg is the argument that the result of the call is, whatever the call does: the callee returns that parameter and nothing
// else (selfReturned), and no model or rule says anything else of the call. Nil where it may be something else.
func (s *state) selfArg(u *sg.Instr) *sg.Value {
	f := s.strongCallee(u)
	if f == nil || len(u.Dsts) != 1 {
		return nil
	}
	j := s.eng.selfReturned(f)
	if j < 0 || s.eng.rules.HasModel(s.callOf(u).sym) ||
		len(s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: u.IRBlock, Instr: u.IRIndex}]) > 0 {
		return nil
	}
	return u.Args[j]
}

// callKeepsAddress reports whether the static call of a function with a body lets the address x go no further than the call: x is
// given once, and the function keeps the address of that parameter to itself, or hands it back as its result: results are then
// the values of the call that are the address too.
func (s *state) callKeepsAddress(u *sg.Instr, x *sg.Value) (results []*sg.Value, keeps bool) {
	f := s.strongCallee(u)
	if f == nil {
		return nil, false
	}
	at := -1
	for i, a := range u.Args {
		if a == x {
			if at >= 0 {
				return nil, false
			}
			at = i
		}
	}
	if at < 0 || !pointerLike(f.Params[at]) {
		return nil, false
	}
	self := s.selfArg(u) == x
	if self {
		results = u.Dsts
	}
	if !addressStaysIn(useIndexOf(f), f.Params[at], self) {
		return nil, false
	}
	// A callee that hands the argument back and keeps it to itself needs no overwrite of its own: what is done with the result is
	// looked at as with the address (`q := o.add(n); q.v = "k"` writes over o.v).
	if s.eng.prog.ClosureEnvs(s.fn) || self {
		return results, true
	}
	// Outside Rust any other callee that keeps the address but overwrites nothing of it (`func keep(p *T) { _ = p }`) is not where the cell is
	// read or written, so the call would hide a read of it: only a callee that overwrites a place of this parameter stands for the cell.
	for _, pl := range s.eng.strongPlacesAt(u, f) {
		if pl.param == at {
			return nil, true
		}
	}
	return nil, false
}

// initStrongCall adds the call as a strong write of each place of a cell that its callee overwrites.
func (s *state) initStrongCall(in *sg.Instr) {
	f := s.strongCallee(in)
	if f == nil {
		return
	}
	for _, pl := range s.eng.strongPlacesAt(in, f) {
		arg := in.Args[pl.param]
		addr := s.locs(arg)
		if len(addr) != 1 || len(s.ptrAliasLocs(arg)) > 0 {
			continue
		}
		c := s.order.cells[addr[0].Root]
		if c == nil || c.escaped != nil {
			continue
		}
		if pl.path == "" && !s.uncutAddr(arg, addr[0].Path) {
			continue
		}
		p := addr[0].Path + pl.path
		if cut, trunc := s.trunc(addr[0].Root, p, s.k()); trunc || cut != p {
			continue
		}
		c.strong = append(c.strong, strongWrite{in, p})
	}
}
