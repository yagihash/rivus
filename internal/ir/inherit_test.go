package ir

import (
	"strings"
	"testing"
)

// An inherit that names what the call cannot run would leave every candidate out: the stream is refused.
func TestInheritNamesCandidates(t *testing.T) {
	dyn := func(kind CalleeKind, inherit map[TypeID]FuncID) *Callee {
		return &Callee{Kind: kind, Symbol: "p.T.m", Candidates: []FuncID{"p.K"}, Inherit: inherit}
	}
	if err := dyn(CalleeDynamic, map[TypeID]FuncID{"p.S": "p.K"}).checkInherit(); err != nil {
		t.Errorf("a candidate: %v", err)
	}
	for name, c := range map[string]*Callee{
		"not a candidate": dyn(CalleeDynamic, map[TypeID]FuncID{"p.S": "p.Z"}),
		"no class":        dyn(CalleeDynamic, map[TypeID]FuncID{"": "p.K"}),
		"static":          dyn(CalleeStatic, map[TypeID]FuncID{"p.S": "p.K"}),
	} {
		if err := c.checkInherit(); err == nil || !strings.Contains(err.Error(), "inherit") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
