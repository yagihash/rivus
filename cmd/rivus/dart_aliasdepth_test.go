package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A place that a callee's summary gives as holding a pointer to another parameter is left out when it is too many
// steps deep, and the report says so; one within the limit still carries a later write.
func TestDartAliasDepth(t *testing.T) {
	res := dartFixture(t, "aliasdepth").analyze(t, nil)
	if !sinkFuncs(res)["nearF"] {
		t.Errorf("the flow through a place 9 steps deep is not found")
	}
	said := false
	for _, u := range res.Uncertainties {
		said = said || u.Kind == taint.KindDepthLimit && strings.HasPrefix(u.Detail, "alias_limit: ") &&
			strings.Contains(u.Detail, "steps deep")
	}
	if !said {
		t.Errorf("no note says that places too many steps deep were left out: %v", res.Uncertainties)
	}
}
