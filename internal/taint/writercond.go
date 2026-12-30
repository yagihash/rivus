package taint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/libfacts"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A sink whose condition is the type of an argument or of the receiver (when_arg_type: a write to an
// http.ResponseWriter) may be in a function that is given the value as an interface (io.Writer): whether it is one is
// decided by each caller. writerCond is what a summary keeps of that for one way to such a sink. It is not a Guard: a guard that is not known or does not
// fit is dropped, which widens the flow, and a flow whose caller writes to a file must not be a finding.

type writerCond struct {
	// params are the parameters (the receiver first, then the captured variables) that the writer may come from:
	// the caller says what they are. 0: nothing is left for a caller to say.
	params uint64
	// slices are the parameters that are the variadic slice of the call, passed on as it is: the caller says what the
	// argument that c names is (a condition on a variadic argument).
	slices uint64
	// passed: the way went through a slice that was passed on. Where nothing can say what the argument is, such a way
	// is a finding with a note, not a note alone.
	passed bool
	// open: the writer may also be a value made elsewhere (a field, a result), so that a caller that gives no response
	// does not take the note away.
	open bool
	// decision: the way is a finding, whatever else is made elsewhere.
	decision writerDecision
}

// writerDecision says whether a way is a finding. The higher of two wins.
type writerDecision uint8

const (
	writerPending writerDecision = iota // not a finding unless a caller says so
	writerGuessed                       // a finding, though nothing can say what the argument is: it carries a note
	writerGiven                         // a caller gives a value that the condition names
)

func (c writerCond) String() string {
	out := fmt.Sprintf("writer=%x open=%t decided=%t", c.params, c.open, c.decision != writerPending)
	if c.slices != 0 || c.passed || c.decision == writerGuessed {
		out += fmt.Sprintf(" slices=%x passed=%t guessed=%t", c.slices, c.passed, c.decision == writerGuessed)
	}
	return out
}

// union is the condition of two ways joined: each parameter that either names, or a response already given (which
// leaves nothing for a caller to say).
func (c writerCond) union(o writerCond) writerCond {
	if d := max(c.decision, o.decision); d != writerPending {
		return writerCond{decision: d}
	}
	return writerCond{params: c.params | o.params, slices: c.slices | o.slices, passed: c.passed || o.passed, open: c.open || o.open}
}

// covers says that the union with o adds nothing to c.
func (c writerCond) covers(o writerCond) bool {
	return c.union(o) == c
}

// onReal is the decision of a way whose data is here, so that no caller applies it any more: a way through a passed slice
// that nothing has decided is a guess.
func (c writerCond) onReal() writerDecision {
	if c.passed && c.decision == writerPending {
		return writerGuessed
	}
	return c.decision
}

// writerFrom is where the values of one operand come from.
type writerFrom struct {
	holds, open bool
	params      uint64
}

// writerOrigin follows a value back inside its function, through conversions and merges, to the values that c names,
// the parameters and the values that are made elsewhere. A value of a concrete type that c does not name may still pass
// its writes on to one that it names (a wrapper), so it counts as made elsewhere, unless its type is known to keep what
// is written to it.
func writerOrigin(v *sg.Value, c *model.ArgTypeCond, canon ir.TypeCanon) writerFrom {
	var from writerFrom
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		if c.HoldsWith(string(x.Type), canon) {
			from.holds = true
			continue
		}
		switch x.Kind {
		case sg.KParam, sg.KFreeVar:
			if x.Param < 64 {
				from.params |= 1 << x.Param
			} else {
				from.open = true
			}
		case sg.KConst, sg.KUndef, sg.KFunc:
		case sg.KPhi:
			work = append(work, x.Instr.Args...)
		case sg.KResult:
			in := x.Instr
			switch {
			case in == nil: // a value that a closure captured, or that a library call hands over: made elsewhere
				from.open = true
			case in.Op == ir.OpConvert && in.IR.Operator == "make_interface" && len(in.Args) == 1:
				// the converted value is of a concrete type: it says what the interface holds
				typ := string(in.Args[0].Type)
				switch {
				case c.HoldsWith(typ, canon):
					from.holds = true
				case c.Of != model.CondVararg && !libfacts.KeepsWrites[canon.Canon(typ)]:
					from.open = true
				}
			case (in.Op == ir.OpConvert || in.Op == ir.OpCopy || in.Op == ir.OpTypeAssert) && len(in.Args) == 1:
				work = append(work, in.Args[0])
			default:
				from.open = true
			}
		default:
			from.open = true
		}
	}
	return from
}

// sliceOrigin follows a variadic slice that call is given as it is back to the parameters that it may be. It is the
// caller's slice only when every use of it, and of each value on the way back to the parameter, is one that is known not
// to write into it (readsSlice): a slice that the function hands to another call, views another way, takes the address
// of an element of or stores into is made elsewhere, as is one that does not come from a parameter.
func (s *state) sliceOrigin(v *sg.Value, call *sg.Instr) (params uint64, open bool) {
	seen := map[*sg.Value]bool{}
	way := map[*sg.Instr]bool{call: true} // the instructions that lead the slice to the call
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		switch {
		case (x.Kind == sg.KParam || x.Kind == sg.KFreeVar) && x.Param < 64:
			params |= 1 << x.Param
		case x.Kind == sg.KConst:
		case x.Kind == sg.KPhi:
			way[x.Instr] = true
			work = append(work, x.Instr.Args...)
		case x.Kind == sg.KResult && x.Instr != nil && len(x.Instr.Args) == 1 && x.Instr.IR != nil &&
			(x.Instr.Op == ir.OpConvert || x.Instr.Op == ir.OpCopy && (!x.Instr.IR.View || x.Instr.IR.Elem == 1)):
			way[x.Instr] = true
			work = append(work, x.Instr.Args[0])
		default:
			open = true
		}
	}
	for x := range seen {
		given := 0 // the places of call that x is given at: one, or the call may write through another
		for _, u := range s.usesOf(x) {
			switch {
			case u == call:
				given++
			case !way[u] && !readsSlice(u, x):
				open = true
			}
		}
		open = open || given > 1
	}
	return params, open
}

