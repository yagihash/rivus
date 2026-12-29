package sites

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

type safeAt struct {
	call     IRInstr
	category string
}

// takenSink is a sink that a condition of its row took away from a call. read says that the fact that decided it was
// read, and that the row is known to speak of the call (its when_arg_type is decided).
type takenSink struct {
	row  model.Sink
	read bool
}

// Operand is an operand of a call, as what is asked of the rows of the call: the shape of the call and the place among
// its operands (the receiver first). A Place below 0 is one that is not known.
type Operand struct {
	Call  CallShape
	Place int
}

// spokenBy says whether the rows read the operand, whole or a part of it: what they say of a call is said of the
// operands that they read, and of no other. An operand that is not known is taken as spoken of.
func (o Operand) spokenBy(rows []model.Sink) bool {
	if o.Place < 0 || slices.Contains(operandsOf(rows, o.Call, sinkOperands), o.Place) {
		return true
	}
	recv := o.Call.HasRecv && o.Place == 0
	for i := range rows {
		if recv && rows[i].WholeRecv() {
			return true
		}
	}
	// a part of what is read whole is left out, and has been said above
	for _, p := range SinkPartsAt(rows, o.Call) {
		if recv && p.Recv || p.Arg != nil && *p.Arg == o.Place {
			return true
		}
	}
	return false
}

// SpeaksOf says whether the rows of the site read the operand of its call. The rows of a function that the call is given
// (Given) count the parameters of that function and not the operands of the call: the operand is taken as spoken of.
func (s *Site) SpeaksOf(o Operand) bool { return s.Given != nil || o.spokenBy(s.Sink) }

// saySafe records what conditions took away of the rows that speak for the call.
func (e *entryEnv) saySafe(call IRInstr, taken []takenSink) {
	for _, t := range taken {
		if e.safe == nil {
			e.safe = map[safeAt][]takenSink{}
		}
		k := safeAt{call, t.row.Category}
		e.safe[k] = append(e.safe[k], t)
	}
}

// argValueRead says whether the argument that the condition names is a constant that was read.
func argValueRead(fn *ir.Func, in ir.Instr, off int, c *model.ArgValueCond) bool {
	at := c.Arg + off
	if at >= len(in.Args) {
		return false
	}
	_, ok := constString(fn, in.Args[at])
	return ok
}

// SafeByCondition says whether a condition (`not_when`, `only_when`) of the rows of the call says that the operand
// reaches no sink of the category: a sink of the category that reads the operand was taken away, and every condition that
// took such a one away was read. A row of the category that stays is a site of its own, which this does not speak of.
func (res *Result) SafeByCondition(call IRInstr, category string, operand Operand) bool {
	safe := false
	for _, t := range res.safeByCondition[safeAt{call, category}] {
		if !operand.spokenBy([]model.Sink{t.row}) {
			continue
		}
		if !t.read {
			return false
		}
		safe = true
	}
	return safe
}
