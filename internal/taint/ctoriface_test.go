package taint

import "testing"

// A write through the interface that a function hands back reaches what the caller put in (testdata/go/cases/ctoriface).
// What is reported for an object that only the other type of the result holds, and what a method makes, are noted.
func TestWriteThroughAnInterfaceThatAConstructorReturns(t *testing.T) {
	checkCase(t, "ctoriface")
	res, _ := runCase(t, "ctoriface")
	for _, f := range res.Findings {
		if len(f.Uncertainties) == 0 {
			t.Errorf("no note on the finding at line %d", f.Sink.Position.Line)
		}
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && u.Detail == unfollowedDetail && u.Func == "example.com/cases/cases/ctoriface.byMethod" {
			return
		}
	}
	t.Error("no alias_unfollowed note at the call of the method that returns an interface")
}
