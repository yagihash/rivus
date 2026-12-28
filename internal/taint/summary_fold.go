package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// foldKeepShape replaces the F outputs `param p /f_i -> result /f_i` of a function that copies every field of a
// parameter to the same field of its result by one output `param p "" -> result ""` that keeps the shape: a caller
// that applies a KeepShape output puts what it finds below the part it read at the same part of the result, so the two
// say the same where the type has no field but those F (and no subtype: the caller's value is not of a type with more
// fields). It is for the summary's size only (summary_elems, steps and adds grow with F, and a chain of L such functions
// with L*F). It is done only when all of the following hold, and otherwise the outputs stay as they are:
//   - the outputs of the result are exactly one per field of the type of the parameter (ir.TypeInfo.Fields, whose names
//     are the segments of the paths), each with the one element "the same field of the parameter" that keeps the shape,
//     with no guard, no cut and no lead;
//   - the steps of the F elements are the same (function, description, kind, model and no note: the line differs);
//     the first is kept;
//   - the type is known exactly: a struct of the program with its fields listed, no type parameter, and, for a class,
//     no subtype and no supertype of the program that has a field (a field of a supertype is not in Fields);
//   - the declared type of the result is the type of the parameter: a result of a wider type has fields that the
//     function does not write, and `"" -> ""` would taint them too. A function whose IR does not say the type is not folded.
func (s *state) foldKeepShape(outs []Output) []Output {
	if len(outs) < 2 {
		return outs
	}
	type group struct {
		first int
		n     int
	}
	groups := map[int]*group{}
	for i, o := range outs {
		if o.Kind != OutResult {
			continue
		}
		g := groups[o.Index]
		if g == nil {
			g = &group{first: i}
			groups[o.Index] = g
		}
		g.n++
	}
	drop := map[int]bool{}
	var folded map[int]Output // index of the first output of a group -> its replacement
	for idx, g := range groups {
		if g.n < 2 {
			continue
		}
		var members []int
		for i, o := range outs {
			if o.Kind == OutResult && o.Index == idx {
				members = append(members, i)
			}
		}
		fo, ok := s.foldGroup(outs, members, idx)
		if !ok {
			continue
		}
		if folded == nil {
			folded = map[int]Output{}
		}
		folded[members[0]] = fo
		for _, m := range members {
			drop[m] = true
		}
	}
	if folded == nil {
		return outs
	}
	res := make([]Output, 0, len(outs))
	for i, o := range outs {
		if f, ok := folded[i]; ok {
			res = append(res, f)
		} else if !drop[i] {
			res = append(res, o)
		}
	}
	return res
}

func (s *state) foldGroup(outs []Output, members []int, idx int) (Output, bool) {
	var param int32 = -1
	var first OutElem
	seen := map[string]bool{}
	var mark flowMark
	for k, m := range members {
		o := outs[m]
		if o.Widened || len(o.Elems) != 1 || len(o.Path) < 2 || o.Path[0] != '/' || strings.Contains(o.Path[1:], "/") {
			return Output{}, false
		}
		oe := o.Elems[0]
		if oe.E.Kind != Param || oe.E.Param < 0 || !oe.KeepShape || len(oe.Guards) != 0 || len(oe.CutNames) != 0 || oe.Lead != nil || oe.E != ParamElem(int(oe.E.Param), o.Path) {
			return Output{}, false
		}
		if k == 0 {
			param, first, mark = oe.E.Param, oe, oe.mark
		} else if oe.E.Param != param || !sameSteps(first.Steps, oe.Steps) {
			return Output{}, false
		}
		mark = mark.meet(oe.mark)
		seen[o.Path[1:]] = true
	}
	if s.fn.IR == nil || idx >= len(s.fn.IR.Results) || int(param) >= len(s.fn.Params) ||
		s.fn.IR.Results[idx] != s.fn.Params[param].Type || !s.eng.exactFields(string(s.fn.Params[param].Type), seen) {
		return Output{}, false
	}
	oe := first
	oe.E, oe.mark = ParamElem(int(param), ""), mark
	return Output{Kind: OutResult, Index: idx, Path: "", Elems: []OutElem{oe}}, true
}

// sameSteps reports whether two step sequences are the same but for the lines. Two ropes of the same shape are compared
// node by node, each pair once (a shared part is there any number of times in the sequence, rope_distinct.go). Parts of
// different shapes are compared step by step, up to maxFlatCompare: longer ones count as not the same, which only leaves
// the outputs unfolded.
func sameSteps(a, b *rope) bool {
	if a.len() != b.len() {
		return false
	}
	return a == nil || sameNodes(a, b, map[[2]*rope]bool{})
}

const maxFlatCompare = 1 << 22

// sameNodes is sameSteps for two ropes of one length. same holds the pairs that were found to be the same (the first that
// is not ends the comparison).
func sameNodes(a, b *rope, same map[[2]*rope]bool) bool {
	k := [2]*rope{a, b}
	if same[k] {
		return true
	}
	var ok bool
	switch {
	case a.s != nil && b.s != nil:
		ok = sameButLine(a.s, b.s)
	case a.s == nil && b.s == nil && a.l.len() == b.l.len() && a.r.len() == b.r.len():
		ok = sameNodes(a.l, b.l, same) && sameNodes(a.r, b.r, same)
	default:
		ok = a.len() <= maxFlatCompare && sameFlat(a, b)
	}
	if ok {
		same[k] = true
	}
	return ok
}

func sameFlat(a, b *rope) bool {
	var ra, rb []*stepRec
	a.eachRec(func(r *stepRec) bool { ra = append(ra, r); return true })
	b.eachRec(func(r *stepRec) bool { rb = append(rb, r); return true })
	return slices.EqualFunc(ra, rb, sameButLine)
}

func sameButLine(x, y *stepRec) bool {
	return x.Func == y.Func && x.Desc == y.Desc && x.kind == y.kind && x.Model == y.Model && x.rare == nil && y.rare == nil
}

// loadTypes indexes the types of the program (prog.IR is not nil).
func (e *Engine) loadTypes() {
	e.typeInfoOnce.Do(func() {
		e.typeInfo = map[string]*ir.TypeInfo{}
		e.subtypes = map[string][]string{}
		for i := range e.prog.IR.Types {
			ti := &e.prog.IR.Types[i]
			e.typeInfo[string(ti.ID)] = ti
			for _, sup := range ti.Supers {
				e.subtypes[string(sup)] = append(e.subtypes[string(sup)], string(ti.ID))
			}
		}
	})
}

// exactFields reports whether the fields of the type t are exactly the names in want (see foldKeepShape).
func (e *Engine) exactFields(t string, want map[string]bool) bool {
	if e.prog == nil || e.prog.IR == nil {
		return false
	}
	e.loadTypes()
	ti := e.typeInfo[t]
	if ti == nil || len(ti.Fields) != len(want) || len(e.subtypes[t]) > 0 {
		return false
	}
	for _, f := range ti.Fields {
		if !want[f.Name] {
			return false
		}
	}
	// the supertypes may declare fields too, and a type of the SDK is not listed
	var stack = append([]ir.TypeID(nil), ti.Supers...)
	for len(stack) > 0 {
		sup := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if strings.HasPrefix(string(sup), "dart:") {
			continue
		}
		st := e.typeInfo[string(sup)]
		if st == nil || len(st.Fields) != 0 {
			return false
		}
		stack = append(stack, st.Supers...)
	}
	return true
}
