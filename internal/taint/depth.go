package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// goDeepK is the access path depth of a function of a Go project that cycleCallers does not name, when -k was not given:
// two steps deeper than the default Options.K, so that the fields of nested structs stay apart.
const goDeepK = 5

// projectDepth is the access path depth of fn when it is not a function of a dependency (those have Options.DepK): Options.K,
// or goDeepK in a function of a Go project that reaches no recursive component (e.shallow), unless -k was given.
func (e *Engine) projectDepth(fn *sg.Func) int {
	if e.opts.KGiven || fn == nil || fn.Dep || e.shallow[fn] || ir.LangOf(ir.FuncID(fn.ID)) != ir.LangGo {
		return e.opts.K
	}
	return max(e.opts.K, goDeepK)
}

// cycleCallers is the functions of the components of two functions or more, and those that call into one, directly or not.
// Deeper paths make the summaries of such a component grow with every round over it, and its callers take them in: they keep
// Options.K. A function that only calls itself is not one of them. It is decided by the call graph alone, so the result is
// the same on any machine and with any number of workers.
func cycleCallers(sccs [][]*sg.Func, callers map[*sg.Func][]*sg.Func) map[*sg.Func]bool {
	out := map[*sg.Func]bool{}
	var todo []*sg.Func
	add := func(fn *sg.Func) {
		if !out[fn] {
			out[fn] = true
			todo = append(todo, fn)
		}
	}
	for _, scc := range sccs {
		if len(scc) > 1 {
			for _, fn := range scc {
				add(fn)
			}
		}
	}
	for len(todo) > 0 {
		fn := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, c := range callers[fn] {
			add(c)
		}
	}
	return out
}

// shallowNote says why a function of a Go project is cut at Options.K and not at goDeepK, for the note of a cut.
func (s *state) shallowNote() string {
	if s.eng.opts.KGiven || s.fn == nil || s.fn.Dep || !s.eng.shallow[s.fn] || !s.isGo {
		return ""
	}
	return "; it is, or calls into, a cycle of two functions or more, which is not cut at " + itoa(goDeepK)
}

// depthText says the depths at which the paths of the functions ids were cut, for a record of depth_limit.
func (e *Engine) depthText(ids []string) string {
	deep, shallow := 0, 0
	for _, id := range ids {
		fn := e.prog.ByID[id]
		switch {
		case fn == nil:
		case e.projectDepth(fn) > e.opts.K:
			deep++
		case !e.opts.KGiven && !fn.Dep && e.shallow[fn] && ir.LangOf(ir.FuncID(fn.ID)) == ir.LangGo:
			shallow++
		}
	}
	text := "at depth " + itoa(e.opts.K)
	switch {
	case deep > 0 && shallow > 0:
		text = "at depth " + itoa(goDeepK) + " (at depth " + itoa(e.opts.K) + " in " + itoa(shallow) + " of them, which are, or call into, a cycle of two functions or more)"
	case deep > 0:
		text = "at depth " + itoa(goDeepK)
	case shallow > 0:
		text += " (not at " + itoa(goDeepK) + ": the functions are, or call into, a cycle of two functions or more)"
	}
	return text + " (in the functions of the dependencies: " + itoa(e.depK()) + ")"
}
