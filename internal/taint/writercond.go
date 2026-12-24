package taint

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A sink whose condition is the type of an argument (when_arg_type: a write to an http.ResponseWriter) may be in a
// function that is given the value as an interface (io.Writer): whether it is one is decided by each caller. writerCond
// is what a summary keeps of that for one way to such a sink. It is not a Guard: a guard that is not known or does not
// fit is dropped, which widens the flow, and a flow whose caller writes to a file must not be a finding.

type writerCond struct {
	// params are the parameters (the receiver first, then the captured variables) that the writer may come from:
	// the caller says what they are. 0: nothing is left for a caller to say.
	params uint64
	// open: the writer may also be a value made elsewhere (a field, a result), so that a caller that gives no response
	// does not take the note away.
	open bool
	// decided: a caller gives a response: the way is a finding, whatever else is made elsewhere.
	decided bool
}

func (c writerCond) String() string {
	return fmt.Sprintf("writer=%x open=%t decided=%t", c.params, c.open, c.decided)
}

// union is the condition of two ways joined: each parameter that either names, or a response already given (which
// leaves nothing for a caller to say).
func (c writerCond) union(o writerCond) writerCond {
	if c.decided || o.decided {
		return writerCond{decided: true}
	}
	return writerCond{params: c.params | o.params, open: c.open || o.open}
}

// covers says that the union with o adds nothing to c.
func (c writerCond) covers(o writerCond) bool {
	return c.union(o) == c
}

// writerFrom is where the values of one operand come from.
type writerFrom struct {
	holds, open bool
	params      uint64
}

// keepsWrites are the concrete types of io.Writer whose writes go nowhere else.
var keepsWrites = map[string]bool{"*os.File": true, "*bytes.Buffer": true, "*strings.Builder": true}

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
			case in.Op == ir.OpConvert && in.IR.Operator == "make_interface" && len(in.Args) == 1:
				// the converted value is of a concrete type: it says what the interface holds
				typ := string(in.Args[0].Type)
				switch {
				case c.HoldsWith(typ, canon):
					from.holds = true
				case !keepsWrites[canon.Canon(typ)]:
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

// writerAtSink is the condition of a way that reaches the sink site at the call in, in the function of the call.
// The zero value is a way to a site that is a sink in itself. A way of which only a note can be said is open, so that
// the union with a way of the same key does not lose the note.
func (s *state) writerAtSink(site *sites.Site, in *sg.Instr) writerCond {
	if !site.Undecided() {
		return writerCond{}
	}
	c := site.Sink[0].WhenArgType
	args := in.CallArgs()
	if c.Arg < 0 || c.Arg >= len(args) {
		return writerCond{open: true}
	}
	from := writerOrigin(args[c.Arg], c, s.eng.sites.Canon)
	if from.params == 0 {
		return writerCond{open: true}
	}
	return writerCond{params: from.params, open: from.open || from.holds}
}

// writerAtCall is the condition of a way of a callee's summary, read at the call that applies it: argv are the values
// that the callee's parameters get. keep is false when this caller gives no response and nothing else may, so that
// the way is neither a finding nor a note.
func (s *state) writerAtCall(site *sites.Site, cond writerCond, cc *callCtx, argv []*sg.Value) (out writerCond, keep bool) {
	if cond.params == 0 {
		return cond, true
	}
	c := site.Sink[0].WhenArgType
	out = writerCond{open: cond.open}
	for i := 0; i < 64; i++ {
		if cond.params&(1<<i) == 0 {
			continue
		}
		if i >= len(argv) {
			out.open = true
			continue
		}
		from := writerOrigin(argv[i], c, s.eng.sites.Canon)
		if from.holds && !s.headerKeepsOff(cc.in, argv[i]) {
			return writerCond{decided: true}, true
		}
		out.params |= from.params
		out.open = out.open || from.open
	}
	return out, out.params != 0 || out.open
}

// headerKeepsOff says that the response that the call is given as v had a Content-Type set that keeps the sink off
// (unless_header_set), before the call.
func (s *state) headerKeepsOff(in *sg.Instr, v *sg.Value) bool {
	for k, a := range in.Args {
		if a == v {
			return s.eng.sites.HeaderKeeps(sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}, k)
		}
	}
	return false
}
