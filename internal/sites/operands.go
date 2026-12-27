package sites

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// Arg0 is the place, among the operands of a call (the receiver first when the call has it apart), of the argument that a
// row counts as arg0: the one after the receiver, or the receiver itself for a row of a set with SelfFirst, or a row on a function of Rust, on a call
// through a trait (a dynamic call). Rows of flows, of sinks, of checks and of the arguments that a source fills are all
// counted by it.
func Arg0(dynamic, hasRecv, selfFirst bool) int {
	if hasRecv && !(dynamic && selfFirst) {
		return 1
	}
	return 0
}

// CallShape is what Arg0 needs of a call: how many operands it has, whether it is dynamic and whether the first operand
// is a receiver.
type CallShape struct {
	N                int
	Dynamic, HasRecv bool
}

// arg0 is Arg0 for a row of the call.
func (c CallShape) arg0(selfFirst bool) int { return Arg0(c.Dynamic, c.HasRecv, selfFirst) }

// sameArg0 says whether two rows count their positions from the same operand of the call: without it, equal positions
// are not the same operands.
func (c CallShape) sameArg0(a, b model.Sink) bool { return c.arg0(a.SelfFirst) == c.arg0(b.SelfFirst) }

// SinkArgOperands are the places among the operands of the call of the arguments that the sinks read whole (SinkArgs),
// each row counting from its own arg0.
func SinkArgOperands(sinks []model.Sink, c CallShape) []int {
	return operandsOf(sinks, c, SinkArgs)
}

// operandsOf are the places that of gives for each row, sorted and each once.
func operandsOf(sinks []model.Sink, c CallShape, of func([]model.Sink, int) []int) []int {
	var out []int
	for i := range sinks {
		first := c.arg0(sinks[i].SelfFirst)
		for _, a := range of(sinks[i:i+1], c.N-first) {
			out = append(out, first+a)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
