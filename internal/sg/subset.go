package sg

import (
	"maps"

	"github.com/yagihash/rivus/internal/ir"
)

// Reach is from and what they reach: the calls, the candidates of the calls through interfaces and function values, the
// methods that a library calls on what it is given, and the functions named as values or made closures. A nil in from is
// ignored.
func (p *Program) Reach(from ...*Func) map[*Func]bool {
	var work []*Func
	reach := map[*Func]bool{}
	add := func(f *Func) {
		if f != nil && !reach[f] {
			reach[f] = true
			work = append(work, f)
		}
	}
	for _, f := range from {
		add(f)
	}
	for len(work) > 0 {
		f := work[len(work)-1]
		work = work[:len(work)-1]
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				add(in.Static)
				for _, c := range in.CandidateFns {
					add(c)
				}
				// the methods that the standard library calls on what the call gives it (fmt calls String)
				if in.Callee != nil {
					for _, id := range in.Callee.Implicit {
						add(p.ByID[string(id)])
					}
				}
				// a closure that captured values, made as the alloc of its environment (Rust)
				add(p.EnvClosures[in])
				// A closure that captured a value is made here, and the function it runs is
				// reached (the same rule as a reference of kind closure in the graph). One that
				// captured nothing is a function value (KFunc), and is an argument below.
				if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
					add(p.ByID[string(in.IR.Func)])
				}
				for _, a := range in.Args {
					add(a.FuncValue())
				}
			}
		}
	}
	return reach
}

// Subset is the program of the functions of keep alone, which has to hold all that they reach (Reach). It shares the
// functions and their instructions with p, so an analysis of it is made without building the graph again. What is said of
// the whole program (the package variables, the declarations of IR) is that of p.
func (p *Program) Subset(keep map[*Func]bool) *Program {
	p.globalMu.Lock()
	globals := maps.Clone(p.Globals)
	p.globalMu.Unlock()
	out := &Program{
		IR: p.IR, ByID: map[string]*Func{}, Globals: globals, GlobalPos: p.GlobalPos, GlobalType: p.GlobalType,
		HasExceptions: p.HasExceptions, EnvClosures: p.EnvClosures, HasEnv: p.HasEnv,
	}
	for _, f := range p.Funcs {
		if keep[f] {
			out.Funcs = append(out.Funcs, f)
			out.ByID[f.ID] = f
		}
	}
	return out
}
