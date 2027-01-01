package taint

import (
	"slices"
	"strings"
	"testing"
)

// A deferred call runs when the function returns: it reads what is written after its statement too.
func TestDeferredCallReadsLaterWrites(t *testing.T) { checkCase(t, "deferread") }

// A value that a deferred call reads only where something panics before the overwrite says possible_panic; one that a return,
// a panic statement or the lack of an overwrite leaves there does not.
func TestDeferredCallNotesPossiblePanic(t *testing.T) {
	// by the function that the finding's sink is in, without the "$1" of a closure
	noted := map[string]bool{
		// exit.go: everything that may panic
		"CallF": true, "IndexF": true, "NilPointerF": true, "DivideF": true, "AssertF": true, "ReceiveF": true, "CompareF": true,
		"SliceF": true,
		// panicnote.go
		"CallBetweenN": true, "heldParam": true, "sinkIt": true, "ReadGlobalN": true, "ShapeOneCellN": true,
	}
	// left by a return or a panic statement, or never overwritten
	unnoted := []string{"NoOverwriteF", "ReturnF", "OneBranchF", "CallAndReturnN", "PanicStatementN", "NeverOverwrittenN",
		"returnedParam", "TwoCellsN", "ShapeTwoCellsN"}
	res, _ := runCase(t, "deferread")
	seen := map[string]bool{}
	for _, f := range res.Findings {
		name := f.Sink.Func[strings.LastIndexByte(f.Sink.Func, '.')+1:]
		name, _, _ = strings.Cut(name, "$")
		seen[name] = true
		has := hasKind(f.Uncertainties, KindPossiblePanic)
		if has != noted[name] && (noted[name] || slices.Contains(unnoted, name)) {
			t.Errorf("%s:%d (%s): possible_panic = %v, want %v", f.Sink.Position.File, f.Sink.Position.Line, name, has, noted[name])
		}
	}
	for name := range noted {
		if !seen[name] {
			t.Errorf("%s: no finding", name)
		}
	}
	for _, name := range unnoted {
		if !seen[name] {
			t.Errorf("%s: no finding", name)
		}
	}
}

// A deferred closure does not see what a call deferred before it writes: that call runs after it.
func TestDeferredCallsRunInReverseOrder(t *testing.T) { checkCase(t, "deferorder") }
