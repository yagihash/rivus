package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// closureCalls says how the calls of function values that may reach a closure are bound: calls is how many there are,
// and bound is the make_closure instructions (their captured values) that all of them were bound to; unbound is true
// when one of them has no binding for it, or has another one.
type closureCalls struct {
	calls   int
	bound   []*sg.Value
	unbound bool
	// sites are the calls, each with the make_closure values it is bound to (nil: none) (capcovered.go)
	sites map[*sg.Instr][]*sg.Value
}

// closureCallIndex finds, in the form of the program alone (nothing that depends on the order of the analysis), the
// calls of function values that have the closure as a candidate.
func (e *Engine) closureCallIndex() map[ir.FuncID]*closureCalls {
	e.boundOnce.Do(func() {
		e.boundCalls = map[ir.FuncID]*closureCalls{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeValue {
						continue
					}
					for _, c := range in.Callee.ValueCands {
						cc := e.boundCalls[c.ID]
						if cc == nil {
							cc = &closureCalls{}
							e.boundCalls[c.ID] = cc
						}
						cc.calls++
						f := e.prog.ByID[string(c.ID)]
						args, ok := in.CandidateBindings[f]
						if !ok && in.Static == f && len(in.Bindings) > 0 {
							args, ok = in.Bindings, true // the closure that is called right where it is made
						}
						if cc.sites == nil {
							cc.sites = map[*sg.Instr][]*sg.Value{}
						}
						cc.sites[in] = args
						if !ok || len(args) == 0 {
							cc.unbound = true
							continue
						}
						if len(cc.bound) > 0 && !sameValues(cc.bound, args) {
							cc.unbound = true
						}
						cc.bound = args
					}
				}
			}
		}
	})
	return e.boundCalls
}

