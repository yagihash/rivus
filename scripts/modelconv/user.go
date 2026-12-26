package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// A row of a user's model file replaces the bundled rows of its function, while a row of a rule file adds to them. So a
// row of a function that rivus has rows of is not converted, nor is one that cannot be said: each is listed with its
// line, to be moved by hand, and the rest of the file is converted.

// ownSource is what the name of a source label of a user's own starts with.
const ownSource = "migrated/source."

// byHand is a row, or a key of the whole file, that is to be moved by hand.
type byHand struct {
	file   string
	line   int
	reason string
}

func (h byHand) String() string { return fmt.Sprintf("%s:%d: %s", h.file, h.line, h.reason) }

// userConversion is one user's rule file in the new format.
type userConversion struct {
	files   []modelfile.File  // the model file and the rule file, where there is something for them
	kept    *model.RuleSet    // what of the current file they say, with the new names of its labels
	renamed map[string]string // the new name of each source label of the user's own
	byHand  []byHand
}

// targets are the functions, types, fields and markers that the sets have rows of.
func targets(sets ...*model.RuleSet) map[string]bool {
	out := map[string]bool{}
	for _, rs := range sets {
		for _, s := range rs.Sources {
			out[targetOf(s)] = true
		}
		for _, s := range rs.Sinks {
			out["function "+s.Symbol] = true
		}
		for _, s := range rs.Sanitizers {
			out["function "+s.Symbol] = true
		}
		for _, p := range rs.Propagators {
			out["function "+p.Symbol] = true
		}
	}
	return out
}

func targetOf(s model.Source) string {
	for _, t := range [][2]string{{"type ", s.Type}, {"type ", s.Extends}, {"field ", s.Field}, {"marker ", s.Marker}} {
		if t[1] != "" {
			return t[0] + t[1]
		}
	}
	return "function " + s.Symbol
}

// languageOf is the language of a user's file, which does not say it: that of its first row that names one, sources
// first, then propagators, sanitizers and sinks. The rows of another language are not converted with them.
func languageOf(rs *model.RuleSet) string {
	var names []string
	for _, s := range rs.Sources {
		names = append(names, targetOf(s))
	}
	for _, p := range rs.Propagators {
		names = append(names, "function "+p.Symbol)
	}
	for _, s := range rs.Sanitizers {
		names = append(names, "function "+s.Symbol)
	}
	for _, s := range rs.Sinks {
		names = append(names, "function "+s.Symbol)
	}
	for _, n := range names {
		if l := languageOfTarget(n); l != "" {
			return l
		}
	}
	return model.LangGo
}

// languageOfTarget is "" for a marker, which is a pattern of method names and names no language.
func languageOfTarget(target string) string {
	kind, name, _ := strings.Cut(target, " ")
	if kind == "marker" {
		return ""
	}
	return string(ir.LangOf(ir.FuncID(name)))
}

// rowLines are the lines of the keys of a rule file, and of each item of those that are lists.
func rowLines(data []byte) (keys map[string]int, items map[rowRef]int, err error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil, nil, err
	}
	keys, items = map[string]int{}, map[rowRef]int{}
	top := doc.Content[0].Content
	for i := 0; i+1 < len(top); i += 2 {
		keys[top[i].Value] = top[i].Line
		for j, item := range top[i+1].Content {
			items[rowRef{top[i].Value, j}] = item.Line
		}
	}
	return keys, items, nil
}

func userConverter(rs *model.RuleSet) *converter {
	return &converter{rs: rs, lang: languageOf(rs), left: counts{}, byName: map[string]map[string]any{}, whys: map[string][]string{}, made: map[rowRef]any{}}
}

