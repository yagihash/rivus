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
	// onReturn: a parameter of the function assigned to a field, at its return (Use.OnReturn)
	onReturn bool
}

// placeOf is the place that the position of a use is, or why a sink cannot say it.
func placeOf(p Position) (sinkPlace, string) {
	var field []string
	for _, step := range p.Steps {
		// parsePosition lets a use take fields and "[]" only; the quotes of a field are not part of its name
		field = append(field, strings.Trim(strings.TrimPrefix(step, "."), `"`))
	}
	at := sinkPlace{base: p.Base, index: p.Index, name: p.Name, field: strings.Join(field, ".")}
	switch p.Base {
	case BaseArg, BaseNamed, BaseRecv, BaseValue:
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
// written; a part of the receiver beside it would take that meaning away. The receiver whole is not an argument: it stands
// beside `args`, and alone it takes no argument (model.NoArgs).
func sinkAt(places []sinkPlace) (model.Sink, string) {
	every := slices.ContainsFunc(places, func(p sinkPlace) bool { return p.base == BaseArgs })
	var s model.Sink
	for _, p := range places {
		s.OnReturn = s.OnReturn || p.onReturn
		switch {
		case p.base == BaseValue:
			s.FieldWrite = true
		case p.base == BaseRecv && p.field == "":
			s.Recv = true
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
	if s.Recv && !every && len(s.Args)+len(s.Named)+len(s.Parts) == 0 && s.Varargs.Empty() {
		s.Args = model.NoArgs()
	}
	return s, ""
}

// mayReadTheSame says whether the analysis may take two sinks of one function for the same positions, and so take their
// sources together. A name becomes a position, or is dropped, at each call, so a sink with a name may be the same as any.
//
// checked says that both sinks are of bundled rows. Those are written from the signature of the function: argN is a
// parameter that every call passes, so no name becomes that position. Then two sinks that share no name are apart,
// unless what is left of both without the names is the same place, since a call may leave the names out. Two names that
// no call has make both sinks read the whole call: the analysis (sites.byCategory) keeps those apart by their names and
// sources.
func mayReadTheSame(a, b model.Sink, checked bool) bool {
	an, ar := splitNames(a)
	bn, br := splitNames(b)
	if len(an)+len(bn) == 0 {
		return samePositions(ar, br)
	}
	nowhere := func(s model.Sink) bool { return samePositions(s, model.Sink{}) }
	// a sink of every argument is what a name that no call of the program has becomes
	every := func(names []string, rest model.Sink) bool { return len(names) == 0 && nowhere(rest) }
	return !checked || every(an, ar) || every(bn, br) ||
		slices.ContainsFunc(an, func(n string) bool { return slices.Contains(bn, n) }) ||
		!nowhere(ar) && samePositions(ar, br)
}

// samePositions says whether two sinks without names read the same positions.
func samePositions(a, b model.Sink) bool {
	return slices.Equal(a.Args, b.Args) && a.Recv == b.Recv && reflect.DeepEqual(a.Parts, b.Parts) && reflect.DeepEqual(a.Varargs, b.Varargs)
}

// splitNames are the named arguments that a sink reads, whole or in a part, and the sink without them: what a call
// that passes none of them leaves of it.
func splitNames(s model.Sink) (names []string, rest model.Sink) {
	names = slices.Clone(s.Named)
	rest = model.Sink{Args: s.Args, Recv: s.Recv, Varargs: s.Varargs}
	for _, p := range s.Parts {
		if p.Named != "" {
			names = append(names, p.Named)
		} else {
			rest.Parts = append(rest.Parts, p)
		}
	}
	return names, rest
}
