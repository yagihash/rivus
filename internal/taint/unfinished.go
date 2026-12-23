package taint

// UnfinishedFunc is a function that was still to be analysed when a limit of the whole run stopped the analysis.
type UnfinishedFunc struct {
	Func       string
	Dependency bool
	// Analyzed: it was analysed before the stop, and was to be analysed again because what it reads had changed.
	Analyzed bool
}

// unfinished lists the functions that are still marked to be analysed. One that its own limit gave up is not one: it has a
// depth_limit note of its own.
func (e *Engine) unfinished() []UnfinishedFunc {
	var out []UnfinishedFunc
	for _, fn := range e.prog.Funcs {
		if e.dirty[fn] && e.degraded[fn] == 0 {
			out = append(out, UnfinishedFunc{Func: e.funcID(fn), Dependency: fn.Dep, Analyzed: e.states[fn] != nil})
		}
	}
	return out
}
