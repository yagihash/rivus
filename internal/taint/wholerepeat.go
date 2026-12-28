package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// dropRepeatedParts drops a part that goes further down than another part of the list (Lo/Eq when Lo is there, Lo/Lo)
// when the whole parameter is there, all three keep the shape, with the same operations (mods), the whole is under no
// condition or under the same ones, and an element that is above the part, under no condition or under the same ones, reads
// all that the part reads (readingToo): a part that reads more than all of them (the named parts, a character, or a source
// whose type is forgotten: Elem.whole) stays. "Goes further down" and "shorter" count the steps without the dereferences
// (fieldSteps), so that a recursion through pointers is seen to repeat a step; what takes the part is one whose path, with
// its dereferences, is a prefix of the part's, as only that reads the part's cells (/*/L says that L repeats in /L/L, and
// does not read it). A recursion that returns what it returns for a child makes parts anew each round, every child below
// every other, and with three children or more they pass maxOutElems: widen would then take the shape of the whole away,
// and every field of the argument would reach every field of the output. So the parts that are read already go, and what is
// below a longer part is then only where the element that takes it puts it: a flow from there to another place of the
// output is missed. Those that stay may still pass maxOutElems, and widen merges them (more flows than there are, never
// fewer). A part with a step of its own (Eq/Hi when Eq is not there) stays, as do parts below a step that holds a captured
// value, and parts without a shape. dropRepeats says when they are dropped; a join also drops every part under a flat
// whole. Which parts the code wrote itself is not told apart from those the recursion made.
func dropRepeatedParts(list []OutElem) []OutElem {
	type key struct {
		param  int32
		mods   string
		fields string // fieldSteps of the path, "" for the whole parameter
	}
	type part struct {
		at    int // in list
		steps []string
	}
	// every element of a key: those that differ in their marks read different things
	kept := map[key][]int{}
	var parts []part
	for i, oe := range list {
		if p := oe.E.Path(); oe.E.Kind == Param && oe.KeepShape && capScope(p) == "" {
			steps := fieldSteps(p)
			k := key{oe.E.Param, oe.E.Mods(), strings.Join(steps, "/")}
			kept[k] = append(kept[k], i)
			if len(steps) > 0 {
				parts = append(parts, part{i, steps})
			}
		}
	}
	// the shorter first, so that what takes a part is an element that stays (what a dropped one reads, what took it reads)
	slices.SortStableFunc(parts, func(a, b part) int { return len(a.steps) - len(b.steps) })
	dropped := make([]bool, len(list))
	took := map[int][]string{} // by the place of what reads a dropped part: what the part's cut dropped
	cut := map[key][]string{}  // the same for the whole parameter: its cut may have dropped it too
	var marks map[int]flowMark // by the place of what reads a dropped part and has a mark: what they have in common
	for _, p := range parts {
		oe := list[p.at]
		whole, shorter, taker := false, false, -1
		for n := range len(p.steps) {
			for _, i := range kept[key{oe.E.Param, oe.E.Mods(), strings.Join(p.steps[:n], "/")}] {
				if dropped[i] {
					continue
				}
				// a shorter part says that the step repeats whatever its conditions: its flow is another one
				shorter = shorter || n > 0
				w := list[i]
				if len(w.Guards) != 0 && !sameGuards(w.Guards, oe.Guards) {
					continue
				}
				whole = whole || n == 0
				if taker < 0 && pathHasPrefix(oe.E.Path(), w.E.Path()) && readingToo(w.E, oe.E) == w.E {
					taker = i
				}
			}
		}
		if !whole || !shorter || taker < 0 {
			continue
		}
		dropped[p.at] = true
		took[taker] = unionNames(took[taker], oe.CutNames)
		meetMark(&marks, taker, list[taker].mark, oe.mark)
		for _, i := range kept[key{param: oe.E.Param, mods: oe.E.Mods()}] {
			meetMark(&marks, i, list[i].mark, oe.mark) // the whole reads the part too
		}
		k := key{param: oe.E.Param, mods: oe.E.Mods()}
		cut[k] = unionNames(cut[k], oe.CutNames)
	}
	if !slices.Contains(dropped, true) {
		return list
	}
	out := list[:0:0]
	for i, oe := range list {
		if dropped[i] {
			continue
		}
		oe.CutNames = unionNames(oe.CutNames, took[i])
		if m, ok := marks[i]; ok {
			oe.mark = m
		}
		if oe.E.Kind == Param && oe.E.Path() == "" {
			oe.CutNames = unionNames(oe.CutNames, cut[key{param: oe.E.Param, mods: oe.E.Mods()}])
		}
		out = append(out, oe)
	}
	return out
}

// meetMark notes in marks that the element at the place i, which has the mark have, stands for one with the mark
// dropped too. An element without a mark keeps none.
func meetMark(marks *map[int]flowMark, i int, have, dropped flowMark) {
	if have == 0 {
		return
	}
	if m, ok := (*marks)[i]; ok {
		have = m
	}
	if *marks == nil {
		*marks = map[int]flowMark{}
	}
	(*marks)[i] = have.meet(dropped)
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
