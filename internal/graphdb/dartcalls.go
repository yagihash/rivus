package graphdb

import (
	"sort"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/sg"
)

// dartRulePrefix starts the names of the rule sets of the built-in model for Dart (rivus/dart/core@1, ...).
const dartRulePrefix = "rivus/dart/"

var (
	dartCallsOnce sync.Once
	dartCallsFns  map[string][]model.Selector
)

// dartCallbackSelectors says, for a Dart function that has rows of calls in the built-in model (Iterable.forEach,
// List.sort, ...), the positions of the arguments that it calls (the `fn` of its rows; the receiver is not counted by
// argN, as in the model). It says false for a function that has none. The table is the rows of the model that
// `rivus analyze` reads for the same call; the rules of the user are not read here (as for Go: the graph does not
// depend on them).
func dartCallbackSelectors(symbol string) ([]model.Selector, bool) {
	dartCallsOnce.Do(func() {
		dartCallsFns = map[string][]model.Selector{}
		sets, err := builtin.Load()
		if err != nil {
			return // the built-in rules are checked by their own tests
		}
		for _, rs := range sets {
			if len(rs.Name) < len(dartRulePrefix) || rs.Name[:len(dartRulePrefix)] != dartRulePrefix {
				continue
			}
			for _, p := range rs.Propagators {
				for _, row := range p.Calls {
					sel, err := model.ParseSelector(row.Fn)
					if err != nil || row.Method != "" || sel.All {
						continue
					}
					if sel.Kind != model.SelArg && sel.Kind != model.SelRecv {
						continue
					}
					dartCallsFns[p.Symbol] = append(dartCallsFns[p.Symbol], sel)
				}
			}
		}
		for _, sels := range dartCallsFns {
			sort.SliceStable(sels, func(i, j int) bool { return sels[i].Index < sels[j].Index })
		}
	})
	sels, ok := dartCallsFns[symbol]
	return sels, ok
}

// dartImplicit gives the functions that the call of a Dart function of the core libraries (without a body) calls on the
// function values it is given, from the rows of calls of the built-in model. A function value that is not exactly known (a
// parameter, a field, more than a few) makes unknown true, so that the call graph does not leave it out in silence.
func dartImplicit(in *sg.Instr) (ids []ir.FuncID, unknown bool, ok bool) {
	c := in.Callee
	if c == nil || c.Symbol == "" {
		return nil, false, false
	}
	sels, found := dartCallbackSelectors(c.Symbol)
	if !found {
		return nil, false, false
	}
	seen := map[ir.FuncID]bool{}
	for _, sel := range sels {
		var v *sg.Value
		if sel.Kind == model.SelRecv {
			v = in.Recv()
		} else if args := in.CallArgs(); sel.Index < len(args) {
			v = args[sel.Index]
		}
		cs, exact := sg.ExactClosures(v)
		if v == nil || !exact || len(cs) == 0 {
			unknown = true
			continue
		}
		for _, cl := range cs {
			id := ir.FuncID(cl.ID)
			if id != "" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, unknown, true
}
