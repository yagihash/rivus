package taint

// A prototype, off unless RIVUS_EXP_CAPNODE is set: the closure value does not hold a copy of what it captured. What a
// closure captured is in a node, a cell shared by the whole program as a package variable's is, named by the place that
// captures it (the closure and the place of the value). A recursion that makes the closure again writes the same node,
// so the paths do not grow with its depth. The node is one for every call of the function that makes the closure: what
// two calls capture is mixed.

import (
	"os"
	"strconv"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

var capNodes = os.Getenv("RIVUS_EXP_CAPNODE") != ""

// capNode is the cell of the node of the i-th value that the closure fn captured.
func (s *state) capNode(fn *sg.Func, i int) Loc {
	return Loc{own(s.eng.prog.Global("capture#" + strconv.Itoa(i) + " of " + string(ir.FuncID(fn.ID)))), ""}
}
