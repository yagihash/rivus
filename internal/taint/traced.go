package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/sg"
)

// TracedCallees are, after Run, the functions that the analysis followed at a call of a function value, from a cell or with
// function values given (funccells.go, funcspec.go), for every such call. It is a read-out for the check that the call graph
// shows what the analysis followed (cmd/rivus, RIVUS_INTERNAL_TRACED_CALLS): it changes nothing in the analysis.
func (e *Engine) TracedCallees() map[*sg.Instr][]string {
	sets := map[*sg.Instr]map[string]bool{}
	collect := func(k, v any) bool {
		in, c := k.(*sg.Instr), v.(*cellCands)
		set := sets[in]
		if set == nil {
			set = map[string]bool{}
			sets[in] = set
		}
		c.mu.Lock()
		for id := range c.ids {
			set[id] = true
		}
		c.mu.Unlock()
		return true
	}
	e.cellCalls.Range(collect)
	e.specCalls.Range(collect)
	out := make(map[*sg.Instr][]string, len(sets))
	for in, set := range sets {
		ids := make([]string, 0, len(set))
		for id := range set {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		out[in] = ids
	}
	return out
}
