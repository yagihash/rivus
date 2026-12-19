package main

import (
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/packs"
)

// finishRules is what the rules need of the program that was read. The packs are decided here: a pack is loaded when the program
// uses its library (packs.UsedUnits: the code of the project and the code of the dependencies that was read), not when a manifest
// lists it, so a library that only a framework calls is found, and one that nothing reaches is not loaded. The packs the flags
// name are loaded here as well. Then the rules that need the Go packages are made: the rows of a module that names its major by
// /v* and the rows of match: implementations (the go/ssa program is let go of after that).
//
// The packs come after the code is read, so what a pack declares as replaced (body_replaced_packages) is left out of the program
// after it was read (dropReplacedBodies), not before; no shipped pack declares one.
func (o *analyzeOpts) finishRules(l *loaded, rules *model.Rules) error {
	var libs *packs.Deps
	if !o.noBuiltin {
		libs = o.librariesOf(l)
	}
	sets, err := o.loadPacks(libs)
	if err != nil {
		return err
	}
	if err := o.addPackSets(rules, sets); err != nil {
		return err
	}
	if l.gossa != nil {
		// the rows of a module that name it by /v* (any major) are made for the majors the program has
		rules.ExpandMajors(l.gossa.PackagePaths())
		for _, e := range rules.Expand(l.gossa, o.maxImpl) {
			if e.Limited || e.Note != "" {
				fmt.Fprintf(os.Stderr, "rivus: %s\n", e)
			}
		}
		// the expansion copies the rules to the methods: what is wrong in the merged rules shows only now
		if err := rules.Validate(); err != nil {
			return err
		}
		l.gossa.ReleaseSSA()
	}
	return nil
}

// librariesOf are the libraries the program uses, with the versions the build and the lock files say.
func (o *analyzeOpts) librariesOf(l *loaded) *packs.Deps {
	units := packs.UsedUnits(l.source())
	var build *packs.GoBuild
	if l.gossa != nil {
		build = &packs.GoBuild{PackageModules: l.gossa.PackageModules, ModuleVersions: l.gossa.ModuleVersions}
	} else {
		// an IR stream: no Go packages were loaded, so go.mod says which module a package is of
		build = packs.GoModBuild(o.dir)
	}
	return packs.Libraries(o.dir, units, build)
}

// addPackSets indexes the rule sets of the packs into rules, which was made without them.
func (o *analyzeOpts) addPackSets(rules *model.Rules, sets []*model.RuleSet) error {
	if len(sets) == 0 {
		return nil
	}
	declared := 0
	for i, rs := range sets {
		declared += len(rs.BodyReplaced)
		if o.deterministic {
			k, n := rs.WithoutOrigin(model.OriginLLM)
			sets[i] = k
			rules.IgnoredModels += n
		}
	}
	had := map[string]bool{}
	for _, w := range rules.CallWarnings() {
		had[w] = true
	}
	keep := rules.Declared
	rules.AddSets(sets...)
	if o.readDeclared {
		o.declIgnored += declared
		*rules = *rules.WithDeclarations(keep)
	}
	if err := rules.Validate(); err != nil {
		return err
	}
	for _, w := range rules.CallWarnings() {
		if !had[w] {
			fmt.Fprintf(os.Stderr, "rivus: warning: %s\n", w)
		}
	}
	if o.onRules != nil {
		o.onRules(rules)
	}
	return nil
}

// packSetsPossible are the packs that this run could load, whatever the program uses (the categories of their sinks are known to
// -categories before the code is read): none without the built-in sources and sinks, the ones named when the built-in rules
// are off, every pack otherwise.
func (o *analyzeOpts) packSetsPossible() []*model.RuleSet {
	if o.noBuiltinSS {
		return nil
	}
	if o.noBuiltin {
		all, err := packs.Load()
		if err != nil {
			return nil
		}
		sel, err := packs.Select(all, packs.Request{Include: o.packRefs()})
		if err != nil {
			return nil
		}
		return sel.Sets
	}
	sets, _ := packs.AllSets()
	return sets
}
