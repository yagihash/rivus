package main

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// alignHandedOnPaths puts the hops of the paths where the call graph has the edge, for the call of a Dart generator that has no
// line in the graph (the body runs where a loop, or an `await for`, runs it): when the loop is in the function of the call, the hop is
// shown at the loop. For a `yield* inner(v)` in a sync* generator that loops run (graphdb.HandedOn): the body of inner runs in the loop that iterates the outer generator, so the
// hop "outer calls inner" is shown as "the loop calls inner", at the loop, and the steps of outer between the return of inner
// and the return of outer (they copy what inner gave into outer's own result) are left out: outer's body does not run at its
// call. Only the steps change: the findings, their ids and their fingerprints (computed from the call chain) stay.
func alignHandedOnPaths(res *taint.Result, g *sg.Program) {
	var h *graphdb.HandedOn
	for _, f := range res.Findings {
		for i := range f.Paths {
			steps := f.Paths[i].StepList()
			if !hasDartCall(steps) {
				continue
			}
			if h == nil {
				h = graphdb.NewHandedOn(g)
			}
			if out, ok := alignHandedOn(h, steps); ok {
				f.Paths[i] = taint.NewPath(out, f.Paths[i].OmittedSteps)
			}
		}
	}
}

func hasDartCall(steps []taint.Step) bool {
	for _, s := range steps {
		if strings.HasPrefix(s.Desc, "call ") && graphdb.LangOf(s.Func) == ir.LangDart {
			return true
		}
	}
	return false
}

func alignHandedOn(h *graphdb.HandedOn, steps []taint.Step) ([]taint.Step, bool) {
	var out []taint.Step
	changed := false
	for i := 0; i < len(steps); i++ {
		s := steps[i]
		callee, isCall := strings.CutPrefix(s.Desc, "call ")
		if !isCall || callee == s.Func || !h.Deferred(s.Func, s.Position) {
			out = append(out, s)
			continue
		}
		// the loop that runs the body is in the function that makes the call (`for (x in gen())`, `await for (x in gen())`, or a
		// local that the loop reads): the hop stays where it is, at the place of the loop
		if loop, ok := h.Loop(s.Func, callee); ok {
			moved := s
			moved.Position = loop
			moved.Snippet = ""
			out = append(out, moved)
			changed = true
			continue
		}
		// the generator that holds the yield* was called (and its body run) by a loop of the consumer: the step before that
		consumer := ""
		for p := len(out) - 1; p >= 0; p-- {
			if out[p].Desc == "call "+s.Func && out[p].Func != s.Func {
				consumer = out[p].Func
				break
			}
		}
		loop, ok := h.Loop(consumer, callee)
		if consumer == "" || !ok {
			out = append(out, s)
			continue
		}
		// the end of the call: the return of callee that goes back into the generator
		j := -1
		for k := i + 1; k+1 < len(steps); k++ {
			if steps[k].Desc == "return" && steps[k].Func == callee && steps[k+1].Func == s.Func {
				j = k
				break
			}
		}
		if j < 0 {
			out = append(out, s)
			continue
		}
		moved := s
		moved.Func = consumer
		moved.Position = loop
		moved.Snippet = ""
		moved.Desc = fmt.Sprintf("%s (the body runs in this loop; yield* at %s:%d:%d)", s.Desc, s.Position.File, s.Position.Line, s.Position.Column)
		out = append(out, moved)
		out = append(out, steps[i+1:j+1]...)
		// what the generator does after: its own steps, up to its return into the consumer
		k := j + 1
		for k < len(steps) && steps[k].Func == s.Func {
			k++
		}
		i = k - 1
		changed = true
	}
	return out, changed
}
