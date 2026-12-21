package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// fakeRunSites knows one deferred call, and a loop of the consumer for each place of that call.
type fakeRunSites struct {
	deferredAt ir.Position
	loops      map[int]ir.Position // by the offset of the consumer's call of outer
}

func (f fakeRunSites) Deferred(fn string, pos ir.Position) bool {
	return fn == "O" && pos.Offset == f.deferredAt.Offset
}

func (f fakeRunSites) Loop(loopFn, fn string, pos ir.Position, callee string) (ir.Position, bool) {
	if loopFn != "C" || fn != "C" || callee != "O" {
		return ir.Position{}, false
	}
	p, ok := f.loops[pos.Offset]
	return p, ok
}

func handedOnPath(tail ...Step) []Step {
	call := ir.Position{File: "a.dart", Line: 5, Offset: 50}
	return append([]Step{
		{Func: "C", Desc: "call O", Call: "O", Position: ir.Position{File: "a.dart", Line: 9, Offset: 90}},
		{Func: "O", Desc: "call I", Call: "I", Position: call},
		{Func: "I", Desc: "yield"},
		{Func: "I", Desc: "return", Returns: true},
	}, tail...)
}

// The hop "outer calls inner" moves to the loop only when what outer does after inner's return ends at outer's return: a sink of
// outer in that range stays in the path.
func TestAtRunSiteKeepsSinkOfOuter(t *testing.T) {
	t.Parallel()
	loop := ir.Position{File: "a.dart", Line: 9, Offset: 80}
	h := fakeRunSites{deferredAt: ir.Position{Offset: 50}, loops: map[int]ir.Position{90: loop}}

	toReturn := handedOnPath(Step{Func: "O", Desc: "copy"}, Step{Func: "O", Desc: "return", Returns: true}, Step{Func: "C", Desc: "sink"})
	out, ok := atRunSite(h, toReturn)
	if !ok {
		t.Fatal("a range that ends at outer's return was not moved")
	}
	if len(out) != 5 || out[1].Func != "C" || out[1].Position != loop || out[len(out)-1].Desc != "sink" {
		t.Errorf("moved path: %+v", out)
	}

	withSink := handedOnPath(Step{Func: "O", Desc: "copy"}, Step{Func: "O", Desc: "sink"})
	out, ok = atRunSite(h, withSink)
	if ok || len(out) != len(withSink) {
		t.Fatalf("a range that ends in a sink of outer was changed: ok=%v %+v", ok, out)
	}
	for i := range out {
		if out[i].Desc != withSink[i].Desc || out[i].Func != withSink[i].Func {
			t.Errorf("step %d changed: %+v", i, out[i])
		}
	}
}

// Two loops over the same generator: the hop goes to the loop of its own call.
func TestAtRunSitePicksLoopOfTheCall(t *testing.T) {
	t.Parallel()
	first := ir.Position{File: "a.dart", Line: 20, Offset: 200}
	second := ir.Position{File: "a.dart", Line: 24, Offset: 240}
	h := fakeRunSites{deferredAt: ir.Position{Offset: 50}, loops: map[int]ir.Position{90: second, 10: first}}
	steps := handedOnPath(Step{Func: "O", Desc: "return", Returns: true})
	out, ok := atRunSite(h, steps)
	if !ok || out[1].Position != second {
		t.Errorf("the hop is not at the loop of its call: %v %+v", ok, out)
	}
}

// A yield* whose generator is itself reached through a hop that was moved to a loop: the moved hop has no Call, so the search
// for the consumer of the next generator skips it and the path is left as it is.
func TestAtRunSiteNestedYieldStarKeepsMovedHopOutOfConsumerSearch(t *testing.T) {
	t.Parallel()
	loop := ir.Position{File: "a.dart", Line: 9, Offset: 80}
	h := fakeRunSites{deferredAt: ir.Position{Offset: 50}, loops: map[int]ir.Position{90: loop}}
	steps := handedOnPath(Step{Func: "O", Desc: "return", Returns: true})
	out, ok := atRunSite(h, steps)
	if !ok {
		t.Fatal("the first yield* was not moved")
	}
	if out[1].Call != "" || out[1].Func != "C" {
		t.Fatalf("moved hop: %+v", out[1])
	}
	// a second generator J yields* from the moved hop's callee I: its consumer would have to be found among the steps before it
	nested := append(append([]Step{}, out[:2]...), Step{Func: "I", Desc: "call J", Call: "J", Position: ir.Position{File: "a.dart", Line: 5, Offset: 50}})
	again, ok := atRunSite(h, nested)
	if ok || len(again) != len(nested) {
		t.Fatalf("a nested yield* found the moved hop as its consumer: ok=%v %+v", ok, again)
	}
	for i := range again {
		if again[i].Func != nested[i].Func || again[i].Call != nested[i].Call {
			t.Errorf("step %d changed: %+v", i, again[i])
		}
	}
}
