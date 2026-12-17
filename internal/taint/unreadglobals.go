package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A package variable that no function of the program reads is written for nobody: what reaches it can reach nothing
// from it. It is dropped from the summaries as a variable that a rule says holds nothing is (rules.HoldsNothing), but
// without the record of that one: the rule says "what is written goes out of the program", this is only the program
// not reading it back, and no flow is lost either way. Without it every writer carries the written elements in its
// summary, and the groups that call one another through an interface that writes such a variable (internal/abi.escapeSink,
// which weak.Make writes) gather them in one cell and swell.
//
// "Read" is any use but being the address of a store: a load, the address passed on or stored, a call's operand.
// One reader keeps the variable as it is.

// unreadGlobals returns the names of the package variables that some function writes and none reads.
func unreadGlobals(p *sg.Program) map[string]bool {
	written, read := map[string]bool{}, map[string]bool{}
	use := func(v *sg.Value) {
		if g := globalRoot(v); g != nil {
			read[g.Name] = true
		}
	}
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				switch in.Op {
				case ir.OpAddrOf:
					continue // the use is that of its result, which globalRoot follows back
				case ir.OpGlobalStore:
					if in.IR != nil {
						written[in.IR.Global] = true
					}
					continue
				case ir.OpGlobalLoad:
					if in.IR != nil {
						read[in.IR.Global] = true
					}
					continue
				}
				for i, a := range in.Args {
					if i == 0 && (in.Op == ir.OpStore || in.Op == ir.OpFieldStore || in.Op == ir.OpIndexStore) {
						if g := globalRoot(a); g != nil {
							written[g.Name] = true
							continue
						}
					}
					use(a)
				}
				for _, a := range in.Bindings {
					use(a)
				}
			}
		}
	}
	out := map[string]bool{}
	for name := range written {
		if !read[name] {
			out[name] = true
		}
	}
	return out
}

// unreadGlobal reports whether the program writes the package variable and reads it nowhere.
func (e *Engine) unreadGlobal(name string) bool {
	e.unreadOnce.Do(func() { e.unread = unreadGlobals(e.prog) })
	return e.unread[name]
}
