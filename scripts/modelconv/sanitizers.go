package main

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// sanitizer converts a row of a sanitizer that no rule hides on (`neutralises: []`): its flows are moves of the row, and
// the labels that it adds are checks at the places they write to, on the values from what it drops. A row that a model
// file cannot say the same way is counted and left out whole.
//
// A check is at a place, so it is on every move that writes there, and so is its caveat: a flow without the caveat of
// another flow to the same place gets it too. A flow to another place does not.
func (c *converter) sanitizer(i int) {
	s := c.rs.Sanitizers[i]
	said, unknown := provenance(s.Provenance)
	unknown = append(unknown, setKeys(s, "symbol", "drops", "adds", "neutralises", "flows")...)
	switch {
	case s.Neutralises == nil:
		unknown = append(unknown, "no neutralises")
	case len(*s.Neutralises) > 0:
		unknown = append(unknown, "neutralises")
	}
	only, unsaid := labelsOf(modelfile.RoleSource, "drops", s.Drops)
	unknown = append(unknown, unsaid...)
	added, unsaid := labelsOf(modelfile.RoleCheck, "adds", s.Adds)
	unknown = append(unknown, unsaid...)
	if len(s.Drops) == 0 {
		unknown = append(unknown, "no drops")
	}
	if len(s.Adds) == 0 {
		unknown = append(unknown, "no adds")
	}
	// the method of a row without flows also moves its receiver
	flows := slices.Clone(s.FlowsFor(true))
	unknown = append(unknown, c.cannotSayOfSelf(model.Propagator{Flows: flows})...)
	// the caveat of the check at the place of each flow
	caveats := make([]string, len(flows))
	for j, f := range flows {
		if strings.HasSuffix(f.From, model.ContentSuffix) {
			unknown = append(unknown, "flows from .content")
		}
		for _, o := range flows {
			if o.ContextDependent == "" || !reaches(f.To, o.To) {
				continue
			}
			if caveats[j] != "" && caveats[j] != o.ContextDependent {
				unknown = append(unknown, "context_dependent")
			}
			caveats[j] = o.ContextDependent
		}
		if !modelfile.CanCheckAt(f.To) {
			unknown = append(unknown, "flows to a place without a check")
		}
		// the check of a place inside another one would not be of the whole of what moves there
		if slices.ContainsFunc(flows, func(o model.Flow) bool { _, part := modelfile.CheckCovers(f.To, o.To); return part }) {
			unknown = append(unknown, "flows to a part of another")
		}
		// a check would also be on what the other rows of the function move there
		if slices.ContainsFunc(c.rs.Propagators, func(p model.Propagator) bool {
			return p.Symbol == s.Symbol && (checkReachesBeside(f.To, p) ||
				slices.ContainsFunc(p.Flows, func(o model.Flow) bool { return reaches(f.To, o.To) }))
		}) {
			unknown = append(unknown, "flows where a propagator of the function moves")
		}
		for j, other := range c.rs.Sanitizers {
			if j != i && other.Symbol == s.Symbol &&
				slices.ContainsFunc(other.FlowsFor(true), func(o model.Flow) bool { return reaches(f.To, o.To) }) {
				unknown = append(unknown, "flows where another sanitizer of the function moves")
			}
		}
	}
	// a model file of such a language reads the implementations of every function that has moves, a rule file those of
	// the functions that have a propagator: a sanitizer alone would no longer say that the bodies are clean
	if c.rs.ReadImpls && !slices.ContainsFunc(c.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == s.Symbol }) {
		unknown = append(unknown, "read_impls")
	}
	// `moves: none` would be lost beside moves
	if slices.ContainsFunc(c.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == s.Symbol && p.Pure }) {
		unknown = append(unknown, "beside pure")
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		for _, k := range slices.Compact(unknown) {
			c.left[k]++
		}
		return
	}
	row := c.row("function", s.Symbol, said)
	checked := map[string]bool{}
	for j, f := range flows {
		flows[j].ContextDependent = caveats[j]
		f.ContextDependent = "" // the check says it
		push(row, "moves", keys(f, setKeys(f)))
		if !checked[f.To] {
			checked[f.To] = true
			for _, label := range added {
				push(row, "adds_check", checkItem(label, f.To, only, caveats[j]))
			}
		}
	}
	s.Flows = flows
	s.Drops, s.Adds = slices.Sorted(slices.Values(s.Drops)), slices.Sorted(slices.Values(s.Adds))
	c.done.Sanitizers = append(c.done.Sanitizers, s)
}

// checkItem is an item of adds_check: the check label at the place, on the values from only, with a caveat that the
// uses of HTML show.
func checkItem(label, at string, only []string, caveat string) map[string]any {
	item := map[string]any{"label": label, "at": at, "only_on_values_from": only}
	if caveat != "" {
		item["caveat"] = map[string]any{"when_used_as": []string{"html.*"}, "says": caveat}
	}
	return item
}

// labelsOf are the labels of the new format for the names that the analysis has, and what is said of the names that
// have none.
func labelsOf(role modelfile.Role, key string, names []string) (labels, unsaid []string) {
	for _, name := range names {
		called := modelfile.LabelsCalled(role, name)
		if len(called) == 0 {
			unsaid = append(unsaid, key+" "+name)
		}
		labels = append(labels, called...)
	}
	return labels, unsaid
}

// reaches says whether a check at `at` covers some of what moves to `to`.
func reaches(at, to string) bool {
	whole, part := modelfile.CheckCovers(at, to)
	return whole || part
}

// checkReachesBeside says whether a check at `at` would cover what the row does other than its flows: what a call of it
// returns, which cannot be checked, and what moves of numbers.
func checkReachesBeside(at string, p model.Propagator) bool {
	return slices.ContainsFunc(p.Calls, func(call model.CallRow) bool { return reaches(at, call.Ret) }) ||
		slices.ContainsFunc(p.NumericFlows, func(n model.Flow) bool { return reaches(at, n.To) })
}
