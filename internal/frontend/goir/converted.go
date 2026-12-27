package goir

import (
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Converted is a Go program after Extract, as model.Rules.Fit reads it. The types are asked of the go/ssa program. The
// code is asked of the IR: Extract has taken the bodies of the go/ssa functions (releaseBody).
type Converted struct {
	*gossa.Program
	Code ir.Source
}

var _ model.GoProgram = Converted{}

// CallsFunction implements model.CallResolver.
func (c Converted) CallsFunction(symbol string) bool { return ir.CallsFunction(c.Code, symbol) }
