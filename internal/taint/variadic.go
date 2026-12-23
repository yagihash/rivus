package taint

import (
	"slices"
	"strconv"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// The positions of a model that name elements of the variadic arguments (model.SelVararg). The variadic arguments are
// the last argument of the call, the slice that they are packed in.

const varargUnknownText = "the variadic arguments of this call cannot be told apart (the slice is not made here): the whole slice is taken for the element that the model names"

// varargSlots gives what is in each place of the slice v, when that is known: the slice is made here on an array of its
// own, from its first element, only constant places of the array are written, and nothing but the call uses the slice.
// It is what the compiler makes of `f(a, b)`, and of `f([]T{a, b}...)`. ok is false for every other slice.
func (s *state) varargSlots(v *sg.Value) (slots map[int][]*sg.Value, ok bool) {
	for i := 0; i < 4; i++ {
		if v == nil || v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpCopy || len(v.Instr.Args) != 1 ||
			v.Instr.IR == nil || !v.Instr.IR.View || v.Instr.IR.Elem != 1 || len(s.usesOf(v)) != 1 {
			break
		}
		v = v.Instr.Args[0]
		if v == nil || v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpAlloc {
			continue
		}
		slots = map[int][]*sg.Value{}
		copies := 0
		for _, u := range s.usesOf(v) {
			switch {
			case u.Op == ir.OpCopy:
				copies++
			case u.Op == ir.OpIndexStore && len(u.Args) >= 3 && u.Args[0] == v && u.Args[2] != v:
				k, known := constPlace(u.Args[1])
				if !known {
					return nil, false
				}
				slots[k] = append(slots[k], u.Args[2])
			default:
				return nil, false
			}
		}
		return slots, copies == 1
	}
	return nil, false
}

// usesOf are the instructions of the function that have v as an operand, once for each time.
func (s *state) usesOf(v *sg.Value) []*sg.Instr {
	var out []*sg.Instr
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a == v {
					out = append(out, in)
				}
			}
		}
	}
	return out
}

func constPlace(v *sg.Value) (int, bool) {
	if v == nil || v.Kind != sg.KConst {
		return 0, false
	}
	if v.Const == nil {
		return 0, true // the zero value
	}
	if v.Const.Kind != ir.ConstInt {
		return 0, false
	}
	k, err := strconv.Atoi(v.Const.Value)
	return k, err == nil
}

// varargElements are the elements that sel names, when they are known.
func (s *state) varargElements(cc *callCtx, sel model.Selector) ([]*sg.Value, bool) {
	if len(cc.args) == 0 {
		return nil, true
	}
	last := cc.args[len(cc.args)-1]
	if last == nil || last.Kind == sg.KConst {
		return nil, true // no variadic argument is given
	}
	slots, ok := s.varargSlots(last)
	if !ok {
		return nil, false
	}
	if !sel.All {
		return slots[sel.Index], true
	}
	var places []int
	for k := range slots {
		places = append(places, k)
	}
	slices.Sort(places)
	var out []*sg.Value
	for _, k := range places {
		out = append(out, slots[k]...)
	}
	return out, true
}

// varargVals are the values that a flow or a sink reads for sel, and whether they are the ones that it names. Every
// element is the slice itself; so is one element where the elements are not told apart.
func (s *state) varargVals(cc *callCtx, sel model.Selector) ([]*sg.Value, bool) {
	if len(cc.args) == 0 {
		return nil, true
	}
	if sel.All {
		return cc.args[len(cc.args)-1:], true
	}
	if elems, ok := s.varargElements(cc, sel); ok {
		return elems, true
	}
	return cc.args[len(cc.args)-1:], false
}

// varargDests are the places that a flow to sel writes: what the elements point to. Where the elements are not told
// apart, the slice is written, and what its elements point to (ifacewrite.go).
func (s *state) varargDests(cc *callCtx, sel model.Selector) []Loc {
	elems, ok := s.varargElements(cc, sel)
	var out []Loc
	if !ok {
		last := cc.args[len(cc.args)-1]
		elems = []*sg.Value{last}
		out = s.sliceElemDests(last)
	}
	for _, e := range elems {
		out = append(out, s.locs(e)...)
		out = append(out, s.pointeeOfInterface(e)...)
		out = append(out, s.loadedPointees(e)...)
	}
	return out
}

// varargsUnknown reports whether sel names elements that cannot be told apart at this call.
func (s *state) varargsUnknown(cc *callCtx, sel model.Selector) bool {
	if sel.Kind != model.SelVararg {
		return false
	}
	_, ok := s.varargElements(cc, sel)
	return !ok
}

// argvByElement are the operands of the call, with the elements of the variadic arguments in place of their slice where
// a flow of p reads one element: what the model keeps and leaves out is then told element by element.
func (s *state) argvByElement(cc *callCtx, p *model.Propagator) []*sg.Value {
	argv := cc.argv()
	one := slices.ContainsFunc(p.Flows, func(fl model.Flow) bool {
		from, err := model.ParseSource(fl.From)
		return err == nil && from.Kind == model.SelVararg && !from.All
	})
	if !one || len(cc.args) == 0 {
		return argv
	}
	elems, ok := s.varargElements(cc, model.Selector{Kind: model.SelVararg, All: true})
	if !ok {
		return argv
	}
	return append(slices.Clone(argv[:len(argv)-1]), elems...)
}

// varargSinkVals are the elements that the sinks of the site name one by one (`varargs: all` is in sites.SinkArgs), and
// the note of a way that does not tell the element.
func (s *state) varargSinkVals(cc *callCtx, site *sites.Site) ([]*sg.Value, *Uncertainty) {
	var out []*sg.Value
	var note *Uncertainty
	whole := sites.SinkArgs(site.Sink, len(cc.args))
	for i := range site.Sink {
		for _, k := range site.Sink[i].Varargs.Index {
			if slices.Contains(whole, len(cc.args)-1) {
				return nil, nil // the slice is read whole
			}
			vals, ok := s.varargVals(cc, model.Selector{Kind: model.SelVararg, Index: k})
			if !ok {
				note = s.newNote(cc.in, KindModelApproximation, varargUnknownText, site.Symbol)
			}
			for _, v := range vals {
				if !slices.Contains(out, v) {
					out = append(out, v)
				}
			}
		}
	}
	return out, note
}
