package report

import (
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

func TestFunctionsCutNamesTheFunctionThePackageAndHowToAvoidIt(t *testing.T) {
	if FunctionsCutFrom(CutFunctionsOf(nil)) != nil {
		t.Fatal("nothing cut: no entry")
	}
	us := []*taint.Uncertainty{
		{Kind: taint.KindDepthLimit, Detail: "budget: more than 5 elements", Func: "github.com/x/validator/v10.(*validate).traverseField", Dependency: true},
		{Kind: taint.KindDepthLimit, Detail: "func_timeout: slow", Func: "example.com/app.Handle"},
		{Kind: taint.KindDepthLimit, Detail: "the time limit was reached"},
		{Kind: taint.KindRecursionApproximation, Detail: "budget: not this kind", Func: "example.com/app.Other"},
	}
	got := FunctionsCutFrom(CutFunctionsOf(us))
	if got == nil || got.Functions != 2 || got.Project != 1 || got.Dependencies != 1 || len(got.Top) != 2 {
		t.Fatalf("got %+v", got)
	}
	if c := got.Top[0]; c.Func != "example.com/app.Handle" || c.Limit != "func_timeout" || c.AvoidWith != "" || c.Dependency {
		t.Errorf("the project's function first, no advice for it: %+v", c)
	}
	c := got.Top[1]
	if c.Limit != "budget" || !c.Dependency || c.Package != taint.UnitOf(c.Func) || c.Package == "" || c.AvoidWith != "-body-replaced "+c.Package {
		t.Errorf("a dependency's function: %+v", c)
	}
}
