package taint

import "testing"

func envGuard(id string) Guard {
	g := Guard{Func: "lib::wrap::{closure#0}", Params: []int{0}, Polarity: true, disp: &dispatchSpec{env: "f", ids: []string{id}}}
	g.k = g.computeKey()
	return g
}

// The flows of one call through two candidates, under the guards "the environment held a" and "held b", are one flow under
// "held a or b": the caller that knows what its environment held keeps it for either, and drops it for any other.
func TestOrGuardsJoinsTheFunctionsOfAnEnvironment(t *testing.T) {
	got, ok := orGuards([]Guard{envGuard("b")}, []Guard{envGuard("a")})
	if !ok || len(got) != 1 || len(got[0].disp.ids) != 2 || got[0].disp.ids[0] != "a" || got[0].disp.ids[1] != "b" {
		t.Fatalf("want one guard for a and b, got %v (%v)", got, ok)
	}
	again, ok := orGuards(got, []Guard{envGuard("a")})
	if !ok || !sameGuards(again, got) {
		t.Errorf("joining what is held again must not change the guard: %v", again)
	}
}

// Guards that are not the same kind of condition are not joined: nothing describes the flow, and the caller drops them.
func TestOrGuardsLeavesOtherGuards(t *testing.T) {
	if got, ok := orGuards([]Guard{envGuard("a")}, nil); ok || got != nil {
		t.Errorf("a flow with no guard and one with a guard must not be joined: %v", got)
	}
	other := envGuard("b")
	other.disp.env = "g"
	if got, ok := orGuards([]Guard{envGuard("a")}, []Guard{other}); ok || got != nil {
		t.Errorf("guards on two fields must not be joined: %v", got)
	}
}

// Two candidates of one call put the same element into a cell: the hops differ only in the function the environment held, and are
// one hop for either. When they came from different places, the guards of their chains differ too, and one guard does not tell
// them: they are not joined (the element is left unguarded).
func TestOrHopJoinsOnlyHopsFromTheSamePlace(t *testing.T) {
	from := ref{}
	other := ref{}
	other.Loc.Path = "x"
	mk := func(id string, f *ref) *why {
		w := &why{from: f}
		w.setGuards([]Guard{envGuard(id)})
		return w
	}
	if gs, ok := orHop(mk("a", &from), mk("b", &from)); !ok || len(gs) != 1 || len(gs[0].disp.ids) != 2 {
		t.Errorf("hops from the same place must join: %v %v", gs, ok)
	}
	if gs, ok := orHop(mk("a", &from), mk("b", &other)); ok || gs != nil {
		t.Errorf("hops from different places must not join: %v %v", gs, ok)
	}
	if gs, ok := orHop(mk("a", &from), mk("a", &from)); ok || gs != nil {
		t.Errorf("the same guards are not a join: %v %v", gs, ok)
	}
}
