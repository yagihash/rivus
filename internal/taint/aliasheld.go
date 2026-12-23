package taint

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// aliasHeld are the cells that a write at d is also a write at, when d is (below) a cell that holds the result of a call whose model
// hands back the storage of its argument (`let s2 = Arc::clone(&shared)`: the cell of s2, or the field of a closure's environment
// that captured it, holds the Arc that `shared` holds).
//
// A callee that is given `&s2` (or the closure) writes through the Arc, and the model of `Deref::deref` makes the write land at the
// parameter's own cell, not below a "/*" step, so mirror (ptrAlias) does not take it to what the Arc points to: the write was seen by
// a read through s2 and not by a read through `shared`. Only a cell that holds such a result stands for what it holds: any other
// pointer in a cell is a pointer that the write may replace.
func (s *state) aliasHeld(d Loc) []Loc {
	return s.aliasHeldVia(d, 1)
}

// aliasHeldVia is aliasHeld that follows up to hops pointers: a closure that is not `move` captures the clone by reference (`&ed`), so
// the cell of its environment holds a pointer to the variable `ed`, and that variable holds the clone. A write below the pointer
// (the step "/*") is a write below the variable, which aliasHeld takes to the original. One hop is all that a capture by reference makes.
func (s *state) aliasHeldVia(d Loc, hops int) []Loc {
	if len(s.eng.aliasArgs) == 0 || len(s.ptrAlias) == 0 && len(s.sibCells) == 0 {
		return nil
	}
	var out []Loc
	for slot, targets := range s.sibCells {
		if slot.Root != d.Root || !pathHasPrefix(d.Path, slot.Path) {
			continue
		}
		for t := range targets {
			out = append(out, Loc{t.Root, t.Path + d.Path[len(slot.Path):]})
		}
	}
	for slot, targets := range s.ptrAlias {
		if slot.Root != d.Root || !pathHasPrefix(d.Path, slot.Path) || !holdsAliasCall(s, targets) {
			continue
		}
		for t := range targets {
			if fromAliasCall(s, t.Root.V) {
				continue // the cell that the call made: nothing else reads it
			}
			out = append(out, Loc{t.Root, t.Path + d.Path[len(slot.Path):]})
		}
	}
	// the write through the element of a walk over a container is cut at the step into the Option that `next` returns
	// (`<c>/Some.0/*`), and the field of the pair that holds the clone of an `Rc` is lost with it: it lands at what the clone is
	// the same storage as. Only the cells that hold such a clone, so that a pair that holds another pointer is not written.
	if c, ok := strings.CutSuffix(d.Path, iterElemStep); ok {
		for slot, targets := range s.ptrAlias {
			if slot.Root != d.Root || !pathHasPrefix(slot.Path, c+"/[]") || !holdsAliasCall(s, targets) {
				continue
			}
			for t := range targets {
				if !fromAliasCall(s, t.Root.V) {
					out = append(out, t)
				}
			}
		}
	}
	if hops > 0 {
		for slot, targets := range s.ptrAlias {
			if slot.Root != d.Root || !pathHasPrefix(d.Path, slot.Path+"/*") || holdsAliasCall(s, targets) {
				continue
			}
			rest := d.Path[len(slot.Path)+len("/*"):]
			if rest == "" {
				continue // the whole of what the pointer points to is not a write through the clone to one of its fields
			}
			for t := range targets {
				out = append(out, s.aliasHeldVia(Loc{t.Root, t.Path + "/*" + rest}, hops-1)...)
			}
		}
	}
	// ptrAlias is a map: the order of the cells decides which reason a read keeps when several alias cells hold the same element
	// (the first found stays), so it is fixed here and the output does not change from run to run.
	slices.SortFunc(out, cmpLoc)
	return out
}

// sortedLocs lists a set of cells in the order of cmpLoc, for a loop that is cut short and so must not depend on the map order.
func sortedLocs(m map[Loc]struct{}) []Loc {
	out := make([]Loc, 0, len(m))
	for l := range m {
		out = append(out, l)
	}
	slices.SortFunc(out, cmpLoc)
	return out
}

// cmpLoc orders cells by where their root was made, then by name, so that the order does not depend on the run.
func cmpLoc(a, b Loc) int {
	if c := cmpRootValue(a.Root.V, b.Root.V); c != 0 {
		return c
	}
	return cmp.Or(cmp.Compare(a.Root.Idx, b.Root.Idx), cmp.Compare(a.Path, b.Path))
}

