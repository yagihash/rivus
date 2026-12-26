package main

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// caveatChecks is the check of each function whose flow has a caveat: a model file says a caveat on a check, and the
// current rows do not say which check theirs is about.
var caveatChecks = map[string]string{
	"text/template.JSEscaper": "js.string_escaped",
	"html/template.JSEscaper": "js.string_escaped",
}

// escaped is what the analysis calls the values that the check of a caveat is added to.
const escaped = "user_input"

// propagator converts a row of flows. A key that cannot be converted leaves the whole row out, since it can change what
// the flows mean.
func (c *converter) propagator(p model.Propagator) {
	said, unknown := provenance(p.Provenance)
	unknown = append(unknown, setKeys(p, "symbol", "flows", "pure", "calls", "numeric_flows", "flows_unless_body",
		"reorders", "shared_fields", "boundary")...)
	for _, f := range slices.Concat(p.Flows, p.NumericFlows) {
		// a flow can be written to what a writer was given, not read from it
		if strings.HasSuffix(f.From, model.ContentSuffix) {
			unknown = append(unknown, "flows from .content")
		}
	}
	for _, f := range p.NumericFlows {
		for _, key := range setKeys(f, modelfile.NumericMoveKeys()...) {
			unknown = append(unknown, "numeric_flows with "+key)
		}
	}
	unknown = append(unknown, c.cannotSayOfSelf(p)...)
	calls, unsaid := callItems(p.Calls)
	unknown = append(unknown, unsaid...)
	plain, checked, ok := c.splitCaveats(p)
	if !ok {
		unknown = append(unknown, "context_dependent")
	}
	if p.Boundary != "" && p.Boundary != model.BoundaryStoredData {
		unknown = append(unknown, "boundary "+p.Boundary)
	}
	// a model file says it of the function, so every row of the function has to say it, and none of them may have a check
	if p.FlowsUnlessBody && (len(checked) > 0 ||
		slices.ContainsFunc(c.rs.Propagators, func(o model.Propagator) bool { return o.Symbol == p.Symbol && !o.FlowsUnlessBody }) ||
		slices.ContainsFunc(c.rs.Sanitizers, func(s model.Sanitizer) bool { return s.Symbol == p.Symbol })) {
		unknown = append(unknown, "flows_unless_body")
	}
	// these stand beside what the function moves, which a row of calls alone does not say without them
	if len(p.Flows) == 0 && !p.Pure {
		unknown = append(unknown, setKeys(p, "origin", "decided_at", "rationale", "model_version", "decision", "symbol",
			"calls", "flows", "pure")...)
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		for _, k := range slices.Compact(unknown) {
			c.left[k]++
		}
		return
	}
	if len(p.Flows) == 0 && !p.Pure && len(p.Calls) == 0 {
		return
	}
	row := c.row("function", p.Symbol, said)
	if len(checked) > 0 {
		c.caveats(row, p, checked)
	}
	p.Flows = plain
	if len(plain) > 0 || p.Pure || len(p.Calls) > 0 {
		c.done.Propagators = append(c.done.Propagators, p)
	}
	// a flow of another row of the function says more than that nothing moves
	if p.Pure && row["moves"] == nil {
		row["moves"] = "none"
	}
	for _, f := range slices.Concat(plain, checked) {
		f.ContextDependent = "" // the check says it
		push(row, "moves", keys(f, setKeys(f)))
	}
	for _, f := range p.NumericFlows {
		push(row, "numeric_moves", keys(f, setKeys(f)))
	}
	for _, item := range calls {
		push(row, "calls", item)
	}
	if p.Reorders {
		row["reorders"] = true
	}
	for _, field := range p.SharedFields {
		if list, _ := row["shared_fields"].([]any); !slices.Contains(list, any(field)) {
			push(row, "shared_fields", field)
		}
	}
	if p.Boundary != "" {
		// the call is noted, not a place of it, so `at` is any place
		push(row, "value_from", map[string]any{"label": "store.read", "at": "args"})
	}
	if p.FlowsUnlessBody {
		c.readAnyway = append(c.readAnyway, map[string]any{"function": p.Symbol})
	}
}

// keys are the set keys of a flow, as a file writes them.
func keys(f model.Flow, names []string) map[string]any {
	out := map[string]any{}
	for _, key := range names {
		out[key] = fieldOf(f, key)
	}
	return out
}

// splitCaveats parts the flows that a check with a caveat covers from the others. It says false where a model file
// cannot say the caveats of the row: a check is at a place, so it is on every flow that writes there.
func (c *converter) splitCaveats(p model.Propagator) (plain, checked []model.Flow, ok bool) {
	for _, f := range p.Flows {
		if f.ContextDependent == "" {
			continue
		}
		// a flow with a check collects what it reads into the root, so it cannot keep a shape
		if caveatChecks[p.Symbol] == "" || f.KeepShape || f.SameShape || f.SameShapeIfTarget {
			return nil, nil, false
		}
		for _, o := range p.Flows {
			whole, part := modelfile.CheckCovers(f.To, o.To)
			if part || whole && o.ContextDependent != f.ContextDependent {
				return nil, nil, false
			}
		}
		// what a call returns cannot be checked
		for _, call := range p.Calls {
			if whole, part := modelfile.CheckCovers(f.To, call.Ret); whole || part {
				return nil, nil, false
			}
		}
		for _, n := range p.NumericFlows {
			if whole, part := modelfile.CheckCovers(f.To, n.To); whole || part {
				return nil, nil, false
			}
		}
	}
	for _, f := range p.Flows {
		if f.ContextDependent == "" {
			plain = append(plain, f)
		} else {
			checked = append(checked, f)
		}
	}
	// the keys beside the flows need a flow that no check covers
	needsPlain := len(p.NumericFlows) > 0 || p.Reorders || len(p.SharedFields) > 0 || p.Boundary != ""
	return plain, checked, len(checked) == 0 || len(plain) > 0 || !needsPlain
}

// caveats says the flows with a caveat as a check that the row adds. In the rule set they are the flows of a sanitizer
// that no rule hides on. As the escapers that already have a sanitizer row, it adds the check to what a user sent only:
// added to the content of a file, it would take that value to the sinks of user input.
func (c *converter) caveats(row map[string]any, p model.Propagator, checked []model.Flow) {
	label := caveatChecks[p.Symbol]
	name, _ := modelfile.CurrentName(modelfile.RoleCheck, label)
	at := map[string]bool{}
	for _, f := range checked {
		if !at[f.To] {
			at[f.To] = true
			push(row, "adds_check", map[string]any{"label": label, "at": f.To, "only_on_values_from": modelfile.LabelsCalled(escaped),
				"caveat": map[string]any{"when_used_as": []string{"html.*"}, "says": f.ContextDependent}})
		}
	}
	c.done.Sanitizers = append(c.done.Sanitizers, model.Sanitizer{Provenance: p.Provenance, Symbol: p.Symbol, Flows: checked,
		Drops: []string{escaped}, Adds: []string{name}, Neutralises: &[]string{}})
}
