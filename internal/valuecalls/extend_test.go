package valuecalls

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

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

// The call is in a closure that a function returns (`wrap::{closure#0}`): one function for every closure that `wrap` made. The
// closures that the callers give to `wrap` are its candidates (and only they), each said to come through the field of the
// environment, which the caller of the closure then tells apart (TestExtendTellsTheEnvironmentOfEachCaller).
func TestExtendGivesTheClosuresOfAReturnedClosureByTheirField(t *testing.T) {
	prog := resolved(t, "extend_returned_closure.jsonl")
	c := fnCall(t, prog, "lib::wrap::{closure#0}")
	if got := ids(c); len(got) != 1 || got[0] != "app::demo::{closure#0}" {
		t.Fatalf("want the closure that app gave, got %v", got)
	}
	if c.CandEnv["app::demo::{closure#0}"] != "lib::wrap::{closure#0}.0" {
		t.Errorf("want the candidate to come through the field of the environment, got %v", c.CandEnv)
	}
}

// Two callers each make an environment with a closure of their own (`g = wrap(a)`, `g2 = wrap(b)`): each call of the closure says
// the functions that its own environment held, and not those of the other.
func TestExtendTellsTheEnvironmentOfEachCaller(t *testing.T) {
	prog := resolved(t, "extend_env_given.jsonl")
	if got := ids(fnCall(t, prog, "lib::wrap::{closure#0}")); len(got) != 2 {
		t.Fatalf("want the two closures that were given, got %v", got)
	}
	for holder, want := range map[string]string{"app::run1": "app::demo::{closure#0}", "app::run2": "app::demo::{closure#1}"} {
		var call *ir.Callee
		for _, f := range prog.Funcs {
			if string(f.ID) != holder {
				continue
			}
			for _, b := range f.Blocks {
				for i := range b.Instrs {
					if in := &b.Instrs[i]; in.Op == ir.OpCall && in.Callee.Func == "lib::wrap::{closure#0}" {
						call = in.Callee
					}
				}
			}
		}
		if call == nil {
			t.Fatalf("no call of the closure in %s", holder)
		}
		given := call.EnvGiven["lib::wrap::{closure#0}.0"]
		if len(given) != 1 || string(given[0]) != want {
			t.Errorf("%s: want the environment to hold %s, got %v", holder, want, given)
		}
	}
}
