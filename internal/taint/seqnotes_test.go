package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The three orders that are not followed (testdata/go/cases/seqorder) are told only on the path: the finding's own
// uncertainties carry container_element_imprecision or concurrency where the flow goes through them, and the uncertainties
// of the whole program carry no note made from the shape of a function alone. The default options are used.
func TestSequenceUncertainties(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	got := map[string][]string{}
	hasFinding := map[string]bool{}
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, "seqorder.") {
			continue
		}
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		hasFinding[name] = true
		for _, u := range slices.Concat(f.Uncertainties, f.ReferenceNotes) { // concurrency is a reference note
			if u.Kind == KindContainerImprecision || u.Kind == KindConcurrency {
				got[name] = append(got[name], u.Kind)
			}
		}
	}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Func, "seqorder.") && (strings.HasPrefix(u.Detail, "range_write:") ||
			strings.HasPrefix(u.Detail, "defer_in_loop:") || strings.HasPrefix(u.Detail, "channel_order:")) {
			t.Errorf("%s: a note of the whole program made from the shape of the function: %s", u.Func, u.Detail)
		}
	}
	// the notes on the path are made by the reads, the writes and the channel operations on it, not by the shape of the function,
	// so a flow that goes through one of the U shapes has the note; so does an N flow that is not decided to be N here (a range
	// over a slice, a channel with more than one send). What the N cases of the shapes that close in one function pin is
	// that the note is gone (below), and what the whole program lists is above: it holds nothing for any of them.
	want := map[string]string{
		"RangeSliceU": KindContainerImprecision, "RangeArrayPtrU": KindContainerImprecision,
		"RangeWriteNextU": KindContainerImprecision, "RangeArrayPtrWriteNextU": KindContainerImprecision,
		"ChanTwoU": KindConcurrency, "ChanBranchU": KindConcurrency, "ChanLoopU": KindConcurrency, "ChanRecvLoopU": KindConcurrency,
		"ChanTwoRecvU": KindConcurrency, "ChanSelectTwoU": KindConcurrency,
		// the channel is given to another function: the sends are counted across them (seqchan.go); a second send, a send in a
		// loop, a second goroutine, a closure that is called twice, a channel that is given back and a recursion stay
		"ChanGoTwoSendsU": KindConcurrency, "ChanCallTwoSendsU": KindConcurrency, "ChanGoLoopSendU": KindConcurrency,
		"ChanTwoGoroutinesU": KindConcurrency, "ChanGoInLoopU": KindConcurrency, "ChanClosureTwiceU": KindConcurrency,
		// the sink is in the goroutine, and the caller writes the variable it reads after the `go`
		"ChanCaptureWrittenLaterU$1": KindConcurrency,
		"ChanReturnedU":              KindConcurrency, "ChanRecursiveU": KindConcurrency,
		// a send after the receive and a send in the other branch are N, but they are not told apart from a second send here
		"ChanAfterN": KindConcurrency, "ChanOtherBranchN": KindConcurrency,
		// a slice: the loop is not looked into
		"RangeOtherN": KindContainerImprecision, "RangeNoWriteN": KindContainerImprecision,
	}
	for n, k := range want {
		found := false
		for _, g := range got[n] {
			found = found || g == k
		}
		if !found {
			t.Errorf("%s: no %s note on the finding (got: %v)", n, k, got[n])
		}
	}
	// the N shapes that close in one function: the finding is there and has no note of the order
	for _, n := range []string{"RangeArrayValueN", "RangeNamedArrayN", "ChanNamedOneN", "ChanOneN", "ChanOtherN", "ChanSelectN", "ChanRangeN",
		"ChanGoArgsN", "ChanGoCaptureN", "ChanCallN", "ChanHandoffN", "ChanNestedN", "ChanSharedFuncN"} {
		if !hasFinding[n] {
			t.Errorf("%s: no finding: the case has a flow", n)
		}
		if len(got[n]) != 0 {
			t.Errorf("%s: a note of the order on a flow that does not depend on it: %v", n, got[n])
		}
	}
	// DeferLoopU has no sink and RangeIntU is a number (taint of numbers is off by default): no finding, so nothing to carry a note
	for _, n := range []string{"DeferLoopU", "RangeIntU"} {
		if len(got[n]) != 0 {
			t.Errorf("%s: a note on a finding where the case has no flow: %v", n, got[n])
		}
	}
	if len(res.Findings) == 0 {
		t.Error("no finding: the cases have flows")
	}
}

// A package variable that the callee of a `go` writes and the caller reads gets no `concurrency` note: the write is made by the
// callee's summary at the call, and the note of the `go` is on the effects that the call carries into the caller's locals, not
// on a package variable. The read carries a `global_var` note that lists the writers (the callee among them), which is what says
// that the writer is another goroutine's work; a `concurrency` note on it would change the notes of findings, which is a change of
// the analysis, not a check. This pins the state as it is.
func TestGlobalWrittenByGoCalleeHasGlobalNote(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	found := false
	for _, f := range res.Findings {
		if !strings.HasSuffix(f.Sink.Func, ".GlobalGoU") {
			continue
		}
		found = true
		var kinds []string
		for _, u := range f.Uncertainties {
			kinds = append(kinds, u.Kind)
			if u.Kind == KindConcurrency {
				t.Errorf("GlobalGoU: a concurrency note is there now: update this test and the doc")
			}
		}
		for _, u := range f.ReferenceNotes {
			if u.Kind == KindConcurrency {
				t.Errorf("GlobalGoU: a concurrency note is there now: update this test and the doc")
			}
		}
		if !slices.Contains(kinds, KindGlobalVar) {
			t.Errorf("GlobalGoU: no global_var note (got: %v)", kinds)
		}
	}
	if !found {
		t.Error("GlobalGoU: no finding")
	}
}

// A `go` statement's note is taken off where the sink reads a copy that the statement made (gocopied.go): a string, or the
// element of a channel (the judgement does not look at how many sends there are); it stays where the value is shared across the goroutine boundary.
func TestGoNoteOffForCopies(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	found := map[string]bool{}
	concurrency := map[string]bool{}
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, "seqorder.") {
			continue
		}
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		found[name] = true
		for _, u := range f.ReferenceNotes {
			if u.Kind == KindConcurrency {
				concurrency[name] = true
			}
		}
	}
	for _, n := range []string{"copyA", "copyC", "copyL"} {
		if !found[n] {
			t.Errorf("%s: no finding", n)
		} else if concurrency[n] {
			t.Errorf("%s: a copied argument still has the note of the go statement", n)
		}
	}
	for _, n := range []string{"GoKeepD", "GoKeepE", "GoKeepF", "keepG", "keepH", "keepI", "keepK", "GoKeepB$1"} {
		if !found[n] {
			t.Errorf("%s: no finding", n)
		} else if !concurrency[n] {
			t.Errorf("%s: no note of the go statement", n)
		}
	}
	if found["copyJ"] {
		t.Errorf("copyJ: a finding for a value written after the go statement")
	}
}
