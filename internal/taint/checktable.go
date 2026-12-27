package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// labelState is what a sanitizer reads of a concrete element: its label and the label it was marked from. An empty
// label stands for every label that no sanitizer names.
type labelState struct{ label, from string }

func (s labelState) String() string {
	if s.from != "" {
		return s.label + "(" + s.from + ")"
	}
	return s.label
}

func compareStates(a, b labelState) int {
	if c := strings.Compare(a.label, b.label); c != 0 {
		return c
	}
	return strings.Compare(a.from, b.from)
}

type checkRow struct {
	in  labelState
	out []labelState // sorted, without repeats; empty: hidden
}

// checkTableRows says what comes out for each state that goes in. Only the states that do not come out as they went
// in have a row; the rows are in the order of their states.
type checkTableRows []checkRow

func (t checkTableRows) row(s labelState) ([]labelState, bool) {
	i, ok := slices.BinarySearchFunc(t, s, func(r checkRow, s labelState) int { return compareStates(r.in, s) })
	if !ok {
		return nil, false
	}
	return t[i].out, true
}

// add puts the row at the end unless the state comes out as it went in.
func (t checkTableRows) add(in labelState, out []labelState) checkTableRows {
	slices.SortFunc(out, compareStates)
	out = slices.Compact(out)
	if len(out) == 1 && out[0] == in {
		return t
	}
	return append(t, checkRow{in, out})
}

// then is the table that does what t and then next do.
func (t checkTableRows) then(next checkTableRows) checkTableRows {
	var states []labelState
	for _, r := range slices.Concat(t, next) {
		states = append(states, r.in)
	}
	slices.SortFunc(states, compareStates)
	var res checkTableRows
	for _, in := range slices.Compact(states) {
		mid, ok := t.row(in)
		if !ok {
			mid = []labelState{in}
		}
		var out []labelState
		for _, m := range mid {
			if o, ok := next.row(m); ok {
				out = append(out, o...)
			} else {
				out = append(out, m)
			}
		}
		res = res.add(in, out)
	}
	return res
}

func (t checkTableRows) applyTo(actual Elem, rules *model.Rules) []Elem {
	in := labelState{actual.Label(), actual.markedFrom()}
	out, ok := t.row(in)
	if !ok && !namedLabel(rules, in.label) {
		out, ok = t.row(labelState{})
	}
	if !ok {
		return []Elem{actual}
	}
	var res []Elem
	for _, o := range out {
		if o.label == "" {
			o = in
		}
		res = append(res, o.elem(actual))
	}
	return res
}

// elem is the element in the state that was made from the element from.
func (s labelState) elem(from Elem) Elem {
	x := RealElem(s.label, from.Origin()).WithChar(from.char)
	x.mods = intern(s.from)
	return x
}

// namedLabel says whether a sanitizer of the rules drops or adds the label.
func namedLabel(rules *model.Rules, label string) bool {
	for _, rows := range rules.Sanitizers {
		for _, r := range rows {
			if slices.Contains(r.Drops, label) || slices.Contains(r.Adds, label) {
				return true
			}
		}
	}
	return false
}

// statesOf is every state that a concrete element can be in under the sanitizers of the rules, in order. Only rows
// that need a table ask for it.
func statesOf(rules *model.Rules) []labelState {
	var states []labelState
	var ops []op
	seen := map[labelState]bool{}
	visit := func(s labelState) {
		if !seen[s] {
			seen[s] = true
			states = append(states, s)
		}
	}
	visit(labelState{})
	for _, rows := range rules.Sanitizers {
		for _, r := range rows {
			ops = append(ops, op{drops: r.Drops, adds: r.Adds, scoped: r.Neutralises != nil})
			for _, l := range slices.Concat(r.Drops, r.Adds) {
				if l != "*" {
					visit(labelState{label: l})
				}
			}
		}
	}
	for i := 0; i < len(states); i++ {
		for _, o := range ops {
			for _, s := range o.step(states[i], rules) {
				visit(s)
			}
		}
	}
	slices.SortFunc(states, compareStates)
	return states
}

// step is what comes out of the sanitizer for a concrete element in the state: the one place that says what a
// sanitizer does to a label.
//
// A sanitizer that drops a label and adds none, and has no neutralises, hides the value also when the label it
// drops is the one the value was marked from: it goes through, whatever marks other sanitizers gave the value.
func (o op) step(s labelState, rules *model.Rules) []labelState {
	var out []labelState
	switch {
	case o.drops1(s.label):
		from := ""
		if o.scoped && s.from == "" && rules.Derived[s.label] == nil {
			from = s.label
		}
		for _, a := range o.adds {
			out = append(out, labelState{a, from})
		}
	case !o.scoped && len(o.adds) == 0 && s.from != "" && o.drops1(s.from):
	case o.scoped && rules.ChainsOnto(s.label, o.drops):
		for _, a := range o.adds {
			out = append(out, labelState{rules.ChainLabel(s.label, a), s.from})
		}
	default:
		out = append(out, s)
	}
	return out
}

func tableOfOp(o op, rules *model.Rules) checkTableRows {
	var t checkTableRows
	for _, s := range statesOf(rules) {
		t = t.add(s, o.step(s, rules))
	}
	return t
}

// asTable is what the pair does, as a table.
func (p checkPair) asTable(rules *model.Rules) checkTableRows {
	t := p.table
	for _, m := range p.marks {
		t = t.then(tableOfOp(m.op(), rules))
	}
	return t
}
