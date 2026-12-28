package modelfile

import (
	"fmt"

	"github.com/yagihash/rivus/internal/model"
)

// The conditions of a use (`only_when`, `not_when`) are those that a sink can have: the type of an argument, which
// only only_when says, and the facts read from constants (a constant argument, an entry of a map and a header set
// before), which either side can say. A sink has one of each on each side at most: any of those of not_when takes it
// away, and it needs every one of those of only_when.

type conditions struct {
	argType      *model.ArgTypeCond
	only, unless model.Facts
}

func (c conditions) set(s *model.Sink) {
	s.WhenArgType, s.Only, s.Unless = c.argType, c.only, c.unless
}

// conditionsOf are the conditions of a use. It refuses the ones that a sink cannot say, and then ok is false.
func (lw *lowering) conditionsOf(at Ref, u Use) (out conditions, ok bool) {
	ok = true
	no := func(key, format string, args ...any) {
		ok = false
		lw.no(at, key, fmt.Sprintf(format, args...))
	}
	for _, c := range u.OnlyWhen {
		if c.Fact != "argument_type_is" {
			factOf("only_when", c, &out.only, no)
			continue
		}
		switch {
		case c.Of.Base == BaseNamed:
			no("only_when", "%s cannot be of a named argument", c.Fact)
		case out.argType != nil:
			no("only_when", "%s is written twice", c.Fact)
		default:
			out.argType = &model.ArgTypeCond{Types: c.Types}
			switch c.Of.Base {
			case BaseRecv:
				out.argType.Of = model.CondRecv
			case BaseVarargs:
				out.argType.Of, out.argType.Arg = model.CondVararg, c.Of.Index
			default:
				out.argType.Arg = c.Of.Index
			}
		}
	}
	for _, c := range u.NotWhen {
		if c.Fact == "argument_type_is" {
			no("not_when", "%s can only be in only_when", c.Fact)
			continue
		}
		factOf("not_when", c, &out.unless, no)
	}
	return out, ok
}

// factOf puts the fact of a condition of the side (key) into the facts of that side, or refuses it.
func factOf(key string, c Condition, into *model.Facts, no func(key, format string, args ...any)) {
	switch c.Fact {
	case "argument_constant_is":
		switch {
		case c.Of.Base != BaseArg:
			no(key, "%s is of an argument at a position (argN)", c.Fact)
		case into.ArgValue != nil:
			no(key, "%s is written twice", c.Fact)
		default:
			into.ArgValue = &model.ArgValueCond{Arg: c.Of.Index, MediaType: c.MediaType, Values: c.Values}
		}
	case "argument_map_entry_is":
		switch {
		case c.Of.Base == BaseRecv:
			no(key, "%s cannot be of the receiver", c.Fact)
		case into.ArgEntry != nil:
			no(key, "%s is written twice", c.Fact)
		default:
			into.ArgEntry = &model.ArgEntryCond{Named: c.Of.Name, Key: c.Key, IgnoreCase: c.IgnoreCase, MediaType: c.MediaType, Values: c.Values}
			if c.Of.Base == BaseArg {
				into.ArgEntry.Arg = &c.Of.Index
			}
		}
	case "earlier_header_is":
		switch {
		case c.On.Base == BaseNamed:
			no(key, "%s cannot be on a named argument", c.Fact)
		case into.HeaderSet != nil:
			no(key, "%s is written twice", c.Fact)
		default:
			into.HeaderSet = &model.HeaderSetCond{Recv: c.On.Base == BaseRecv, Via: c.Via, Set: c.Set, Seal: c.Seal, Key: c.Key,
				IgnoreCase: c.IgnoreCase, MediaType: c.MediaType, Values: c.Values}
			if c.On.Base == BaseArg {
				into.HeaderSet.Arg = &c.On.Index
			}
		}
	}
}
