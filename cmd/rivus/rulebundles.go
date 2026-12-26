package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// ruleBundles are all the rule sets that one run uses, in the order they were added, which is the order they are indexed in.
// Each says where it came from (RuleSet.From).
// The rules are made of all of them by buildFrom alone: nothing is added to rules that exist.
type ruleBundles struct {
	all []*model.RuleSet
	// warned are the warnings that an earlier build has printed.
	warned map[string]bool
	// relayer layers the user's files of the new format again, with the packs of these refs in use (nil: there is no
	// such file, and a pack is just added).
	relayer func(refs []string) (*layeredRules, error)
	// numbers are the names that relayer knows those files by, by the place of their sets in all.
	numbers map[int]string
}

// packRefs are the refs of the packs in use.
func (b *ruleBundles) packRefs() []string {
	var out []string
	for _, set := range b.all {
		if set.From == model.FromPack {
			out = append(out, set.Pack.Ref())
		}
	}
	return out
}

// add adds rule sets that were read or loaded, and says on them where they came from.
func (b *ruleBundles) add(from model.SetFrom, sets ...*model.RuleSet) {
	for _, set := range sets {
		set.From = from
		b.all = append(b.all, set)
	}
}

// rebuildRules makes rules anew from all of c.bundles (buildFrom).
func (c *common) rebuildRules(rules *model.Rules) error {
	return c.buildFrom(rules, c.bundles.all)
}

// buildFrom makes rules anew from sets. It writes into rules, so that whoever holds the pointer (or a method
// value of it, as the loader does) reads the new index; a map or a slice taken out of rules before is of the old one. What was
// done to rules since the last build (Expand, Canonicalize, DropMismatched and the like, a change of the maps) is gone.
func (c *common) buildFrom(rules *model.Rules, sets []*model.RuleSet) error {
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

// keepForLater keeps in b what layering the user's files again needs, for the packs that come in once the program is read.
// b is the bundles just made of users and, after them, tailLen sets.
//
// It is a function that holds little, not fields: rivus summarises its own code, and what a value of a flag (a path, a
// name that -rules-exclude gives, a set made of a flag) flows into from the options is in all the rules in those
// summaries. So the function has the contents of the files under numbers, and gives what the layering makes and no more;
// the paths, and every other set, are taken from b.all (with).
func (b *ruleBundles) keepForLater(l layerer, users []userFile, tailLen int) {
	// numbered in the order of the paths, which is the order the layering puts files in
	var paths []string
	for _, u := range users {
		if u.newFormat() {
			paths = append(paths, u.path)
		}
	}
	slices.Sort(paths)
	var files []userFile
	b.numbers = map[int]string{}
	for i, u := range users {
		if !u.newFormat() {
			continue
		}
		rank, _ := slices.BinarySearch(paths, u.path)
		n := fmt.Sprintf("#user%06d", rank)
		files = append(files, userFile{path: n, data: u.data, project: u.project})
		b.numbers[len(b.all)-tailLen-len(users)+i] = n
	}
	b.relayer = func(refs []string) (*layeredRules, error) { return l.layerUser(files, refs) }
}

// with are the sets of b, each that the layering made anew in its place: the built-in ones, which are first, the packs'
// and those of the user's files of the new format.
func (b *ruleBundles) with(y *layeredRules) []*model.RuleSet {
	out := slices.Clone(y.standard)
	for _, rs := range out {
		rs.From = model.FromBuiltin
	}
	for i, old := range b.all {
		n, again := b.numbers[i]
		switch {
		case old.From == model.FromBuiltin:
		case old.From == model.FromPack:
			rs := y.packs[old.Pack.Ref()]
			rs.From = old.From
			out = append(out, rs)
		case again:
			rs := y.users[n]
			restorePaths(rs, strings.NewReplacer(n, old.Origin))
			rs.From, rs.Project = old.From, old.Project
			out = append(out, rs)
		default:
			out = append(out, old)
		}
	}
	return out
}

// named puts the paths of the user's files into an error of relayer, which knows them by numbers.
func (b *ruleBundles) named(err error) error {
	var pairs []string
	for i, n := range b.numbers {
		pairs = append(pairs, n, b.all[i].Origin)
	}
	return withPaths(err, strings.NewReplacer(pairs...))
}
