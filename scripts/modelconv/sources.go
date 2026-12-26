package main

import (
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// sourceShape is how a model file says one row of sources: the keys of the row that it says, why it cannot say the row,
// and what writes the row with one of its labels.
type sourceShape struct {
	known  []string
	cannot []string
	write  func(label string, said map[string]any)
}

// source converts a row of sources. A row with anything that a model file cannot say is counted and left out.
func (c *converter) source(s model.Source) {
	var shape sourceShape
	switch s.Kind {
	case model.KindCallResult:
		shape = c.callResult(s)
	case model.KindCallbackParam:
		shape = c.callbackParam(s)
	case model.KindParamType:
		shape = c.paramType(s)
	case model.KindField:
		shape = c.field(s)
	case model.KindParam:
		switch {
		case s.Marker != "":
			shape = c.marker(s)
		case s.Extends != "":
			shape = c.extends(s)
		default:
			shape = c.param(s)
		}
	default:
		c.left["kind: "+s.Kind]++
		return
	}
	said, unknown := unsaid(s, shape)
	if len(unknown) > 0 {
		for _, k := range unknown {
			c.left[k]++
		}
		return
	}
	c.done.Sources = append(c.done.Sources, s)
	for _, l := range s.Labels {
		shape.write(labelNames[l], said)
	}
}

// unsaid is what a row says of where it comes from, and why a model file cannot say the row, nothing where it can.
func unsaid(s model.Source, shape sourceShape) (said map[string]any, unknown []string) {
	said, unknown = provenance(s.Provenance)
	unknown = append(unknown, shape.cannot...)
	unknown = append(unknown, setKeys(s, append(shape.known, "kind", "labels")...)...)
	for _, l := range s.Labels {
		if labelNames[l] == "" {
			unknown = append(unknown, "label "+l)
		}
	}
	return said, unknown
}

func use(label, at string) map[string]any { return map[string]any{"label": label, "at": at} }

func asParameter(label string) map[string]any {
	return map[string]any{"label": label, "as": "parameter"}
}

// set puts v at key where it says something.
func set[T comparable](item map[string]any, key string, v T) {
	var zero T
	if v != zero {
		item[key] = v
	}
}

func (c *converter) callResult(s model.Source) sourceShape {
	shape := sourceShape{known: []string{"symbol", "out"}}
	// a function of a model file gives values at its result or at its arguments, not both
	if len(s.Out) > 0 && slices.ContainsFunc(c.rs.Sources, func(o model.Source) bool {
		return o.Kind == model.KindCallResult && o.Symbol == s.Symbol && len(o.Out) == 0
	}) {
		shape.cannot = []string{"out beside a result"}
	}
	shape.write = func(label string, said map[string]any) {
		row := c.row("function", s.Symbol, said)
		if len(s.Out) == 0 {
			push(row, "value_from", use(label, "result"))
		}
		for _, i := range s.Out {
			push(row, "value_from", use(label, fmt.Sprintf("arg%d", i)))
		}
	}
	return shape
}

// callbackParam writes a range that ends as each of its arguments, and one that does not end as `argN...`, or `args`
// where it starts at the first argument.
func (c *converter) callbackParam(s model.Source) sourceShape {
	shape := sourceShape{known: []string{"symbol", "operand", "from", "to"}}
	from := 0
	if s.From != nil {
		from = *s.From
	}
	var places []string
	switch {
	case s.To != nil:
		for i := from; i <= *s.To; i++ {
			places = append(places, fmt.Sprintf("arg%d", i))
		}
	case from == 0:
		places = []string{"args"}
	default:
		places = []string{fmt.Sprintf("arg%d...", from)}
	}
	shape.write = func(label string, said map[string]any) {
		var uses []any
		for _, at := range places {
			uses = append(uses, use(label, at))
		}
		push(c.row("function", s.Symbol, said), "callbacks",
			map[string]any{"function_at": fmt.Sprintf("arg%d", *s.Operand), "value_from": uses})
	}
	return shape
}

func (c *converter) paramType(s model.Source) sourceShape {
	return sourceShape{known: []string{"type", "siblings", "siblings_func"}, write: func(label string, said map[string]any) {
		item := asParameter(label)
		set(item, "siblings", s.Siblings)
		set(item, "siblings_func", s.SiblingsFunc.String())
		push(c.row("type", s.Type, said), "value_from", item)
	}}
}

// field writes the row of one field with the labels of the row of every field of its type too: in a model file the row
// of a field wins over that one, while the rows of a rule file add up.
func (c *converter) field(s model.Source) sourceShape {
	return sourceShape{known: []string{"field"}, write: func(label string, said map[string]any) {
		rows := map[string][]model.Source{}
		for _, o := range c.rs.Sources {
			// a row that is left out gives its labels to no other one
			if _, unknown := unsaid(o, c.field(o)); o.Kind == model.KindField && len(unknown) == 0 {
				rows[o.Field] = append(rows[o.Field], o)
			}
		}
		labels := []string{label}
		for _, o := range model.FieldSources(rows, s.Field) {
			for _, l := range o.Labels {
				labels = append(labels, labelNames[l])
			}
		}
		row := c.row("field", s.Field, said)
		for _, name := range labels {
			item := map[string]any{"label": name}
			have, _ := row["value_from"].([]any)
			if !slices.ContainsFunc(have, func(v any) bool { return v.(map[string]any)["label"] == name }) {
				push(row, "value_from", item)
			}
		}
	}}
}

// param converts a rule that names a function and the parameters that it receives.
func (c *converter) param(s model.Source) sourceShape {
	shape := sourceShape{known: []string{"symbol", "params", "recv"}}
	// the rows of Rust count self as arg0, and a rule file does not say whether the function has one
	if c.lang == "rust" {
		shape.cannot = append(shape.cannot, "kind: param of rust")
	}
	// in a model file a row that names a parameter wins over the rows of types and markers, which a rule file adds up
	if slices.ContainsFunc(c.rs.Sources, func(o model.Source) bool {
		broad := o.Kind == model.KindParamType || o.Marker != "" || o.Extends != ""
		return broad && slices.ContainsFunc(o.Labels, func(l string) bool { return !slices.Contains(s.Labels, l) })
	}) {
		shape.cannot = append(shape.cannot, "kind: param beside a broad rule")
	}
	shape.write = func(label string, said map[string]any) {
		var places []string
		if s.Recv {
			places = append(places, "recv")
		}
		for _, i := range s.Params {
			places = append(places, fmt.Sprintf("arg%d", i))
		}
		for _, at := range places {
			item := asParameter(label)
			item["at"] = at
			push(c.row("function", s.Symbol, said), "value_from", item)
		}
	}
	return shape
}

func (c *converter) marker(s model.Source) sourceShape {
	shape := sourceShape{known: []string{"marker", "marker_call", "match"}}
	if !modelfile.HasMarkers(c.lang) {
		shape.cannot = []string{"marker of " + c.lang}
	}
	shape.write = func(label string, said map[string]any) {
		item := asParameter(label)
		set(item, "marker_call", s.MarkerCall)
		push(c.row("marker", s.Marker, said), "value_from", item)
	}
	return shape
}

func (c *converter) extends(s model.Source) sourceShape {
	return sourceShape{known: []string{"extends", "with_param_type", "exclude_methods", "marker_call"},
		write: func(label string, said map[string]any) {
			item := map[string]any{"label": label, "as": "subtype_parameter", "with_param_type": s.WithParamType}
			set(item, "marker_call", s.MarkerCall)
			if len(s.ExcludeMethods) > 0 {
				item["exclude_methods"] = s.ExcludeMethods
			}
			push(c.row("type", s.Extends, said), "value_from", item)
		}}
}
