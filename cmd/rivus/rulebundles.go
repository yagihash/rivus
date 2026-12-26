package main

import (
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/model"
)

// ruleBundles are all the rule sets that one run uses, in the order they were added, which is the order they are indexed in.
// Each says where it came from (RuleSet.From).
// The rules are made of all of them by rebuildRules alone: nothing is added to rules that exist.
type ruleBundles struct {
	all []*model.RuleSet
	// warned are the warnings that an earlier build has printed.
	warned map[string]bool
}

// add adds rule sets that were read or loaded, and says on them where they came from.
func (b *ruleBundles) add(from model.SetFrom, sets ...*model.RuleSet) {
	for _, set := range sets {
		set.From = from
		b.all = append(b.all, set)
	}
}

// rebuildRules makes rules anew from all of c.bundles. It writes into rules, so that whoever holds the pointer (or a method
// value of it, as the loader does) reads the new index; a map or a slice taken out of rules before is of the old one. What was
// done to rules since the last build (Expand, Canonicalize, DropMismatched and the like, a change of the maps) is gone.
func (c *common) rebuildRules(rules *model.Rules) error {
	sets := c.bundles.all
	var built *model.Rules
	if c.deterministic {
		built = model.WithoutOrigin(model.OriginLLM, sets...)
	} else {
		built = model.Merge(sets...)
	}
	if c.readDeclared {
		c.declIgnored = len(built.Declared) + len(built.DeclaredTypes)
		built = built.WithDeclarations(nil, nil)
		built.ReadAllBodies()
	}
	if c.readUnmodeled {
		built.ReadUnmodeled()
	}
	if err := built.Validate(); err != nil {
		return err
	}
	warnings := built.CallWarnings()
	for _, w := range warnings {
		if !c.bundles.warned[w] {
			fmt.Fprintf(os.Stderr, "rivus: warning: %s\n", w)
		}
	}
	// marked after all are printed: two rows of one build that say the same are both told
	for _, w := range warnings {
		c.bundles.warned[w] = true
	}
	*rules = *built
	return nil
}
