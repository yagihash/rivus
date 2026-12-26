package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// counts is how much of a file is not converted, by the key that stops it.
type counts map[string]int

func (c counts) add(o counts) {
	for k, n := range o {
		c[k] += n
	}
}

// converted is one rule file as a model file.
type converted struct {
	name string // of the file
	data []byte
	// done is what of the rule set the model file says, in the current form.
	done *model.RuleSet
	left counts
	// fileContent is what the rule file has to name of the sinks of this file.
	fileContent []fileContentUse
}

// labelNames are the labels of the new format for the current ones. The current files do not say which kind of input a
// value is, so user_input becomes one of the labels that the analysis calls so.
var labelNames = map[string]string{"user_input": "http.request", "file_content": "file.content"}

// setKeys are the YAML keys of the fields of v that are set, but for those named.
func setKeys(v any, known ...string) []string {
	var out []string
	rv := reflect.ValueOf(v)
	for i := range rv.NumField() {
		f := rv.Type().Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if !f.IsExported() || f.Anonymous || key == "-" || rv.Field(i).IsZero() || slices.Contains(known, key) {
			continue
		}
		out = append(out, key)
	}
	return out
}

type converter struct {
	rs        *model.RuleSet
	lang      string
	done      model.RuleSet
	left      counts
	functions []map[string]any
	types     []map[string]any
	byName    map[string]map[string]any
	whys      map[string][]string // the rationales of each entry of byName
	err       error

	fileContent []fileContentUse
}

// fieldOf is the field of the struct v that the YAML key names.
func fieldOf(v any, key string) any {
	rv := reflect.ValueOf(v)
	for i := range rv.NumField() {
		if tag, _, _ := strings.Cut(rv.Type().Field(i).Tag.Get("yaml"), ","); tag == key {
			return rv.Field(i).Interface()
		}
	}
	return nil
}

// provenance is what an entry says of where a rule comes from, and what of it a model file cannot say. A rule with any
// of that is left out: a model file would say that it comes from somewhere else.
func provenance(p model.Provenance) (said map[string]any, unknown []string) {
	said = map[string]any{}
	for _, key := range setKeys(p) {
		switch {
		// the origin of generated rows goes with their decisions, which a model file does not hold
		case key == "origin" && p.Origin == model.OriginGenerated:
			unknown = append(unknown, "origin "+p.Origin)
		case key == "origin", key == "decided_at", key == "rationale", key == "model_version":
			said[key] = fieldOf(p, key)
		default:
			unknown = append(unknown, key)
		}
	}
	return said, unknown
}

// row is the entry of a function or of a type, one for each name, with where its rules come from.
func (c *converter) row(kind, name string, said map[string]any) map[string]any {
	row := c.byName[kind+" "+name]
	if row == nil {
		row = map[string]any{kind: name}
		for k, v := range said {
			row[k] = v
		}
		c.byName[kind+" "+name] = row
		if why, ok := said["rationale"].(string); ok {
			c.whys[kind+" "+name] = []string{why}
		}
		if kind == "type" {
			c.types = append(c.types, row)
		} else {
			c.functions = append(c.functions, row)
		}
		return row
	}
	// an entry has one rationale: rows that are joined keep each of theirs
	if why, ok := said["rationale"].(string); ok && !slices.Contains(c.whys[kind+" "+name], why) {
		c.whys[kind+" "+name] = append(c.whys[kind+" "+name], why)
		row["rationale"] = strings.Join(c.whys[kind+" "+name], "; ")
	}
	for _, k := range []string{"origin", "decided_at", "model_version"} {
		if row[k] != said[k] {
			c.err = fmt.Errorf("%s: the rows of %s differ in %s", c.rs.Origin, name, k)
		}
	}
	return row
}

func push(row map[string]any, key string, v any) {
	list, _ := row[key].([]any)
	row[key] = append(list, v)
}

func (c *converter) source(s model.Source) {
	var known []string
	switch s.Kind {
	case model.KindCallResult:
		known = []string{"symbol", "out"}
	case model.KindCallbackParam:
		known = []string{"symbol", "operand", "from", "to"}
	case model.KindParamType:
		known = []string{"type"}
	default:
		c.left["kind: "+s.Kind]++
		return
	}
	said, unknown := provenance(s.Provenance)
	unknown = append(unknown, setKeys(s, append(known, "kind", "labels")...)...)
	if s.Kind == model.KindCallbackParam && (s.From == nil) != (s.To == nil) || s.From != nil && s.To != nil && *s.From != *s.To {
		unknown = append(unknown, "from and to that differ")
	}
	for _, l := range s.Labels {
		if labelNames[l] == "" {
			unknown = append(unknown, "label "+l)
		}
	}
	if len(unknown) > 0 {
		for _, k := range unknown {
			c.left[k]++
		}
		return
	}
	c.done.Sources = append(c.done.Sources, s)
	for _, l := range s.Labels {
		use := func(at string) map[string]any { return map[string]any{"label": labelNames[l], "at": at} }
		switch {
		case s.Kind == model.KindParamType:
			push(c.row("type", s.Type, said), "value_from", map[string]any{"label": labelNames[l], "as": "parameter"})
		case s.Kind == model.KindCallbackParam:
			at := "args"
			if s.From != nil {
				at = fmt.Sprintf("arg%d", *s.From)
			}
			push(c.row("function", s.Symbol, said), "callbacks",
				map[string]any{"function_at": fmt.Sprintf("arg%d", *s.Operand), "value_from": []any{use(at)}})
		case len(s.Out) == 0:
			push(c.row("function", s.Symbol, said), "value_from", use("result"))
		default:
			for _, i := range s.Out {
				push(c.row("function", s.Symbol, said), "value_from", use(fmt.Sprintf("arg%d", i)))
			}
		}
	}
}