// refused is why modelfile refuses the entry of a row of flows, "" where it reads it: the current format has positions
// that the new one does not have yet. The bundled files have none of them.
func refused(rs *model.RuleSet, p model.Propagator) string {
	c := userConverter(rs)
	c.propagator(p)
	if len(c.functions) == 0 {
		return ""
	}
	data, err := yaml.Marshal(map[string]any{"model": "migrated/row", "language": c.lang, "entries": c.functions})
	if err == nil {
		_, err = modelfile.Load([]modelfile.File{{Name: "row.yaml", Data: data}})
	}
	var errs modelfile.Errors
	if errors.As(err, &errs) {
		return errs[0].What
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

// convertUser converts the user's rule file that rs was read from. bundled is what the embedded files have rows of.
func convertUser(path string, data []byte, rs *model.RuleSet, bundled map[string]bool) (userConversion, error) {
	c := userConverter(rs)
	out := userConversion{renamed: map[string]string{}, kept: &model.RuleSet{Name: rs.Name, Origin: rs.Origin}}
	keys, items, err := rowLines(data)
	if err != nil {
		return out, fmt.Errorf("%s: %w", path, err)
	}
	said := []string{"ruleset", "origin", "sources", "propagators", "sanitizers", "sinks"}
	if c.lang == model.LangRust { // a model file of Rust says it by its language
		said, out.kept.SelfFirst = append(said, "self_first"), rs.SelfFirst
	}
	for _, key := range setKeys(*rs, said...) {
		out.byHand = append(out.byHand, byHand{path, keys[key], key})
	}

	// row converts one row by write, unless it is to be moved by hand, and says whether it was converted.
	row := func(section string, i int, target string, write func()) bool {
		c.from = rowRef{section, i}
		reason := "rivus has rows of " + target
		if l := languageOfTarget(target); l != "" && l != c.lang {
			reason = "a row of " + l + " in a file of " + c.lang
		} else if !bundled[target] {
			before := maps.Clone(c.left)
			write()
			var stopped []string
			for k, n := range c.left {
				if n > before[k] {
					stopped = append(stopped, k)
				}
			}
			slices.Sort(stopped)
			reason = strings.Join(stopped, ", ")
			if _, ok := c.made[c.from]; reason == "" && !ok {
				reason = "says nothing"
			}
		}
		if reason != "" {
			out.byHand = append(out.byHand, byHand{path, items[c.from], reason})
		}
		return reason == ""
	}

	// the converter of the bundled files knows their labels only: those of the user are added while it runs
	for _, s := range rs.Sources {
		for _, l := range s.Labels {
			if labelNames[l] == "" {
				out.renamed[l], labelNames[l] = ownSource+l, ownSource+l
			}
		}
	}
	for i, s := range rs.Sources {
		if row("sources", i, targetOf(s), func() { c.source(s) }) {
			s.Labels = slices.Clone(s.Labels)
			for j, l := range s.Labels {
				if name := out.renamed[l]; name != "" {
					s.Labels[j] = name
				}
			}
			out.kept.Sources = append(out.kept.Sources, s)
		}
	}
	for i, p := range rs.Propagators {
		write := func() {
			why := refused(rs, p)
			if p.FlowsUnlessBody { // a model file says it under `bodies`
				why = "flows_unless_body"
			}
			if why != "" {
				c.left[why]++
				return
			}
			c.propagator(p)
		}
		if row("propagators", i, "function "+p.Symbol, write) {
			out.kept.Propagators = append(out.kept.Propagators, p)
		}
	}
	for i, s := range rs.Sanitizers {
		if row("sanitizers", i, "function "+s.Symbol, func() { c.sanitizer(i) }) {
			out.kept.Sanitizers = append(out.kept.Sanitizers, s)
		}
	}
	own := ownSinks{}
	for i, s := range rs.Sinks {
		if row("sinks", i, "function "+s.Symbol, func() { own.sink(c, s) }) {
			out.kept.Sinks = append(out.kept.Sinks, s)
		}
	}
	for l, name := range out.renamed {
		delete(labelNames, l)
		// a label is declared only where a row that has it is converted
		if !slices.ContainsFunc(out.kept.Sources, func(s model.Source) bool { return slices.Contains(s.Labels, name) }) {
			delete(out.renamed, l)
		}
	}
	return out, own.write(c, path, &out)
}
