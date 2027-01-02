package sites

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// A category can have several sinks at one call, one for each set of conditions that the uses of a function have
// (modelfile sinksOf). Any one of them makes the call a sink, so what one of them alone says of the call, that a
// condition took it away or that the header of the response could not be read, says nothing where another one reads the
// same operands without that doubt.

// suppressedSink is a sink that a condition took away from a call.
type suppressedSink struct {
	sink   model.Sink
	reason string
}

// settle records the sinks that conditions took away from the call, but not those whose operands the sinks that are left
// (out) read, and takes HeaderUnread from a sink whose operands another one reads with no doubt about the header.
func (e *entryEnv) settle(fn *ir.Func, at *IRRef, in ir.Instr, call CallShape, out []model.Sink, suppressed []suppressedSink) {
	for _, s := range suppressed {
		if !readBy(call, s.sink, out) {
			e.suppress(fn, at, in, s.sink, s.reason)
		}
	}
	for i := range out {
		if !out[i].HeaderUnread {
			continue
		}
		sure := slices.DeleteFunc(slices.Clone(out), func(o model.Sink) bool { return o.HeaderUnread || o.UndecidedArg || o.CallerMustSetHeader })
		out[i].HeaderUnread = !readBy(call, out[i], sure)
	}
}

// readBy says whether the sinks of the category of s among others read every operand of the call that s reads. It is
// false for a sink that reads no operand here (one of variadic elements only, which are not told apart here).
func readBy(call CallShape, s model.Sink, others []model.Sink) bool {
	others = slices.DeleteFunc(slices.Clone(others), func(o model.Sink) bool { return o.Category != s.Category })
	if len(others) == 0 {
		return false
	}
	read := false
	for p := range call.N {
		o := Operand{call, p}
		if !o.spokenBy([]model.Sink{s}) {
			continue
		}
		if !o.spokenBy(others) {
			return false
		}
		read = true
	}
	return read
}
