package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function that overwrites a place of what a parameter points to on every way to its return (`fn set(&mut self, v) { self.0 = v }`)
// takes away what the place held before the call. Its summary can only add (it says "self.0 gets v"), so the caller kept the
// elements of the place that were written before the call. A call of such a function is a strong store of that place for the
// caller (strong.go), when the caller's cell of the pointee keeps its address: the function does not let the address out
// (paramKept), so the call is where the cell is written and read, as a load or a store is.
//
// What a function overwrites is decided from its own instructions alone (the same in every pass, whatever the summaries say):
// a store or a field store whose address is the parameter itself, of a value that is not a pointer, in a block that
// dominates every return of the function. A write on one branch only, or a write that follows a call, is not one.

// strongPlace is a place that a function overwrites: the path below what the parameter points to.
type strongPlace struct {
	param int
	path  string
}

// strongPlacesOf are the places the function overwrites on every way to its return (memoized: it depends on the function alone).
func (e *Engine) strongPlacesOf(fn *sg.Func) []strongPlace {
	if v, ok := e.strongPlaces.Load(fn); ok {
		return v.([]strongPlace)
	}
	ps := computeStrongPlaces(fn)
	e.strongPlaces.Store(fn, ps)
	return ps
}

func computeStrongPlaces(fn *sg.Func) []strongPlace {
	if len(fn.Params) == 0 || len(fn.FreeVars) > 0 {
		return nil
	}
	var rets []*sg.Block
	for _, b := range fn.Blocks {
		for _, ed := range b.Edges {
			if ed.Kind == ir.EdgeException || ed.Kind == ir.EdgeDefer {
				return nil
			}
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
			dominates := true
			for _, r := range rets {
				dominates = dominates && b.Dominates(r)
			}
			if !dominates {
				continue
			}
			if uses == nil {
				uses = useIndexOf(fn)
			}
			k, done := kept[j]
			if !done {
				k = addressStaysIn(uses, fn.Params[j])
				kept[j] = k
			}
			if k {
				out = append(out, strongPlace{j, path})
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

// addressStaysIn reports whether the function only loads from and stores through the address v, takes a field or an element of it,
// or derives another address from it: it does not hand it to a call, store it, return it or capture it.
func addressStaysIn(uses map[*sg.Value][]*sg.Instr, v *sg.Value) bool {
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

// strongCallee (Rust only, like bodilessStaticCall) is the function that a static call of the project reaches with its arguments in step with its parameters, or nil.
func (s *state) strongCallee(u *sg.Instr) *sg.Func {
	c := u.Callee
	if !(s.eng.prog.HasEnv || isDartFunc(s.fn.ID)) || c == nil || c.Kind != ir.CalleeStatic || u.Static == nil || len(u.Bindings) > 0 {
		return nil
	}
	f := u.Static
	if len(f.FreeVars) > 0 || len(u.Args) != len(f.Params) {
		return nil
	}
	return f
}

// callKeepsAddress reports whether the static call of a function with a body lets the address x go no further than the call: x is
// given once, and the function keeps the address of that parameter to itself.
func (s *state) callKeepsAddress(u *sg.Instr, x *sg.Value) bool {
	f := s.strongCallee(u)
	if f == nil {
		return false
	}
	at := -1
	for i, a := range u.Args {
		if a == x {
			if at >= 0 {
				return false
			}
			at = i
		}
	}
	if at < 0 || !pointerLike(f.Params[at]) {
		return false
	}
	if !s.eng.prog.HasEnv && !s.overwritesParam(f, at) {
		// Dart: a call that only reads or adds to the object (a method that sets up a listener, say) writes the cell at times that
		// are not seen from here, so the cell is kept only for a callee that overwrites a place of it
		return false
	}
	return addressStaysIn(useIndexOf(f), f.Params[at])
}

// initStrongCall adds the call as a strong write of each place of a cell that its callee overwrites.
func (s *state) initStrongCall(in *sg.Instr) {
	f := s.strongCallee(in)
	if f == nil {
		return
	}
	for _, pl := range s.eng.strongPlacesOf(f) {
		arg := in.Args[pl.param]
		addr := s.locs(arg)
		if len(addr) != 1 || len(s.ptrAliasLocs(arg)) > 0 {
			continue
		}
		c := s.order.cells[addr[0].Root]
		if c == nil {
			continue
		}
		p := addr[0].Path + pl.path
		if cut, trunc := s.trunc(p, s.k()); trunc || cut != p {
			continue
		}
		c.strong = append(c.strong, strongWrite{in, p})
	}
}

// overwritesParam reports whether the function overwrites a place of what its parameter i points to (strongPlacesOf).
func (s *state) overwritesParam(f *sg.Func, i int) bool {
	for _, pl := range s.eng.strongPlacesOf(f) {
		if pl.param == i {
			return true
		}
	}
	return false
}