// cmpRootValue is a total order on the values that can be a root: the place the value was made, then what tells two values made at
// the same place apart (the kind, the function it lives in, the parameter position, the instruction and its result, the function of a
// KFunc, the type). Never a pointer's address. Two values equal in all of these are the same value for every use the engine makes of
// a root (the engine reads only these fields to tell values), so the order between them cannot change the output.
// Const is not among them on purpose: a KConst (and a KUndef) never has a cell (locs returns none for it), so it is never a root;
// guards.go and the like read Const of a value that is an argument, not of a root.
func cmpRootValue(a, b *sg.Value) int {
	switch {
	case a == b:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Or(
		cmp.Compare(a.Pos.File, b.Pos.File), cmp.Compare(a.Pos.Offset, b.Pos.Offset), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Index, b.Index),
		cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Param, b.Param), cmp.Compare(funcIDOf(a.Func), funcIDOf(b.Func)),
		cmp.Compare(a.FuncID, b.FuncID), cmp.Compare(a.Type, b.Type), cmp.Compare(a.Class, b.Class),
		cmpInstrPlace(a.Instr, b.Instr),
	)
}

func funcIDOf(f *sg.Func) string {
	if f == nil {
		return ""
	}
	return f.ID
}

// cmpInstrPlace orders instructions by the block and the index in it.
func cmpInstrPlace(a, b *sg.Instr) int {
	switch {
	case a == b:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	blk := func(i *sg.Instr) int {
		if i.Block == nil {
			return -1
		}
		return i.Block.Index
	}
	return cmp.Or(cmp.Compare(blk(a), blk(b)), cmp.Compare(a.Index, b.Index))
}

func holdsAliasCall(s *state, targets map[Loc]struct{}) bool {
	for t := range targets {
		if t.Path == "" && fromAliasCall(s, t.Root.V) {
			return true
		}
	}
	return false
}

// fromAliasCall says whether v is the result of a call that hands back the storage of an argument.
func fromAliasCall(s *state, v *sg.Value) bool {
	if v == nil || v.Instr == nil {
		return false
	}
	return s.isAliasCall(v.Instr)
}

// isAliasCall says whether the call is to a symbol of the models that hand back the storage of an argument, and has that argument
// (an alias argument that the call does not have is no alias; computeLocs reads the same condition). hasAliasArg adds the range start.
func (s *state) isAliasCall(in *sg.Instr) bool {
	if in == nil || in.Op != ir.OpCall || in.Callee == nil {
		return false
	}
	_, ok := s.aliasOperand(in)
	return ok && !indexOfMapByConst(in)
}

// aliasOperand is the place among the operands of the call of what the result of the call is the same storage as, by the
// flow with alias of its model. ok is false where the call has no such model, or has no such operand.
func (s *state) aliasOperand(in *sg.Instr) (int, bool) {
	sel, ok := s.eng.aliasArgs[in.Callee.Symbol]
	if !ok {
		return 0, false
	}
	// in a set with self_first the receiver is counted as arg0 already
	i := sel.Operand(in.Recv() != nil && !s.eng.rules.SelfFirst[in.Callee.Symbol])
	return i, i >= 0 && i < len(in.Args)
}

// envCopyParams are the local cells that hold, whole, a parameter that is the environment of a closure taken by value (the function
// that `thread::spawn` runs: Rust moves the captured values into a local of the closure body, and the body writes through them
// there), with the index of that parameter.
//
// It takes effect when both hold: a loaded model has a flow with alias (aliasArgs is not empty: the condition is about the
// models, not the language), and the function stores a whole parameter of the function class into an alloc (a valStores entry,
// for a function value holds pointers) that has a root in paramRoot. The code does not look at the language: any function whose
// entry copies its environment parameter into a local this way is taken, which is the shape of a Rust closure body (and of
// whatever other front end lowers a closure the same way); with no such model it returns nil.
//
// A write below such a cell is a write below the parameter as far as the caller is concerned: the environment is moved, so no one
// reads the copy, but a pointer in it (an `Arc` that the closure captured) points to storage that the caller reads through another
// handle, and aliasHeld takes the write there.
func (s *state) envCopyParams() map[Root]int {
	if len(s.eng.aliasArgs) == 0 {
		return nil
	}
	var out map[Root]int
	for _, st := range s.valStores {
		if st.Op != ir.OpStore || len(st.Args) < 2 || st.Args[0].Kind != sg.KResult || st.Args[0].Instr == nil || st.Args[0].Instr.Op != ir.OpAlloc {
			continue
		}
		p := st.Args[1]
		if p.Kind != sg.KParam || p.Class != ir.ClassFunc || p.Func != s.fn {
			continue
		}
		if idx, ok := s.paramRoot[own(p)]; ok {
			if out == nil {
				out = map[Root]int{}
			}
			out[own(st.Args[0])] = idx
		}
	}
	return out
}
