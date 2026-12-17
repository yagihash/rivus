package taint

import (
	"strings"
	"unicode"
	"unicode/utf8"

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
// "Read" is decided on the safe side: the variable stays as it is when
//   - some function loads it, or uses its address (or the address of a field or an element of it) for anything but the
//     target of a store: the address passed on, stored or converted (unsafe.Pointer) is a read;
//   - its name is exported: a package that is not in the program (a user of the analysed library) can read it.
//
// What is not seen: a //go:linkname that hands the variable to another package under that package's own symbol reads it
// under another name, and the IR does not keep the directive. The standard library does it for a few runtime variables;
// a program that depends on such a variable needs a rule that names it.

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
		if !read[name] && !exportedGlobal(name) {
			out[name] = true
		}
	}
	return out
}

// exportedGlobal reports whether the variable's own name (after the package path, whose elements may hold dots) is exported.
func exportedGlobal(name string) bool {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

// unreadGlobal reports whether the program writes the package variable and reads it nowhere.
func (e *Engine) unreadGlobal(name string) bool {
	e.unreadOnce.Do(func() { e.unread = unreadGlobals(e.prog) })
	return e.unread[name]
}
