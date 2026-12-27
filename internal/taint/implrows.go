package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A call through an interface, an abstract class or a trait whose method has no row may reach implementations whose body a
// rule left out. Each of those that has a row takes it (model.Rules.ImplRow), as a direct call of it does; the ones with a
// body are read, and the rest are guessed. All are joined. Where the method of the interface has a row, that row stands
// for every implementation without a body, and theirs are not looked at (callBody keeps only the bodies then).

// applyImplRows applies the rows of the implementations without a body. It returns how many took rows, and the IDs of the
// ones without a body that have none, sorted.
func (s *state) applyImplRows(cc *callCtx, fns []callee) (rowed int, bare []string) {
	through := cc.in.ThroughMethod()
	for _, c := range fns {
		if c.fn != nil {
			continue
		}
		name := ""
		if through {
			name = s.eng.rules.ImplRow(c.id)
		}
		if name == "" {
			bare = append(bare, c.id)
			continue
		}
		rowed++
		x := *cc
		x.sym, x.only = name, &c // no body
		s.applyModel(&x)
	}
	sort.Strings(bare)
	return rowed, bare
}

// externalIDs are the functions that tell why a call is guessed (externalKind): the ones with no row where others took
// theirs, else all.
func externalIDs(fns []callee, rowed int, bare []string) []string {
	if rowed > 0 {
		return bare
	}
	ids := make([]string, len(fns))
	for i, c := range fns {
		ids[i] = c.id
	}
	return ids
}

// namedBare is the detail of the guess of a call: where only some implementations have rows, it names those that do not.
func namedBare(kind, detail string, rowed int, bare []string) string {
	if rowed == 0 || kind != KindUnmodeledLibraryCall {
		return detail
	}
	return "the function has no body and no model: " + strings.Join(bare, ", ") + " (the other implementations without a body have rows)"
}

// implCallRows are the rows of calls of the implementations that applyImplRows applies at the call: the call reads and
// depends on what they run (callbackFuncs, callBindings).
func (e *Engine) implCallRows(ci *sg.Instr) []callRowRef {
	if !ci.ThroughMethod() {
		return nil
	}
	var out []callRowRef
	for _, name := range e.rules.ImplCallNames(ci.Callee.Symbol, implIDs(ci)) {
		out = append(out, e.callRowsOf(name)...)
	}
	return out
}

// implIDs are the functions that a call through a method may run.
func implIDs(ci *sg.Instr) []ir.FuncID {
	if ci.StaticID != "" {
		return []ir.FuncID{ci.StaticID}
	}
	return ci.Candidates
}

// saysCalls reports whether rows say what the call does with the functions it is given (model.Rules.SaysCalls).
func (e *Engine) saysCalls(ci *sg.Instr) bool {
	return e.rules.SaysCalls(ci.Callee.Symbol, ci.ThroughMethod(), implIDs(ci), func(id ir.FuncID) bool { return e.prog.ByID[string(id)] != nil })
}