// readsSlice says that the instruction in cannot write into the slice x, nor keep it: it reads an element, takes the
// length, or compares it (with nil).
func readsSlice(in *sg.Instr, x *sg.Value) bool {
	switch in.Op {
	case ir.OpIndexLoad:
		return in.Args[0] == x
	case ir.OpBinop:
		return true
	case ir.OpCall:
		name := builtinName(in)
		return name == "len" || name == "cap"
	}
	return false
}

// conditionFrom is where the value that c names comes from, when call is given v for it: v is that value, or, for a
// condition on a variadic argument, the slice of the variadic arguments.
func (s *state) conditionFrom(v *sg.Value, call *sg.Instr, c *model.ArgTypeCond) (from writerFrom, slices uint64, passed bool) {
	canon := s.eng.sites.Canon
	if c.Of != model.CondVararg {
		return writerOrigin(v, c, canon), 0, false
	}
	if v == nil || v.Kind == sg.KConst {
		return writerFrom{}, 0, false // no variadic argument is given
	}
	elems, ok := s.varargSlots(v)
	if !ok {
		params, open := s.sliceOrigin(v, call)
		return writerFrom{open: open}, params, true
	}
	for _, e := range elems[c.Arg] {
		x := writerOrigin(e, c, canon)
		from.holds = from.holds || x.holds
		from.open = from.open || x.open
		from.params |= x.params
	}
	return from, 0, false
}

// writerAtSink is the condition of a way that reaches the sink site at the call in, in the function of the call.
// The zero value is a way to a site that is a sink in itself. A way of which only a note can be said is open, so that
// the union with a way of the same key does not lose the note.
func (s *state) writerAtSink(site *sites.Site, in *sg.Instr) writerCond {
	if !site.Undecided() {
		return writerCond{}
	}
	c := site.Sink[0].WhenArgType
	args, at := in.CallArgs(), c.Arg
	switch c.Of {
	case model.CondRecv:
		args, at = in.Args, 0 // a site with this condition is a call with a receiver, its first operand
	case model.CondVararg:
		at = len(args) - 1
	}
	if at < 0 || at >= len(args) {
		return writerCond{open: true}
	}
	from, slices, passed := s.conditionFrom(args[at], in, c)
	out := writerCond{params: from.params, slices: slices, passed: passed, open: from.open || from.holds}
	if out.params == 0 && out.slices == 0 {
		out.open = true
	}
	return out
}

// writerAtCall is the condition of a way of a callee's summary, read at the call that applies it: argv are the values
// that the callee's parameters get. keep is false when this caller gives no value that the condition names and nothing
// else may, so that the way is neither a finding nor a note.
func (s *state) writerAtCall(site *sites.Site, cond writerCond, cc *callCtx, argv []*sg.Value) (out writerCond, keep bool) {
	if cond.params == 0 && cond.slices == 0 {
		return cond, true
	}
	c := site.Sink[0].WhenArgType
	out = writerCond{open: cond.open, passed: cond.passed}
	for i := 0; i < 64; i++ {
		for _, slice := range []bool{false, true} {
			from := cond.params
			if slice {
				from = cond.slices
			}
			if from&(1<<i) == 0 {
				continue
			}
			if i >= len(argv) {
				out.open = true
				continue
			}
			var x writerFrom
			if slice {
				var slices uint64
				x, slices, _ = s.conditionFrom(argv[i], cc.in, c)
				out.slices |= slices
			} else if site.RowWrite {
				// never a finding: a response that is given leaves the way to its note
				x = s.rowWriterOrigin(argv[i])
				x.open, x.holds = x.open || x.holds, false
			} else {
				x = writerOrigin(argv[i], c, s.eng.sites.Canon)
			}
			if x.holds && (c.Of == model.CondVararg || s.headerAllows(site, cc.in, argv[i])) {
				return writerCond{decision: writerGiven}, true
			}
			out.params |= x.params
			out.open = out.open || x.open
		}
	}
	return out, out.params != 0 || out.slices != 0 || out.open || out.decision != writerPending
}

// guessNote says that a sink was taken though nothing can say what its variadic argument is.
func (s *state) guessNote(site *sites.Site, in *sg.Instr) *Uncertainty {
	c := site.Sink[0].WhenArgType
	return s.newNote(in, KindDynamicDispatch, fmt.Sprintf("whether variadic argument %d given to %s is a %s cannot be told here or by the callers: the call is taken as a sink",
		c.Arg, site.Symbol, strings.Join(c.Types, " or ")), site.Symbol)
}

// headerAllows says that the header that was set on the response that the call is given as v, before the call, leaves
// the sink of the site on.
func (s *state) headerAllows(site *sites.Site, in *sg.Instr, v *sg.Value) bool {
	return s.eng.sites.HeaderAllows(site, sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}, slices.Index(in.Args, v))
}
