package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// fakeHandedOn knows one deferred call, and a loop of the consumer for each place of that call.
type fakeHandedOn struct {
	deferredAt ir.Position
	loops      map[int]ir.Position // by the offset of the consumer's call of outer
}

func (f fakeHandedOn) Deferred(fn string, pos ir.Position) bool {
	return fn == "O" && pos.Offset == f.deferredAt.Offset
}

func (f fakeHandedOn) Loop(loopFn, fn string, pos ir.Position, callee string) (ir.Position, bool) {
	if loopFn != "C" || fn != "C" || callee != "O" {
		return ir.Position{}, false
	}
	p, ok := f.loops[pos.Offset]
	return p, ok
}

func handedOnPath(tail ...taint.Step) []taint.Step {
	call := ir.Position{File: "a.dart", Line: 5, Offset: 50}
	return append([]taint.Step{
		{Func: "C", Desc: "call O", Call: "O", Position: ir.Position{File: "a.dart", Line: 9, Offset: 90}},
		{Func: "O", Desc: "call I", Call: "I", Position: call},
		{Func: "I", Desc: "yield"},
		{Func: "I", Desc: "return", Returns: true},
	}, tail...)
}

// The hop "outer calls inner" moves to the loop only when what outer does after inner's return ends at outer's return: a sink of
// outer in that range stays in the path.
func TestAlignHandedOnKeepsSinkOfOuter(t *testing.T) {
	t.Parallel()
	loop := ir.Position{File: "a.dart", Line: 9, Offset: 80}
	h := fakeHandedOn{deferredAt: ir.Position{Offset: 50}, loops: map[int]ir.Position{90: loop}}

	toReturn := handedOnPath(taint.Step{Func: "O", Desc: "copy"}, taint.Step{Func: "O", Desc: "return", Returns: true}, taint.Step{Func: "C", Desc: "sink"})
	out, ok := alignHandedOn(h, toReturn)
	if !ok {
		t.Fatal("a range that ends at outer's return was not moved")
	}
	if len(out) != 5 || out[1].Func != "C" || out[1].Position != loop || out[len(out)-1].Desc != "sink" {
		t.Errorf("moved path: %+v", out)
	}

	withSink := handedOnPath(taint.Step{Func: "O", Desc: "copy"}, taint.Step{Func: "O", Desc: "sink"})
	out, ok = alignHandedOn(h, withSink)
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
func TestAlignHandedOnPicksLoopOfTheCall(t *testing.T) {
	t.Parallel()
	first := ir.Position{File: "a.dart", Line: 20, Offset: 200}
	second := ir.Position{File: "a.dart", Line: 24, Offset: 240}
	h := fakeHandedOn{deferredAt: ir.Position{Offset: 50}, loops: map[int]ir.Position{90: second, 10: first}}
	steps := handedOnPath(taint.Step{Func: "O", Desc: "return", Returns: true})
	out, ok := alignHandedOn(h, steps)
	if !ok || out[1].Position != second {
		t.Errorf("the hop is not at the loop of its call: %v %+v", ok, out)
	}
}