func sameValues(a, b []*sg.Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// coveredByCalls reports whether the closure made here is called only by calls that bind what it captured to the values
// of this make_closure, and the closure stays in this function: the call applies its summary with its captured values
// bound, and applying it where it is made as well would count it twice (assumed_call is for what is not seen). The
// decision is by the form of the program (the candidates of the calls and the uses of the closure), not by what the
// analysis has found, so it does not depend on the order.
//
// The closure may be copied, chosen by a φ, called right here, or put in a container (a variable, a field, an element, a
// channel, an append) that is made in this function and does not leave it (containerStays). When it cannot be told, the
// closure is not covered: the assumed_call stays. At least one call must reach it.
func (s *state) coveredByCalls(mk *sg.Instr, fn *sg.Func) bool {
	if len(mk.Dsts) != 1 {
		return false
	}
	cc := s.eng.closureCallIndex()[ir.FuncID(fn.ID)]
	if cc == nil || cc.unbound || cc.calls == 0 || !sameValues(cc.bound, mk.Args) {
		return false
	}
	useIndex := s.uses()
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{mk.Dsts[0]}
	var holders []*sg.Value // the containers that the closure is put in
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range useIndex[x] {
			n := len(u.Args)
			switch {
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue && n > 0 && u.Args[0] == x && !hasValue(u.Args[1:], x):
				// called right here
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && n == 1:
				work = append(work, u.Dsts...)
			case (u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && n >= 2 && u.Args[n-1] == x && !hasValue(u.Args[:n-1], x):
				holders = append(holders, u.Args[0])
			case isCall(u, "chan.send") && n == 2 && u.Args[1] == x && u.Args[0] != x:
				holders = append(holders, u.Args[0])
			case isCall(u, "builtin.append") && n >= 2 && u.Args[0] != x && !hasValue(u.Args[:1], x):
				holders = append(holders, u.Args[0])
				holders = append(holders, u.Dsts...)
			default:
				return false
			}
		}
	}
	return s.containersStay(holders, "")
}

func isCall(u *sg.Instr, sym string) bool {
	return u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeStatic && u.Callee.Symbol == sym
}

// containersStay reports whether the containers (and what is made from them: a slice of one, an element, what is received
// from a channel) are made in this function and every use of them stays in it: a read, a write into them, a call of what
// they hold, a length, an append, a send to or a receive from the channel. A container that is given to a call, returned,
// written to a global or to another container, captured by a closure, or that is not made here (a parameter, a global, a
// result of a call, a captured variable) leaves: whatever is not known counts as leaving.
// A value of the type given, read out of a container, may be given to a call (`m["a"].Write(p)`), also converted to an
// interface; "" lets none be given.
func (s *state) containersStay(holders []*sg.Value, given ir.TypeID) bool {
	useIndex := s.uses()
	seen := map[*sg.Value]bool{}
	local := map[*sg.Value]bool{}
	phis := map[*sg.Value]*sg.Instr{} // the φ instruction of each φ value
	for _, blk := range s.fn.Blocks {
		for _, in := range blk.Instrs {
			if in.Op == sg.OpPhi {
				for _, d := range in.Dsts {
					phis[d] = in
				}
			}
		}
	}
	var rooted func(v *sg.Value, depth int) bool
	rooted = func(v *sg.Value, depth int) bool {
		if v == nil || depth > 16 {
			return false
		}
		if ok, done := local[v]; done {
			return ok
		}
		local[v] = true // (a cycle through a φ: the other ways decide)
		ok := false
		switch v.Kind {
		case sg.KConst, sg.KUndef:
			ok = true
		case sg.KPhi:
			ph := phis[v]
			ok = ph != nil && len(ph.Args) > 0
			if ok {
				for _, a := range ph.Args {
					if !rooted(a, depth+1) {
						ok = false
						break
					}
				}
			}
		case sg.KResult:
			in := v.Instr
			switch {
			case in == nil:
			case in.Op == ir.OpAlloc:
				ok = true
			case (in.Op == ir.OpCopy || in.Op == ir.OpAddrOf || in.Op == ir.OpConvert) && len(in.Args) >= 1:
				ok = rooted(in.Args[0], depth+1)
			case isCall(in, "builtin.append") && len(in.Args) >= 1:
				ok = rooted(in.Args[0], depth+1)
			}
		}
		local[v] = ok
		return ok
	}
	work := append([]*sg.Value(nil), holders...)
	isHolder := map[*sg.Value]bool{}
	for _, h := range holders {
		isHolder[h] = true
	}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		if isHolder[x] && !rooted(x, 0) {
			return false
		}
		for _, u := range useIndex[x] {
			n := len(u.Args)
			switch {
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy, u.Op == ir.OpAddrOf, u.Op == ir.OpConvert, u.Op == ir.OpTypeAssert,
				u.Op == ir.OpLoad, u.Op == ir.OpFieldLoad, u.Op == ir.OpIndexLoad:
				work = append(work, u.Dsts...)
			case given != "" && unconverted(x).Type == given && u.Op == ir.OpCall && !isCall(u, symChanSend) && !isCall(u, "builtin.append"):
			case u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore:
				// into it (the base, the first); as what is written it leaves, into another container
				if n < 1 || u.Args[0] != x || hasValue(u.Args[1:], x) {
					return false
				}
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue:
				// what it holds is called (the first); as an argument it leaves
				if n < 1 || u.Args[0] != x || hasValue(u.Args[1:], x) {
					return false
				}
			case isCall(u, "chan.send"):
				if n != 2 || u.Args[0] != x || u.Args[1] == x {
					return false
				}
			case isCall(u, "chan.recv"), isCall(u, "iter.start"), isCall(u, "iter.next"), isCall(u, "iter.next_string"):
				if n < 1 || u.Args[0] != x {
					return false
				}
				work = append(work, u.Dsts...)
			case isCall(u, "builtin.append"):
				// x is the first: the result is the same container, grown. Or the elements of x are copied into the first (the
				// variadic arguments are packed into a slice made here): that one is a container of the closure too.
				if n < 1 || (u.Args[0] != x && hasValue(u.Args[:1], x)) {
					return false
				}
				if u.Args[0] != x {
					if !hasValue(u.Args[1:], x) {
						return false
					}
					isHolder[u.Args[0]] = true
					work = append(work, u.Args[0])
				}
				work = append(work, u.Dsts...)
			case isCall(u, "builtin.len"), isCall(u, "builtin.cap"):
			case u.Op == ir.OpBinop, u.Op == ir.OpUnop, u.Op == sg.OpBranch, u.Op == sg.OpJump:
			default:
				return false
			}
		}
	}
	return true
}
