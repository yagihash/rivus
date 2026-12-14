package valuecalls

import "testing"

// The extractor lists the closures of the crate it reads, so a closure that the project gives to a function of another crate is
// not a candidate of the call in that function. The callers that are read say which closures were given.

// `lib::home(f, s)` calls `f(s)`; `app::demo` gives it a closure of its own crate: that closure is the candidate. The closure of
// `lib::demo`, which is of the crate of the call, is not added (the extractor lists those).
func TestExtendGivesTheClosureOfAnotherCrate(t *testing.T) {
	prog := resolved(t, "extend_other_crate.jsonl")
	got := ids(fnCall(t, prog, "lib::home"))
	if len(got) != 1 || got[0] != "app::demo::{closure#0}" {
		t.Errorf("want the closure that app gave, got %v", got)
	}
	if prog.Narrowing == nil || prog.Narrowing.Extended != 1 {
		t.Errorf("want one call extended, got %+v", prog.Narrowing)
	}
}

// The call is in a closure that a function returns (`wrap_fn::{closure#0}`): one function for every closure that `wrap` made, so
// the closures given to `wrap` are not told apart per closure made, and none is added.
func TestExtendLeavesTheCallOfAReturnedClosure(t *testing.T) {
	prog := resolved(t, "extend_returned_closure.jsonl")
	if got := ids(fnCall(t, prog, "lib::wrap::{closure#0}")); len(got) != 0 {
		t.Errorf("want no candidate, got %v", got)
	}
}
