package taint

import (
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// replacedClosureName is the name a rule gives the closure that the call runs, when a row stands for its body (the
// closure is not in the program then, and a call of it has no symbol to find the row by), or "".
func (s *state) replacedClosureName(ci *sg.Instr) string {
	if ci.StaticID == "" || ci.Static != nil {
		return ""
	}
	name := model.ClosureName(string(ci.StaticID))
	if len(s.eng.rules.Replacing(name)) == 0 {
		return ""
	}
	return name
}
