package main

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// file says what is about the file: the libraries that load it, the bodies that it replaces and what it was compared with.
func (c *converter) file(doc map[string]any) {
	var modules []string
	how := "snippets"
	if p := c.rs.Pack; p != nil {
		modules = p.Dependencies
		if len(modules) == 1 {
			doc["library"] = map[string]any{"module": modules[0]}
		} else {
			doc["library"] = map[string]any{"modules": modules}
		}
		c.done.Pack = &model.Pack{Name: p.Name, Lang: p.Lang, Dependencies: modules}
	}
	if c.rs.ReadImpls {
		doc["read_impls"], c.done.ReadImpls = true, true
	}
	if len(c.rs.BodyReplaced) > 0 {
		how = "compared_with_bodies"
	}
	bodies := c.replacedPackages(modules)
	if c.readAnyway != nil {
		bodies["read_anyway"] = c.readAnyway
	}
	if len(bodies) > 0 {
		doc["bodies"] = bodies
	}
	var checked []any
	for i, v := range c.rs.VerifiedVersions {
		if v.CheckedWith == "" {
			c.left["verified_versions without checked_with"]++
			continue
		}
		c.done.VerifiedVersions = append(c.done.VerifiedVersions, v)
		c.from = rowRef{"verified_versions", i}
		c.note(outPath{"checked", len(checked)})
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
	for i := range c.rs.Rejected {
		c.from = rowRef{"rejected", i}
		c.note(outPath{"record_only", "rejected", i})
	}
	for i := range c.rs.Deferred {
		c.from = rowRef{"deferred", i}
		c.note(outPath{"record_only", "deferred", i})
	}
	if len(record) > 0 {
		doc["record_only"] = record
	}
}

// replacedPackages is the part of `bodies` that says body_replaced_packages: the packages are listed unless they are
// all of each module. A model file has no own_code, names only packages of its library, and has one reason for all of
// them; what it cannot say is counted and left out.
func (c *converter) replacedPackages(modules []string) map[string]any {
	library := modelfile.Model{Language: c.lang, Modules: modules}
	var said []model.BodyReplaced
	for i, b := range c.rs.BodyReplaced {
		if _, ok := library.ModuleOf(b.Package); !ok || b.OwnCode {
			c.left["body_replaced_packages"]++
			continue
		}
		said = append(said, b)
		// one part says all of the rows
		c.from = rowRef{"body_replaced_packages", i}
		c.note(outPath{"bodies"})
	}
	if len(said) == 0 {
		return map[string]any{}
	}
	reason := said[0].Reason
	if slices.ContainsFunc(said, func(b model.BodyReplaced) bool { return b.Reason != reason }) {
		c.left["body_replaced_packages"] += len(said)
		return map[string]any{}
	}
	c.done.BodyReplaced = said
	bodies := map[string]any{"default": modelfile.BodiesReplaced, "reason": reason}
	var packages, whole []string
	for _, b := range said {
		packages = append(packages, b.Package)
	}
	for _, m := range modules {
		whole = append(whole, modelfile.WholeModule(c.lang, m))
	}
	if !slices.Equal(slices.Sorted(slices.Values(packages)), slices.Sorted(slices.Values(whole))) {
		bodies["packages"] = packages
	}
	return bodies
}
