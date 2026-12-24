package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The captured values that the closures of a Go dependency carry (capcells.go): a functional option.
//
// A function of a dependency that returns a closure (as a func, a named func type, or in an interface), which another
// function of the dependency calls (the constructor that applies its options), would lose what the closure captured.
// Carrying every value of every closure of a dependency is too much work (isGoStdFunc), so here only a closure that the
// function returns, of the form of an option (isOption), carries, and only the values that come from the parameters of that function: what the caller gave.
// Only the calls that may call such a closure read them (capReads). A closure that is stored (in a struct, a slice or a
// variable of a package) before it is returned, and a value made from a parameter (the result of a call, a composite
// value), are not carried. Nor is anything of a function of a recursion (inNamedCycle), which would wrap what it is given
// once more on every turn. A call of a closure that carries some of its values and depends on one it does not is still
// said to be capture_unbound (usesUncarried), and so is a call of the project that gives a dependency a value that a
// closure it stores, returns or passes on captures without carrying it (capdropped.go).

// returnedCaps are the closures of the Go dependencies that carry a captured value: by the make_closure, which of its
// values, and by the ID of each such closure, the parameters (after the declared ones) that stand for the values it does not carry.
type returnedCaps struct {
	makes    map[*sg.Instr][]bool
	closures map[string][]int
}

// inGoDep says whether this function is of a Go dependency that is not the standard library.
func (s *state) inGoDep() bool {
	return !s.eng.prog.HasEnv && s.fn.Dep && isGoDepFunc(s.fn.ID)
}

func isGoDepFunc(id string) bool {
	return !isGoStdFunc(id) && ir.LangOf(ir.FuncID(id)) == ir.LangGo
}

// capReads says whether a call in this function that may call the closure fn reads what the called value carries of
// what fn captured.
func (s *state) capReads(fn *sg.Func) bool {
	if s.capCellsOn() {
		return true
	}
	if !s.inGoDep() {
		return false
	}
	_, ok := s.eng.returnedCaps().closures[fn.ID]
	return ok
}

// usesUncarried reports whether what the summary of the closure fn says depends on a value that fn captured and its value
// does not carry, when it carries others: a call that binds what is carried finds the value bound (capUnbound), and only
// this says that a flow is not followed.
func (e *Engine) usesUncarried(sum *Summary, fn *sg.Func) bool {
	uncarried := e.returnedCaps().closures[fn.ID]
	if len(uncarried) == 0 {
		return false
	}
	for _, o := range sum.Outputs {
		if o.Kind == OutParam && slices.Contains(uncarried, o.Index) {
			return true
		}
		for _, oe := range o.Elems {
			if oe.E.Kind == Param && slices.Contains(uncarried, int(oe.E.Param)) {
				return true
			}
		}
	}
	for _, sk := range sum.Sinks {
		if sk.Elem.Kind == Param && slices.Contains(uncarried, int(sk.Elem.Param)) {
			return true
		}
	}
	return false
}

// returnedCaps is made once, from the form of the program alone.
func (e *Engine) returnedCaps() *returnedCaps {
	e.returnedOnce.Do(func() {
		r := &returnedCaps{makes: map[*sg.Instr][]bool{}, closures: map[string][]int{}}
		for _, f := range e.prog.Funcs {
			if e.prog.HasEnv || !f.Dep || !isGoDepFunc(f.ID) {
				continue
			}
			var use map[*sg.Value][]*sg.Instr
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op != ir.OpMakeClosure || len(in.Args) == 0 || len(in.Dsts) != 1 || in.IR == nil {
						continue
					}
					if use == nil {
						use = useIndexOf(f)
					}
					fn := e.prog.ByID[string(in.IR.Func)]
					if !isOption(fn) || !isReturned(use, in.Dsts[0]) || e.inNamedCycle(f) {
						continue
					}
					carried, any := make([]bool, len(in.Args)), false
					for i, a := range in.Args {
						carried[i] = fromParam(use, f, a, map[*sg.Value]bool{})
						any = any || carried[i]
					}
					if any {
						r.makes[in] = carried
						uncarried := r.closures[fn.ID]
						for i, c := range carried {
							if !c {
								uncarried = append(uncarried, len(fn.Params)+i)
							}
						}
						r.closures[fn.ID] = uncarried
					}
				}
			}
		}
		e.returned = r
	})
	return e.returned
}

// isOption reports whether the closure has the form of an option: it takes one thing, the one it configures (a pointer or
// a struct). A closure of another form that a function returns (a handler of errors, a next function) captures the object
// it works for, and carrying that made the work of the analysis of the Google Cloud clients grow by about 40%.
func isOption(fn *sg.Func) bool {
	return fn != nil && len(fn.Params) == 1 && (fn.Params[0].Class == ir.ClassPointer || fn.Params[0].Class == ir.ClassStruct)
}

// isReturned reports whether v, or a copy, a conversion or a φ of it, is returned.
func isReturned(use map[*sg.Value][]*sg.Instr, v *sg.Value) bool {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range use[x] {
			switch u.Op {
			case sg.OpReturn:
				return true
			case sg.OpPhi, ir.OpCopy, ir.OpConvert:
				work = append(work, u.Dsts...)
			}
		}
	}
	return false
}

// fromParam reports whether v is a parameter of f, as it is or converted, or a variable that one is stored in.
func fromParam(use map[*sg.Value][]*sg.Instr, f *sg.Func, v *sg.Value, seen map[*sg.Value]bool) bool {
	if v == nil || seen[v] {
		return false
	}
	seen[v] = true
	if v.Kind == sg.KParam {
		return v.Func == f
	}
	in := v.Instr
	if in == nil {
		return false
	}
	switch in.Op {
	case sg.OpPhi, ir.OpCopy, ir.OpConvert:
		for _, a := range in.Args {
			if fromParam(use, f, a, seen) {
				return true
			}
		}
	case ir.OpAlloc:
		for _, u := range use[v] {
			if u.Op == ir.OpStore && len(u.Args) == 2 && u.Args[0] == v && fromParam(use, f, u.Args[1], seen) {
				return true
			}
		}
	}
	return false
}
