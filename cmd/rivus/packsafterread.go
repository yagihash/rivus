package main

import (
	"cmp"
	"fmt"
	"go/types"
	"io"
	"os"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// finishRules is what the rules need of the program that was read. The packs are decided here: a pack is loaded when the program
// uses its library (packs.UsedUnits: the code of the project and the code of the dependencies that was read), not when a manifest
// lists it, so a library that only a framework calls is found, and one that nothing reaches is not loaded. The packs the flags
// name are loaded here as well. Then the rules that need the Go packages are made: the rows of a module that names its major by
// /v* and the rows of match: implementations (the go/ssa program is let go of after that).
//
// The packs come after the code is read, except the replacement packs that could be decided before it (packsreplace.go), whose
// bodies are then not read at all. What any other pack declares as replaced (body_replaced_packages) is left out of the program
// after it was read (dropReplacedBodies).
func (o *analyzeOpts) finishRules(l *loaded, rules *model.Rules) error {
	var libs *packs.Deps
	var seen *packsSeen
	if !o.noBuiltin {
		var build *packs.GoBuild
		libs, build = o.librariesOf(l)
		seen = &packsSeen{
			manifest: packs.ReadManifest(o.dir, build),
			reading:  packs.Reading{NoDeps: o.noDeps, DepDepth: o.depLimit, BodyReplacedDeclarations: len(rules.Declared) + len(rules.DeclaredTypes), DependenciesNotRead: len(l.depsNotRead())},
		}
	}
	sets, err := o.loadPacks(libs, seen)
	if err != nil {
		return err
	}
	noteNotLoaded(os.Stderr, o.packSummary)
	// counted before notAdded, which works in place: the packs added before the read are news to onRules too
	packed := len(sets) > 0
	if err := o.addPackSets(rules, o.notAdded(sets)); err != nil {
		return err
	}
	if packed && o.onRules != nil {
		o.onRules(rules)
	}
	// after the packs are added, and before the names are read through the aliases (Rules.DropReported)
	rules.DropReported(o.rowMismatches)
	if l.gossa != nil {
		// the rows of a module that name it by /v* (any major) are made for the majors the program has
		rules.ExpandMajors(l.gossa.PackagePaths())
		for _, e := range rules.Expand(l.gossa, o.maxImpl) {
			if e.Limited || e.Note != "" {
				fmt.Fprintf(os.Stderr, "rivus: %s\n", e)
			}
		}
		// the rows that were added above may be for another signature than the program's (model.Rules.ReadUnmodeled)
		if rules.ReadsUnmodeled() {
			// the index is made again and not kept from the load: see model.Rules.DropMismatched
			var pkgs []*types.Package
			for _, p := range l.gossa.SSA.AllPackages() {
				pkgs = append(pkgs, p.Pkg)
			}
			rules.DropMismatched(sigcheck.NewIndex(pkgs))
		}
		// after the methods of the implementations, which are named by the interface: a row without type arguments is made
		// for each instance
		rules.ExpandInstances(l.source().Header().InstancesWithCanonical())
		// the expansion copies the rules to the methods: what is wrong in the merged rules shows only now
		if err := rules.Validate(); err != nil {
			return err
		}
		l.gossa.ReleaseSSA()
	}
	return nil
}

// librariesOf are the libraries the program uses, with the versions the build and the lock files say.
func (o *analyzeOpts) librariesOf(l *loaded) (*packs.Deps, *packs.GoBuild) {
	units := packs.Uses(l.source())
	var build *packs.GoBuild
	if l.gossa != nil {
		build = &packs.GoBuild{PackageModules: l.gossa.PackageModules, ModuleVersions: l.gossa.ModuleVersions}
	} else {
		// an IR stream: no Go packages were loaded, so go.mod says which module a package is of
		build = packs.GoModBuild(o.dir)
	}
	return packs.LibrariesFrom(o.dir, units, build), build
}

// packsSeen is what the pack selection needs of the program besides the libraries it uses, to say which packs were not loaded.
type packsSeen struct {
	manifest *packs.Manifest
	reading  packs.Reading
}

// noteNotLoaded tells on w the packs that were not loaded although the project names their library (summary.packs.not_loaded). The
// ones that -rules-exclude left out are not told: the user asked for it.
func noteNotLoaded(w io.Writer, s *packs.Summary) {
	if s == nil {
		return
	}
	for _, n := range s.NotLoaded {
		// both can be what a lock file of the project says
		library, version := sanitizeForTerminal([]byte(n.Library)), sanitizeForTerminal([]byte(cmp.Or(n.Version, "(unknown version)")))
		switch n.Reason {
		case packs.Excluded:
			continue
		case packs.VersionOutsideVerified, packs.VersionUnknown:
			fmt.Fprintf(w, "rivus: the pack %s was not loaded (%s): %s %s is not a version its rows were checked against, so the bodies it would leave out are read; summary.packs.not_loaded\n", n.Pack, n.Reason, library, version)
			continue
		}
		fmt.Fprintf(w, "rivus: the pack %s was not loaded (%s): the project names %s; summary.packs.not_loaded\n", n.Pack, n.Reason, library)
	}
}

// addPackSets indexes the rule sets of the packs into rules, which was made without them.
func (c *common) addPackSets(rules *model.Rules, sets []*model.RuleSet) error {
	if len(sets) == 0 {
		return nil
	}
	declared := 0
	for i, rs := range sets {
		declared += len(rs.BodyReplaced) + len(rs.BodyReplacedTypes)
		if c.deterministic {
			k, n := rs.WithoutOrigin(model.OriginLLM)
			sets[i] = k
			rules.IgnoredModels += n
		}
	}
	had := map[string]bool{}
	for _, w := range rules.CallWarnings() {
		had[w] = true
	}
	keep, keepTypes := rules.Declared, rules.DeclaredTypes
	rules.AddSets(sets...)
	if c.readDeclared {
		c.declIgnored += declared
		*rules = *rules.WithDeclarations(keep, keepTypes)
	}
	if err := rules.Validate(); err != nil {
		return err
	}
	for _, w := range rules.CallWarnings() {
		if !had[w] {
			fmt.Fprintf(os.Stderr, "rivus: warning: %s\n", w)
		}
	}
	return nil
}
