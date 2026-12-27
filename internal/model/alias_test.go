package model

import (
	"strings"
	"testing"
)

// A function has one argument that its result is the same storage as. A model that says two,
// or two models of one symbol that say one each, would have one of them win without a word.
func TestAliasIsOnePerFunction(t *testing.T) {
	flow := func(from string) Flow { return Flow{From: from, To: "result", Alias: true} }
	prop := func(sym string, flows ...Flow) Propagator { return Propagator{Symbol: sym, Flows: flows} }
	set := func(name string, props ...Propagator) RuleSet { return RuleSet{Name: name, Propagators: props} }

	_, err := Build(set("t@1", prop("f", flow("arg0"), flow("arg1"))), "test.yaml", false)
	if err == nil || !strings.Contains(err.Error(), "at most one flow with alias") {
		t.Errorf("two alias flows in one model: %v", err)
	}

	_, err = Build(set("t@1", prop("f", flow("arg0")), prop("f", flow("arg1"))), "test.yaml", false)
	if err == nil || !strings.Contains(err.Error(), "has another model with an alias flow") {
		t.Errorf("two models of one symbol in one set: %v", err)
	}

	// what one set says does not clash with another set's other symbols, and an alias beside plain flows is fine
	a := built(t, "test.yaml", set("a@1", prop("f", flow("arg0"), Flow{From: "args", To: "result"})))
	b := built(t, "test.yaml", set("b@1", prop("g", flow("arg0"))))
	if err := Merge(a, b).Validate(); err != nil {
		t.Errorf("different symbols: %v", err)
	}

	// the same symbol in two sets (the built-in models and a project's): only the merged rules show it
	c := built(t, "test.yaml", set("c@1", prop("f", flow("arg1"))))
	if err := Merge(a, c).Validate(); err == nil || !strings.Contains(err.Error(), "more than one model has an alias flow") {
		t.Errorf("one symbol in two sets: %v", err)
	}
}
