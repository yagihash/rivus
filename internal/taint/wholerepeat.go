package taint

import "strings"

// dropRepeatedParts drops a part that goes further down than another part of the list (Lo/Eq beside Lo) when both, and the whole
// parameter, keep the shape, with the same operations (mods), and the whole is under no condition or under the same ones. A
// recursion that returns what it returns for a child makes such parts anew each round, every child below every other, and
// with three children or more they pass maxOutElems: widen would then take the shape of the whole away, and every field of
// the argument would reach every field of the output. Without them, what is below the second step of the dropped part is
// only where the whole and the shorter part put it: a flow from there to another place of the output is missed.
// A part that no shorter part leads to stays, as do parts below a step that holds a captured value, and parts without a shape.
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
