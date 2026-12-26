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

// rowRef is the row at index of a section of a rule file.
type rowRef struct {
	section string
	index   int
}

// note says that something was made of the current row (converter.from).
func (c *converter) note() { c.made[c.from] = true }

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

	fileContent []fileContentUse
	// readAnyway are the functions whose rows stand only where their bodies are not read.
	readAnyway []map[string]any

	// from is the row that is being converted, and made the rows that something was made of (note).
	from rowRef
	made map[rowRef]bool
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
// of that is left out: a model file would say that it comes from somewhere else. origin, decided_at and model_version
// are not among it: they are dropped, since the file that holds a row says whose it is. Generated rows are left out.
func provenance(p model.Provenance) (said map[string]any, unknown []string) {
	said = map[string]any{}
	for _, key := range setKeys(p) {
		switch {
		// the origin of generated rows goes with their decisions, which a model file does not hold
		case key == "origin" && p.Origin == model.OriginGenerated:
			unknown = append(unknown, "origin "+p.Origin)
		// a model file does not say who wrote a row: the file that holds it does
		case key == "origin", key == "decided_at", key == "model_version":
		case key == "rationale":
			said[key] = p.Rationale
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
		c.note()
		return row
	}
	c.note()
	// an entry has one rationale: rows that are joined keep each of theirs
	if why, ok := said["rationale"].(string); ok && !slices.Contains(c.whys[kind+" "+name], why) {
		c.whys[kind+" "+name] = append(c.whys[kind+" "+name], why)
		row["rationale"] = strings.Join(c.whys[kind+" "+name], "; ")
	}
	return row
}

func push(row map[string]any, key string, v any) {
	list, _ := row[key].([]any)
	row[key] = append(list, v)
}

// convert turns one rule set, of a file named `<lang>-<name>.yaml`, into a model file.
func convert(rs *model.RuleSet) (*converted, error) {
	name := strings.TrimPrefix(rs.Origin, "builtin:")
	language, _, _ := strings.Cut(name, "-")
	id, _, _ := strings.Cut(rs.Name, "@")
	c := &converter{rs: rs, lang: language, left: counts{}, byName: map[string]map[string]any{}, whys: map[string][]string{}, made: map[rowRef]bool{}, done: model.RuleSet{Name: id, Origin: rs.Origin, DefaultOrigin: rs.DefaultOrigin}}
	for _, key := range setKeys(*rs, append(factKeys, "ruleset", "origin", "pack", "verified_versions", "rejected", "deferred", "sources", "propagators", "sanitizers", "sinks", "body_replaced_packages", "read_impls", "self_first")...) {
		n := 1
		for i, v := 0, reflect.ValueOf(*rs); i < v.NumField(); i++ {
			if tag, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("yaml"), ","); tag == key && v.Field(i).Kind() == reflect.Slice {
				n = v.Field(i).Len()
			}
		}
		c.left[key] += n
	}
	c.selfFirst()
	for i, s := range rs.Sources {
		c.from = rowRef{"sources", i}
		c.source(s)
	}
	for i, p := range rs.Propagators {
		c.from = rowRef{"propagators", i}
		c.propagator(p)
	}
	for i := range rs.Sanitizers {
		c.from = rowRef{"sanitizers", i}
		c.sanitizer(i)
	}
	for i, s := range rs.Sinks {
		c.from = rowRef{"sinks", i}
		c.sink(s)
	}
	doc := map[string]any{"model": id, "language": language}
	c.file(doc)
	if facts := c.facts(); facts != nil {
		doc["facts"] = facts
	}
	doc["entries"] = append(append([]map[string]any{}, c.types...), c.functions...)
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &converted{name: name, data: data, done: &c.done, left: c.left, fileContent: c.fileContent}, nil
}
