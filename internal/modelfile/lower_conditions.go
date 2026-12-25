package modelfile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// The conditions of a use (`only_when`, `not_when`) are the four conditions that a sink can have: the type of an
// argument is one that only_when says, and a constant argument, an entry of a map and a header set before are what
// not_when says. A sink has one of each at most, and any of those of not_when takes it away.

type conditions struct {
	argType *model.ArgTypeCond
	value   *model.ArgValueCond
	entry   *model.ArgEntryCond
	header  *model.HeaderSetCond
}

func (c conditions) set(s *model.Sink) {
	s.WhenArgType, s.UnlessArgValue, s.UnlessArgEntry, s.UnlessHeaderSet = c.argType, c.value, c.entry, c.header
}

// conditionsOf are the conditions of a use. It refuses the ones that a sink cannot say, and then ok is false.
func (lw *lowering) conditionsOf(at Ref, u Use) (out conditions, ok bool) {
	ok = true
	no := func(key, format string, args ...any) {
		ok = false
		lw.no(at, key, fmt.Sprintf(format, args...))
	}
	for _, c := range u.OnlyWhen {
		switch {
		case c.Fact != "argument_type_is":
			no("only_when", "%s can only be in not_when", c.Fact)
		case c.Of.Base == BaseNamed:
			no("only_when", "%s cannot be of a named argument", c.Fact)
		case out.argType != nil:
			no("only_when", "%s is written twice", c.Fact)
		default:
			out.argType = &model.ArgTypeCond{Recv: c.Of.Base == BaseRecv, Types: c.Types}
			if c.Of.Base == BaseArg {
				out.argType.Arg = c.Of.Index
			}
		}
	}
	for _, c := range u.NotWhen {
		// A `*` in front makes a suffix in a sink. A `prefix*` would be read as the text itself.
		if slices.ContainsFunc(c.Values, func(v string) bool { return strings.HasSuffix(v, "*") }) {
			no("not_when", "a value of %s cannot end in `*`", c.Fact)
		}
		switch c.Fact {
		case "argument_constant_is":
			switch {
			case c.Of.Base != BaseArg:
				no("not_when", "%s is of an argument at a position (argN)", c.Fact)
			case out.value != nil:
				no("not_when", "%s is written twice", c.Fact)
			default:
				out.value = &model.ArgValueCond{Arg: c.Of.Index, MediaType: c.MediaType, Values: c.Values}
			}
		case "argument_map_entry_is":
			switch {
			case c.Of.Base == BaseRecv:
				no("not_when", "%s cannot be of the receiver", c.Fact)
			case out.entry != nil:
				no("not_when", "%s is written twice", c.Fact)
			default:
				out.entry = &model.ArgEntryCond{Named: c.Of.Name, Key: c.Key, IgnoreCase: c.IgnoreCase, MediaType: c.MediaType, Values: c.Values}
				if c.Of.Base == BaseArg {
					out.entry.Arg = &c.Of.Index
				}
			}
		case "earlier_header_is":
			switch {
			case c.On.Base == BaseNamed:
				no("not_when", "%s cannot be on a named argument", c.Fact)
			case out.header != nil:
				no("not_when", "%s is written twice", c.Fact)
			default:
				out.header = &model.HeaderSetCond{Recv: c.On.Base == BaseRecv, Via: c.Via, Set: c.Set, Seal: c.Seal, Key: c.Key,
					IgnoreCase: c.IgnoreCase, MediaType: c.MediaType, Values: c.Values}
				if c.On.Base == BaseArg {
					out.header.Arg = &c.On.Index
				}
			}
		default:
			no("not_when", "%s can only be in only_when", c.Fact)
		}
	}
	return out, ok
}
