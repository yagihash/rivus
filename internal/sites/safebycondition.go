package sites

import (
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
	category string
	read     bool
}

// saySafe records what conditions took away of the rows that speak for the call: a category is safe there only if every
// fact that took a sink of it away was read.
func (e *entryEnv) saySafe(call IRInstr, taken []takenSink) {
	for _, t := range taken {
		if e.safe == nil {
			e.safe = map[safeAt]bool{}
		}
		k := safeAt{call, t.category}
		was, ok := e.safe[k]
		e.safe[k] = t.read && (was || !ok)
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

// SafeByCondition says whether a condition (`not_when`, `only_when`) of the rows of the call says that it is no sink of
// the category: a sink of the category was taken away, and every condition that took one away was read. A row of the
// category that stays is a site of its own, which this does not speak of.
func (res *Result) SafeByCondition(call IRInstr, category string) bool {
	return res.safeByCondition[safeAt{call, category}]
}
