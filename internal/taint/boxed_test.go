package taint

import (
	"strings"
	"testing"
)

// A struct put into an interface by value shares what its pointers point to with the original (testdata/go/cases/boxed).
func TestStructInInterface(t *testing.T) { checkCase(t, "boxed") }

// A write through such a struct that is cut at a limit is not lost in silence (testdata/go/cases/boxedmany).
func TestStructInInterfaceMirrorLimit(t *testing.T) {
	res, _ := runCase(t, "boxedmany")
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "mirror_limit:") {
			return
		}
	}
	t.Errorf("no mirror_limit record: %d findings", len(res.Findings))
}
