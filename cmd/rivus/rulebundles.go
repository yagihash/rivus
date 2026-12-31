package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// ruleBundles are all the rule sets that one run uses, in the order they were added, which is the order they are indexed in.
// Each says where it came from (RuleSet.From).
// The rules are made of all of them by buildFrom alone: nothing is added to rules that exist.
type ruleBundles struct {
	all []*model.RuleSet
	// warned are the warnings that an earlier build has printed.
	warned map[string]bool
	// relayer layers the user's files again, with the packs of these refs in use (nil: there is no
	// such file, and a pack is just added).
	relayer func(refs []string, mismatched map[modelfile.Signed]bool) (*layeredRules, error)
	// signatures are the entries of the files that write a `signature`, whatever the program says of them.
	signatures []modelfile.SignatureRow
	// names are of the files that signatures, and the sets in all and their rows, know by number.
	names ruleNames
	// relaid says that the rules are of what relayer made last, not of the sets in all.
	relaid bool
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

// signaturesOf are the signed entries of a language (none for a load that no rule files were read for).
func (b *ruleBundles) signaturesOf(language string) []modelfile.SignatureRow {
	if b == nil {
		return nil
	}
	var out []modelfile.SignatureRow
	for _, row := range b.signatures {
		if row.Language == language {
			out = append(out, row)
		}
	}
	return out
}

// rowNames are the names of the files that the rows of the rules in use know by number.
func (b *ruleBundles) rowNames() ruleNames {
	switch {
	case b == nil:
		return ruleNames{}
	case b.relaid:
		return relaidRowNames
	}
	return b.names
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
	built := model.MergeNamed(c.bundles.names.FileNames, sets...)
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
			sayf("rivus: warning: %s\n", w)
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
		paths = append(paths, u.path)
	}
	slices.Sort(paths)
	var files []userFile
	b.numbers = map[int]string{}
	for i, u := range users {
		rank, _ := slices.BinarySearch(paths, u.path)
		n := fmt.Sprintf("#user%06d", rank)
		files = append(files, userFile{path: n, data: u.data, project: u.project})
		b.numbers[len(b.all)-tailLen-len(users)+i] = n
	}
	b.relayer = func(refs []string, mismatched map[modelfile.Signed]bool) (*layeredRules, error) {
		l := l
		l.mismatched = mismatched
		return l.layerUser(files, refs)
	}
}

// with are the sets of b, each that the layering made anew in its place: the built-in ones, which are first, the packs'
// and those of the user's files. The sets of the user's files name them by the same numbers as those of b: names that are
// in the order of the paths are numbered in that order again.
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
		pairs = append(pairs, n, b.names.Of(b.all[i].Origin))
	}
	return withPaths(err, strings.NewReplacer(pairs...))
}
