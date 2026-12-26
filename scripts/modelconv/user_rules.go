package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// ownSinks are the categories of a user's file that rivus has no rule of. Each becomes a rule of that id, about a use
// label of the user's own, from every source.
type ownSinks map[string]bool

func (o ownSinks) label(category string) string { return "migrated/sink." + category }

// sink converts a sink. One of a category of the user's own is written as a sink of resource_name, which takes every
// source too, and then gets the label of its category.
func (o ownSinks) sink(c *converter, s model.Sink) {
	if slices.ContainsFunc(sinkRules, func(r sinkRule) bool { return r.id == s.Category }) {
		c.sink(s)
		return
	}
	if len(s.Accepts) > 0 {
		c.left["accepts with a category of your own"]++
		return
	}
	category := s.Category
	s.Category = "resource_name"
	had, _ := c.byName["function "+s.Symbol]["used_as"].([]any)
	c.sink(s)
	uses, _ := c.byName["function "+s.Symbol]["used_as"].([]any)
	for _, use := range uses[len(had):] {
		use.(map[string]any)["label"] = o.label(category)
		o[category] = true
	}
}

// write adds to out the model file of the entries of c, and the rule file: the rules of the own categories, and what the
// bundled rules are extended by. A sink of a user's function with a category of rivus takes file.content too, which a
// bundled rule says by naming the function.
func (o ownSinks) write(c *converter, path string, out *userConversion) error {
	var rules, uses, sources []map[string]any
	stem := strings.TrimSuffix(path, ".yaml")
	for _, category := range slices.Sorted(maps.Keys(o)) {
		uses = append(uses, map[string]any{"name": o.label(category), "means": "a sink of " + category})
		rules = append(rules, map[string]any{"rule": category, "pairs": []map[string]any{{
			"pair": "input", "value_from": labelList("*"), "used_as": labelList(o.label(category)),
		}}})
	}
	for _, r := range sinkRules {
		var named []map[string]any
		for _, u := range c.fileContent {
			if u.rule == r.id {
				named = append(named, map[string]any{"function": u.function, "at": u.at})
			}
		}
		if named != nil {
			// a rule names each pair once, so the name is the file's own: two converted files are read together
			rules = append(rules, map[string]any{"extend": r.id, "add": map[string]any{"pairs": []map[string]any{{
				"pair": "migrated_file_content/" + stem, "value_from": labelList("file.content"), "used_as": named,
			}}}})
		}
	}
	for _, old := range slices.Sorted(maps.Keys(out.renamed)) {
		sources = append(sources, map[string]any{"name": out.renamed[old], "means": "a value of " + old})
	}

	add := func(suffix string, doc map[string]any) error {
		data, err := yaml.Marshal(doc)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		out.files = append(out.files, modelfile.File{Name: stem + suffix, Data: data})
		return nil
	}
	if entries := append(append([]map[string]any{}, c.types...), c.functions...); len(entries) > 0 {
		doc := map[string]any{"model": "migrated/" + stem, "language": c.lang, "entries": entries}
		labels := map[string]any{}
		if uses != nil {
			labels["used_as"] = uses
		}
		if sources != nil {
			labels["value_from"] = sources
		}
		if len(labels) > 0 {
			doc["labels"] = labels
		}
		if err := add(".model.yaml", doc); err != nil {
			return err
		}
	}
	if len(rules) > 0 {
		return add(".rules.yaml", map[string]any{"rules": rules})
	}
	return nil
}
