package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// payloadStep is the step of the content of an Option that a Rust function reads (`for x in v`, `if let Some(x) = v.first()`).
const payloadStep = "/Some.0"

// The models of the std calls that give an Option (`next`, `first`, `get`) write what the argument holds into the result as a
// whole, and the caller of a function that reads such an Option puts the argument's data below a container's elements (`*/[]`,
// `*/[0]`), not at the content of an Option: so when the summary of the callee says "the parameter, below its Option's content"
// and the caller's argument holds data of a source only elsewhere, the expansion is empty and the flow is gone with no trace.
// notePayloadEmpty records that, in the application of a summary (expandMemo is set only then), when the argument does hold data
// of a source: payloadEmptyNote then puts the note on the call.
func (s *state) notePayloadEmpty(e Elem, ep string, locs []Loc) {
	if s.expandMemo == nil || s.payloadEmpty != 0 || !strings.Contains(ep, payloadStep) || s.inDep() {
		return
	}
	// the data that the read can be about is below the same Option's holder as the read (`/a` of `/a/Some.0`): data of a source in
	// a field that the callee does not read (`/b`) is not what the read missed
	holder := ep[:strings.Index(ep, payloadStep)]
	for _, l := range locs {
		for _, f := range s.collect(l) {
			if f.E.Kind == Real && !f.E.unchecked() && underPath(f.Rel, holder) {
				s.payloadEmpty = int(e.Param) + 1
				return
			}
		}
	}
}

// payloadEmptyNote makes the note of the call whose application found a parameter's data empty at the content of an Option
// (notePayloadEmpty). It is a model_approximation: the models of the calls that read the Option say nothing there, so the flow that
// the callee has from that parameter is not followed.
func (s *state) payloadEmptyNote(cc *callCtx, fn *sg.Func) {
	if s.payloadEmpty == 0 {
		return
	}
	i := s.payloadEmpty - 1
	s.payloadEmpty = 0
	s.newNote(cc.in, KindModelApproximation, "payload_read_empty: the data passed as "+paramPhrase(fn, i)+" of "+s.eng.funcID(fn)+" is read through the content of an Option (`for`, `first`, `get`, `next`) there, where the models of those calls hold nothing: the flow past that read is not followed", s.eng.funcID(fn))
}

// underPath says whether the path p is the path base or below it (at a step boundary).
func underPath(p, base string) bool {
	return base == "" || p == base || strings.HasPrefix(p, base+"/")
}
