package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// dropRepeatedParts drops a part that goes further down than another part of the list (Lo/Eq when Lo is there, Lo/Lo)
// when both, and the whole parameter, keep the shape, with the same operations (mods), and the whole is under no condition
// or under the same ones. A recursion that returns what it returns for a child makes such parts anew each round, every
// child below every other, and with three children or more they pass maxOutElems: widen would then take the shape of the
// whole away, and every field of the argument would reach every field of the output. Without them, what is below a longer
// part is only where the whole and the shorter part put it: a flow from there to another place of the output is missed.
// A part with a step of its own (Eq/Hi when Eq is not there) stays, as do parts below a step that holds a captured value,
// and parts without a shape. dropRepeats says when they are dropped; a join, which every summary passes (joinSummaries),
// also drops every part under a flat whole.
// Which parts the code wrote itself is not told apart from those the recursion made.
func dropRepeatedParts(list []OutElem) []OutElem {
	type key struct {
		param  int32
		mods   string
		fields string // fieldSteps of the path, "" for the whole parameter
	}
	kept := map[key]OutElem{}
	for _, oe := range list {
		if p := oe.E.Path(); oe.E.Kind == Param && oe.KeepShape && capPrefix(p) == "" {
			kept[key{oe.E.Param, oe.E.Mods(), strings.Join(fieldSteps(p), "/")}] = oe
		}
	}
	repeated := func(oe OutElem) (key, bool) {
		p := oe.E.Path()
		if oe.E.Kind != Param || !oe.KeepShape || capPrefix(p) != "" {
			return key{}, false
		}
		whole := key{param: oe.E.Param, mods: oe.E.Mods()}
		if w, ok := kept[whole]; !ok || len(w.Guards) != 0 && !sameGuards(w.Guards, oe.Guards) {
			return key{}, false
		}
		steps := fieldSteps(p)
		for i := 1; i < len(steps); i++ {
			// the shorter part only says that the step repeats: its flow is another one, whatever its conditions
			if _, ok := kept[key{oe.E.Param, oe.E.Mods(), strings.Join(steps[:i], "/")}]; ok {
				return whole, true
			}
		}
		return key{}, false
	}
	out := list[:0:0]
	cut := map[key][]string{} // what the cuts of the dropped parts dropped, the cut of the whole may have dropped too
	for _, oe := range list {
		if k, ok := repeated(oe); ok {
			cut[k] = unionNames(cut[k], oe.CutNames)
			continue
		}
		out = append(out, oe)
	}
	if len(out) == len(list) {
		return list
	}
	for i, oe := range out {
		if oe.E.Kind == Param && oe.E.Path() == "" {
			out[i].CutNames = unionNames(oe.CutNames, cut[key{param: oe.E.Param, mods: oe.E.Mods()}])
		}
	}
	return out
}

// dropRepeats is the one decision of when the repeated parts of an output go (dropRepeatedParts), and reports whether any
// went: always when the recursion goes down into its parameter (Summary.Descends) or the output lost some before
// (Output.Trimmed), which the caller says in always, else only when the output has more than maxOutElems elements. A
// recursion that only passes on what it was given and what it gets back is taken to make no parts of parts.
func dropRepeats(list []OutElem, always bool) ([]OutElem, bool) {
	if !always && !overMaxOutElems(list) {
		return list, false
	}
	out := dropRepeatedParts(list)
	return out, len(out) < len(list)
}

// passesPart reports whether a call is given, at some argument, a part of a parameter of this function: in a call to a
// function of the same cycle the recursion then goes down (Summary.Descends).
func (s *state) passesPart(argv []*sg.Value) bool {
	for i := range argv {
		for _, x := range s.expandElem(ParamElem(i, ""), argv) {
			if x.E.Kind == Param && len(fieldSteps(x.E.Path())) > 0 {
				return true
			}
		}
	}
	return false
}

// fieldSteps are the steps of the path of a part without its dereferences: what is below n.L and below *n.L is one part of n.
func fieldSteps(path string) []string {
	var out []string
	for s := range strings.SplitSeq(path, "/") {
		if s != "" && s != "*" {
			out = append(out, s)
		}
	}
	return out
}

// recursiveFuncs numbers, from 1, the components of order that are a call cycle: the functions of one have its number.
func recursiveFuncs(sccs [][]*sg.Func, callees func(*sg.Instr) []*sg.Func) map[*sg.Func]int {
	out := map[*sg.Func]int{}
	for i, scc := range sccs {
		if len(scc) > 1 || selfCalls(scc[0], callees) {
			for _, fn := range scc {
				out[fn] = i + 1
			}
		}
	}
	return out
}
