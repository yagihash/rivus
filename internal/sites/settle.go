package sites

import (
	"reflect"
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

// readBy says whether the sinks of the category of s among others read every place of the call that s reads: an operand
// that s reads whole they read whole, and a part of one they read whole or that same part. It is false for a sink that
// reads no operand here, and for one of variadic elements that none of the others names in the same way.
func readBy(call CallShape, s model.Sink, others []model.Sink) bool {
	others = slices.DeleteFunc(slices.Clone(others), func(o model.Sink) bool { return o.Category != s.Category })
	if !s.Varargs.Empty() && !slices.ContainsFunc(others, func(o model.Sink) bool { return reflect.DeepEqual(o.Varargs, s.Varargs) }) {
		return false
	}
	own := []model.Sink{s}
	whole, parts := wholeOperands(own, call), SinkPartsAt(own, call)
	theirs, theirParts := wholeOperands(others, call), SinkPartsAt(others, call)
	for _, p := range whole {
		if !slices.Contains(theirs, p) {
			return false
		}
	}
	for _, p := range parts {
		// the receiver is the first operand
		at := 0
		if !p.Recv && p.Arg != nil {
			at = *p.Arg
		}
		same := func(o model.SinkPart) bool {
			return o.Recv == p.Recv && o.Field == p.Field && (p.Recv || o.Arg != nil && p.Arg != nil && *o.Arg == *p.Arg)
		}
		if !slices.Contains(theirs, at) && !slices.ContainsFunc(theirParts, same) {
			return false
		}
	}
	return len(others) > 0 && len(whole)+len(parts) > 0
}

// wholeOperands are the operands of the call that the sinks read whole, the receiver among them.
func wholeOperands(sinks []model.Sink, call CallShape) []int {
	out := SinkArgOperands(sinks, call)
	if call.HasRecv && slices.ContainsFunc(sinks, func(s model.Sink) bool { return s.WholeRecv() }) {
		out = append(out, 0)
	}
	return out
}
