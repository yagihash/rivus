package report

import (
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// An analysis made again without bodies has what is left of a cycle: the cycle is listed once, as the first analysis had
// it, with its stopped function and the most expensive functions first.
func TestHeavyCycleOverAnalyses(t *testing.T) {
	var all []string
	var costs []taint.FuncCost
	for i := range 12 {
		id := fmt.Sprintf("example.org/p.F%02d", i)
		all = append(all, id)
		costs = append(costs, taint.FuncCost{Func: id, Dep: true, Adds: int64(i + 1)})
	}
	var h HeavyCosts
	h.Add(costs, []taint.Cycle{{Funcs: all, Deps: 12}}, []CutFunction{{Func: all[0], Limit: "budget"}})
	h.Add(costs[1:], []taint.Cycle{{Funcs: all[1:], Deps: 11}}, nil)
	var cycles []*HeavyRow
	for _, r := range h.Rows(nil, func(id string) bool { return id == all[3] }) {
		if r.Kind == heavyCycle {
			cycles = append(cycles, r)
		}
	}
	if len(cycles) != 1 {
		t.Fatalf("%d cycle rows", len(cycles))
	}
	c := cycles[0]
	if c.Functions != 12 || c.Adds != 78 || !c.Cut || !c.HasModel || !c.Dependency {
		t.Errorf("%+v", c)
	}
	if len(c.Top) != heavyCycleTop || c.Top[0].Symbol != all[11] || c.Top[9].Symbol != all[2] {
		t.Errorf("top %d rows", len(c.Top))
	}
}
