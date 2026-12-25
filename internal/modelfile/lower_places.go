package modelfile

import (
	"cmp"
	"reflect"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// sinkPlace is one place of a call that a sink names: a position, whole or a part of it.
type sinkPlace struct {
	base  Base   // BaseArgs is every argument; BaseVarargs with no index is every variadic element
	index int    // of argN and varargN; -1 for the others
	name  string // of named.x
	field string // the part below the position, as model.SinkPart writes it; empty for the whole
}

// placeOf is the place that the position of a use is, or why a sink cannot say it.
func placeOf(p Position) (sinkPlace, string) {
	var field []string
	for _, step := range p.Steps {
		// parsePosition lets a use take fields and "[]" only; the quotes of a field are not part of its name
		field = append(field, strings.Trim(strings.TrimPrefix(step, "."), `"`))
	}
	at := sinkPlace{p.Base, p.Index, p.Name, strings.Join(field, ".")}
	switch p.Base {
	case BaseArg, BaseNamed:
	case BaseRecv:
		if at.field == "" {
			return at, "a use is not at the whole receiver, only at a part of it (recv.Field)"
		}
	case BaseArgs, BaseVarargs:
		if at.field != "" {
			return at, "a part is of one position: argN, named.x or recv"
		}
	default:
		return at, "a use is at what goes into the call"
	}
	return at, ""
}

func comparePlaces(a, b sinkPlace) int {
	return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.index, b.index), cmp.Compare(a.name, b.name), cmp.Compare(a.field, b.field))
}

// sinkAt is a sink of the positions of places, which are in the order of comparePlaces, or why one sink cannot have them.
// A sink that names no position takes every argument, so where one of places is that, the other arguments are not
// written; a part of the receiver beside it would take that meaning away.
func sinkAt(places []sinkPlace) (model.Sink, string) {
	every := slices.ContainsFunc(places, func(p sinkPlace) bool { return p.base == BaseArgs })
	var s model.Sink
	for _, p := range places {
		switch {
		case every:
			if p.base == BaseRecv {
				return s, "a part of the receiver cannot be a use beside every argument (args)"
			}
		case p.field != "":
			part := model.SinkPart{Recv: p.base == BaseRecv, Named: p.name, Field: p.field}
			if p.base == BaseArg {
				part.Arg = &p.index
			}
			s.Parts = append(s.Parts, part)
		case p.base == BaseArg:
			s.Args = append(s.Args, p.index)
		case p.base == BaseNamed:
			s.Named = append(s.Named, p.name)
		case p.index < 0: // varargs, which is before any varargN
			s.Varargs.All = true
		case !s.Varargs.All:
			s.Varargs.Index = append(s.Varargs.Index, p.index)
		}
	}
	return s, ""
}

// mayReadTheSame says whether the analysis may take two sinks of one function for the same positions, and so take their
// sources together. A name becomes a position, or is dropped, at each call, so a sink with a name may be the same as any.
func mayReadTheSame(a, b model.Sink) bool {
	named := func(s model.Sink) bool {
		return len(s.Named) > 0 || slices.ContainsFunc(s.Parts, func(p model.SinkPart) bool { return p.Named != "" })
	}
	return named(a) || named(b) ||
		slices.Equal(a.Args, b.Args) && a.Recv == b.Recv && reflect.DeepEqual(a.Parts, b.Parts) && reflect.DeepEqual(a.Varargs, b.Varargs)
}
