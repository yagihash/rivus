package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/testutil"
)

// chanSendSets counts the sends to a channel across the functions it is given to (seqchan.go): for each channel made in a
// function of testdata/go/cases/seqorder, the number of sends per channel, or -1 where it is not decided. Nothing is read
// from the analysis: the same in every run.
func TestChanSendSets(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	// the sends of each channel made in the function, in the order of the allocs ([]int{-1}: not decided; a send in a loop counts as 10)
	want := map[string][]int{
		"ChanGoArgsN": {1}, "ChanGoCaptureN": {1}, "ChanCallN": {1}, "ChanHandoffN": {1, 1}, "ChanNestedN": {1},
		"ChanSharedFuncN": {1, 1},
		"ChanGoTwoSendsU": {2}, "ChanCallTwoSendsU": {2}, "ChanGoLoopSendU": {11}, "ChanTwoGoroutinesU": {-1},
		"ChanGoInLoopU": {-1}, "ChanClosureTwiceU": {-1}, "ChanStoredU": {-1},
		"ChanIfaceU": {-1}, "ChanRecursiveU": {-1},
		// the channels that the cases of one function share are as before
		"ChanOneN": {1}, "ChanTwoU": {2}, "ChanOtherN": {1, 2}, "ChanLoopU": {11},
	}
	seen := map[string]bool{}
	for _, fn := range e.prog.Funcs {
		name := fn.Symbol
		for i := len(name) - 1; i >= 0; i-- {
			if name[i] == '.' {
				name = name[i+1:]
				break
			}
		}
		w, ok := want[name]
		if !ok || fn.Dep {
			continue
		}
		seen[name] = true
		var got []int
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpAlloc || len(in.Dsts) != 1 || !isChanType(in.Dsts[0]) {
					continue
				}
				sets, ok := e.chanSendSets(in.Dsts[0])
				if !ok {
					got = append(got, -1)
					continue
				}
				n := 0
				for _, s := range sets {
					for _, send := range s {
						n++
						if inLoop(send.Block) {
							n += 10
						}
					}
				}
				got = append(got, n)
			}
		}
		if len(got) != len(w) {
			t.Errorf("%s: %v, want %v", name, got, w)
			continue
		}
		for i := range w {
			if got[i] != w[i] {
				t.Errorf("%s: channel %d has %d sends, want %d (all: %v)", name, i, got[i], w[i], got)
			}
		}
	}
	for n := range want {
		if !seen[n] {
			t.Errorf("%s: no such function in the cases", n)
		}
	}
}

// A parameter or a captured value is followed back to the channels that can be there; a function that is called in a way
// that is not seen, or that is given a channel that is not made by `make`, is not decided.
func TestChanSendSetsFromParams(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	want := map[string]bool{"sendOnly": false, // also called with a channel that is stored or given back
		"sendN":    true,
		"recvOnly": true, "relay": true, "sendTwice": true, "recurse": false, "makeChan": false}
	seen := map[string]bool{}
	for _, fn := range e.prog.Funcs {
		name := fn.Symbol
		for i := len(name) - 1; i >= 0; i-- {
			if name[i] == '.' {
				name = name[i+1:]
				break
			}
		}
		decided, ok := want[name]
		if !ok || fn.Dep || len(fn.Params) == 0 {
			continue
		}
		seen[name] = true
		_, got := e.chanSendSets(fn.Params[0])
		if got != decided {
			t.Errorf("%s: decided %v, want %v", name, got, decided)
		}
	}
	for n := range want {
		if n != "makeChan" && !seen[n] {
			t.Errorf("%s: not found", n)
		}
	}
}

// The roots of the notes of the order of a finding (the channel made in the function, a parameter of the function it is given
// to, the variable that a closure captured) are followed back to the channels made by `make`, and their sends are counted.
// The N cases have one send for each channel, not in a loop; for each U case, one of the marks is not decided or has more.
func TestChanSendSetsOfMarks(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	res := e.Run()
	alone := map[string]bool{} // the case has a mark whose channel has more than one send, or is not decided
	marks := map[string]int{}
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, "seqorder.Chan") {
			continue
		}
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		for _, u := range f.Uncertainties {
			if u.seq == nil || u.seq.root.V == nil {
				continue
			}
			marks[name]++
			sets, ok := e.chanSendSets(u.seq.root.V)
			if !ok || !oneSendEach(sets) {
				alone[name] = true
			}
		}
	}
	for _, n := range []string{"ChanGoArgsN", "ChanGoCaptureN", "ChanCallN", "ChanHandoffN", "ChanNestedN", "ChanSharedFuncN"} {
		if marks[n] == 0 {
			t.Errorf("%s: no mark", n)
		}
		if alone[n] {
			t.Errorf("%s: a channel that has one send is not decided to", n)
		}
	}
	for _, n := range []string{"ChanGoTwoSendsU", "ChanCallTwoSendsU", "ChanGoLoopSendU", "ChanTwoGoroutinesU", "ChanGoInLoopU",
		"ChanClosureTwiceU", "ChanReturnedU", "ChanRecursiveU"} {
		if marks[n] == 0 {
			t.Errorf("%s: no mark", n)
		}
		if !alone[n] {
			t.Errorf("%s: every channel is decided to have one send", n)
		}
	}
}
