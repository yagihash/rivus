package taint

import "github.com/yagihash/rivus/internal/sg"

// closureName is the name of a closure that the steps of its cells are made of (capBase). The order of the access paths
// decides what the capped expansions reach, so the name must be the same wherever the project is: it is the ID of the
// closure relative to the project (ir.ProjectRoot).
type closureName string

// nameOfClosure is the name of the closure fn.
func (s *state) nameOfClosure(fn *sg.Func) closureName { return s.closureOfID(fn.ID) }

// closureOfID is nameOfClosure for a function value that only names its function.
func (s *state) closureOfID(id string) closureName {
	return closureName(s.eng.root.Relative(id))
}
