package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A packed position gives back its file and the place of its //line directive, whatever bytes the two names hold.
func TestPackedPositionKeepsNamesAndDirective(t *testing.T) {
	for _, p := range []ir.Pos{
		{},
		{File: "a.go", Offset: 5, Length: 2, Line: 3, Col: 4},
		{File: "a.go", Line: 3, Directive: ir.DirectivePos{File: "g.y", Line: 30}},
		{File: "a.go", Line: 3, Directive: ir.DirectivePos{File: "g.y", Line: 30, Column: 5}},
		{File: "a.go", Line: 3, Directive: ir.DirectivePos{Line: 30}},
		{File: "a\x001\x002\x00b", Line: 3},
		{File: "\x00a.go", Line: 3},
		{File: "a\x00.go", Line: 3, Directive: ir.DirectivePos{File: "\x00g\x00.y", Line: 30, Column: 5}},
	} {
		if got := packPos(p).pos(); got != p {
			t.Errorf("%#v: got %#v", p, got)
		}
	}
}
