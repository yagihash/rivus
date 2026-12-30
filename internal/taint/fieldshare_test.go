package taint

import (
	"strings"
	"testing"
)

// The pointer that a function takes from a field of one parameter into a field of another is shared by the caller's two
// objects. Every such flow goes through the approximation of the pointers held in cells, and says so.
func TestFieldSharedByParameters(t *testing.T) {
	checkCase(t, "fieldshare")
	res, _ := runCase(t, "fieldshare")
	for _, f := range res.Findings {
		noted := false
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == KindPointerAlias
		}
		if !noted {
			t.Errorf("the flow to line %d has no pointer_alias note", f.Sink.Position.Line)
		}
	}
	// fill has more aliases than a summary holds: what was left out is said
	cut := false
	for _, u := range res.Uncertainties {
		cut = cut || u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "alias_limit")
	}
	if !cut {
		t.Errorf("no alias_limit record")
	}
}
