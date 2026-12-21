package taint

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/runsite"
)

// readRunSites reads where the bodies of Dart generators run (runsite.HandedOn), once at the end of Run: the graph is changed
// after it (FuncValues().Apply). It leaves e.runSites nil for a program with no Dart function or no path in any finding: no path has a hop to move.
func (e *Engine) readRunSites(findings []*Finding) {
	if !hasPaths(findings) {
		return
	}
	for _, f := range e.prog.Funcs {
		if ir.LangOf(ir.FuncID(f.ID)) == ir.LangDart {
			e.runSites = runsite.NewHandedOn(e.prog, e.rules)
			return
		}
	}
}

func hasPaths(findings []*Finding) bool {
	for i := range findings {
		if len(findings[i].Paths) > 0 {
			return true
		}
	}
	return false
}

// pathAtRunSites is the steps of a path with the hops of the calls of generators put at their run sites (atRunSite).
func (e *Engine) pathAtRunSites(steps []Step) ([]Step, bool) {
	if e.runSites == nil || !hasDartCall(steps) {
		return steps, false
	}
	return atRunSite(e.runSites, steps)
}

func hasDartCall(steps []Step) bool {
	for _, s := range steps {
		if s.Call != "" && ir.LangOf(ir.FuncID(s.Func)) == ir.LangDart {
			return true
		}
	}
	return false
}

// runSiteLookup is what the path of a finding asks of runsite.HandedOn.
type runSiteLookup interface {
	Deferred(fn string, pos ir.Position) bool
	Loop(loopFn, fn string, pos ir.Position, callee string) (ir.Position, bool)
}

// atRunSite puts the hops of a path where the call graph has the edge, for the call of a Dart generator that has no line in the
// graph (the body runs where a loop, or an `await for`, runs it): when the loop is in the function of the call, the hop is
// shown at the loop. For a `yield* inner(v)` in a sync* generator that loops run (runsite.HandedOn): the body of inner runs in the loop
// that iterates the outer generator, so the hop "outer calls inner" is shown as "the loop calls inner", at the loop, and the
// steps of outer between the return of inner and the return of outer (they copy what inner gave into outer's own result) are
// left out: outer's body does not run at its call. This is done only when those steps end at outer's return; otherwise (a sink
// in outer, say) the path stays as it is, so that no step of interest is lost. After the left-out range the path goes on in
// the consumer's loop: there is no step of the return of outer, the loop that takes what the iterator gave follows implicitly.
// Only the steps change: the findings, their ids and their fingerprints (computed from the call chain) stay.
func atRunSite(h runSiteLookup, steps []Step) ([]Step, bool) {
	var out []Step
	changed := false
	// madeAt: the place of a call as the graph has it, for a hop that was moved to its loop (its Position is then the loop's)
	madeAt := map[int]ir.Position{}
	for i := 0; i < len(steps); i++ {
		s := steps[i]
		callee := s.Call
		if callee == "" || callee == s.Func || !h.Deferred(s.Func, s.Position) {
			out = append(out, s)
			continue
		}
		// the loop that runs the body is in the function that makes the call (`for (x in gen())`, `await for (x in gen())`, or a
		// local that the loop reads): the hop stays where it is, at the place of the loop
		if loop, ok := h.Loop(s.Func, s.Func, s.Position, callee); ok {
			moved := s
			moved.Position = loop
			moved.Snippet = ""
			madeAt[len(out)] = s.Position
			out = append(out, moved)
			changed = true
			continue
		}
		// the generator that holds the yield* was called (and its body run) by a loop of the consumer: the step before that
		consumer := ""
		var consumerCall ir.Position
		for p := len(out) - 1; p >= 0; p-- {
			if out[p].Call == s.Func && out[p].Func != s.Func {
				consumer, consumerCall = out[p].Func, out[p].Position
				if at, ok := madeAt[p]; ok {
					consumerCall = at
				}
				break
			}
		}
		// the loop is the one over the Iterable of the consumer's call of the generator (the yield* is one place, shared by every
		// loop over the generator)
		loop, ok := h.Loop(consumer, consumer, consumerCall, s.Func)
		if consumer == "" || !ok {
			out = append(out, s)
			continue
		}
		// the end of the call: the return of callee that goes back into the generator
		j := -1
		for k := i + 1; k+1 < len(steps); k++ {
			if steps[k].Returns && steps[k].Func == callee && steps[k+1].Func == s.Func {
				j = k
				break
			}
		}
		if j < 0 {
			out = append(out, s)
			continue
		}
		// what the generator does after: its own steps, up to its return into the consumer. The hop is moved only when
		// that range ends at outer's return: a range that ends in the middle of outer (a sink in it) is not given up.
		k := j + 1
		for k < len(steps) && steps[k].Func == s.Func {
			k++
		}
		if k == j+1 || !steps[k-1].Returns {
			out = append(out, s)
			continue
		}
		moved := s
		moved.Func = consumer
		moved.Position = loop
		moved.Snippet = ""
		moved.Call = "" // its Desc says more than "call <callee>" now: the search for a consumer's call does not take it, as it did not
		moved.Desc = fmt.Sprintf("%s (the body runs in this loop; yield* at %s:%d:%d)", s.Desc, s.Position.File, s.Position.Line, s.Position.Column)
		out = append(out, moved)
		out = append(out, steps[i+1:j+1]...)
		i = k - 1
		changed = true
	}
	return out, changed
}