// propagator converts the flows of a row. Its calls and numeric flows are counted and left out; any other key that is
// not converted leaves the whole row out, since it can change what the flows mean.
func (c *converter) propagator(p model.Propagator) {
	said, unknown := provenance(p.Provenance)
	unknown = append(unknown, setKeys(p, "symbol", "flows", "pure", "calls", "numeric_flows")...)
	for _, f := range p.Flows {
		if f.ContextDependent != "" {
			unknown = append(unknown, "context_dependent")
		}
		// a flow can be written to what a writer was given, not read from it
		if strings.HasSuffix(f.From, model.ContentSuffix) {
			unknown = append(unknown, "flows from .content")
		}
	}
	if len(unknown) > 0 {
		for _, k := range slices.Compact(unknown) {
			c.left[k]++
		}
		return
	}
	if len(p.Calls) > 0 {
		c.left["calls"]++
		p.Calls = nil
	}
	if len(p.NumericFlows) > 0 {
		c.left["numeric_flows"]++
		p.NumericFlows = nil
	}
	if len(p.Flows) == 0 && !p.Pure {
		return
	}
	c.done.Propagators = append(c.done.Propagators, p)
	row := c.row("function", p.Symbol, said)
	if p.Pure {
		row["moves"] = "none"
	}
	for _, f := range p.Flows {
		flow := map[string]any{}
		for _, key := range setKeys(f) {
			flow[key] = fieldOf(f, key)
		}
		push(row, "moves", flow)
	}
}

// file says what is about the file: the library that loads it, the bodies that it replaces and what it was compared with.
func (c *converter) file(doc map[string]any) {
	module, how := "", "snippets"
	if p := c.rs.Pack; p != nil {
		module = p.Dependencies[0]
		doc["library"] = map[string]any{"module": module}
		if n := len(p.Dependencies) - 1; n > 0 {
			c.left["pack.dependencies after the first"] += n
		}
		c.done.Pack = &model.Pack{Name: p.Name, Lang: p.Lang, Dependencies: []string{module}}
	}
	// a model file replaces all of its module, not packages that are chosen
	if b := c.rs.BodyReplaced; len(b) == 1 && module != "" && b[0].Package == module+model.Subpackages && !b[0].OwnCode {
		doc["bodies"] = map[string]any{"default": "replaced_by_rows", "reason": b[0].Reason}
		c.done.BodyReplaced, how = b, "compared_with_bodies"
	} else if len(b) > 0 {
		c.left["body_replaced_packages"] += len(b)
		how = "compared_with_bodies"
	}
	var checked []any
	for _, v := range c.rs.VerifiedVersions {
		if v.CheckedWith == "" {
			c.left["verified_versions without checked_with"]++
			continue
		}
		c.done.VerifiedVersions = append(c.done.VerifiedVersions, v)
		// the current files do not say how the rows were compared
		checked = append(checked, map[string]any{"package": v.Package, "versions": v.Versions, "checked_with": v.CheckedWith, "how": how, "on": v.Checked})
	}
	if checked != nil {
		doc["checked"] = checked
	}
	record := map[string]any{}
	if len(c.rs.Rejected) > 0 {
		record["rejected"] = c.rs.Rejected
	}
	if len(c.rs.Deferred) > 0 {
		record["deferred"] = c.rs.Deferred
	}
	if len(record) > 0 {
		doc["record_only"] = record
	}
}

// convert turns one rule file that rivus embeds into a model file.
func convert(rs *model.RuleSet) (*converted, error) {
	name := strings.TrimPrefix(rs.Origin, "builtin:")
	language, _, _ := strings.Cut(name, "-")
	id, _, _ := strings.Cut(rs.Name, "@")
	c := &converter{rs: rs, lang: language, left: counts{}, byName: map[string]map[string]any{}, whys: map[string][]string{}, done: model.RuleSet{Name: id, Origin: rs.Origin, DefaultOrigin: rs.DefaultOrigin}}
	for _, key := range setKeys(*rs, "ruleset", "origin", "pack", "verified_versions", "rejected", "deferred", "sources", "propagators", "sinks", "body_replaced_packages") {
		n := 1
		for i, v := 0, reflect.ValueOf(*rs); i < v.NumField(); i++ {
			if tag, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("yaml"), ","); tag == key && v.Field(i).Kind() == reflect.Slice {
				n = v.Field(i).Len()
			}
		}
		c.left[key] += n
	}
	for _, s := range rs.Sources {
		c.source(s)
	}
	for _, p := range rs.Propagators {
		c.propagator(p)
	}
	for _, s := range rs.Sinks {
		c.sink(s)
	}
	doc := map[string]any{"model": id, "language": language}
	c.file(doc)
	doc["entries"] = append(append([]map[string]any{}, c.types...), c.functions...)
	if c.err != nil {
		return nil, c.err
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &converted{name: name, data: data, done: &c.done, left: c.left, fileContent: c.fileContent}, nil
}
