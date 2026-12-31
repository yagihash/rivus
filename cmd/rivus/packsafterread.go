package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// finishRules is what the rules need of the program that was read. The packs are decided here: a pack is loaded when the program
// uses its library (packs.UsedUnits: the code of the project and the code of the dependencies that was read), not when a manifest
// lists it, so a library that only a framework calls is found, and one that nothing reaches is not loaded. The packs the flags
// name are loaded here as well. Then the rules are fitted to the program (model.Rules.Fit), and the go/ssa program is let go of.
//
// The packs come after the code is read, except the replacement packs that could be decided before it (packsreplace.go), whose
// bodies are then not read at all. What any other pack declares as replaced (bodies.default: replaced_by_rows) is left out of the program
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
	noteNotLoaded(terminalStderr(), o.packSummary)
	// counted before notAdded, which works in place: the packs added before the read are news to onRules too, and the rebuild
	// that added them undid what onRules had changed
	packed := len(sets) > 0
	if err := o.addPackSets(rules, o.notAdded(sets)); err != nil {
		return err
	}
	// rules that were made anew for a signature lost what onRules did to them too
	if (packed || o.relaid) && o.onRules != nil {
		o.onRules(rules)
	}
	// a nil *gossa.Program in the interface would not be nil
	var prog model.GoProgram
	if l.gossa != nil {
		prog = goir.Converted{Program: l.gossa, Code: l.source()}
	}
	expansions, err := rules.Fit(l.source().Header(), prog, o.maxImpl)
	for _, e := range expansions {
		if e.Limited || e.Note != "" {
			sayf("rivus: %s\n", e)
		}
	}
	if err != nil {
		return err
	}
	if err := sites.CheckExitFields(rules, l.source().Header(), o.bundles.rowNames().Of); err != nil {
		return err
	}
	if o.listsUnmatched {
		if l.withoutNone, err = sourcesWithoutNone(rules.Sets, userRuleSet); err != nil {
			return err
		}
		if l.withoutNone != nil {
			// before the SSA is let go of: it is what says which methods a row of an interface method stands for
			if _, err := l.withoutNone.Fit(l.source().Header(), prog, o.maxImpl); err != nil {
				return err
			}
		}
	}
	if l.gossa != nil {
		l.typeFacts = typeFactsOf(prog, rules.Sets, userRuleSet)
		l.gossa.ReleaseSSA()
	}
	// an entry of a language that was skipped was not to be checked
	o.signatures = o.signatureChecks(slices.DeleteFunc(slices.Clone(o.readLangs), o.skippedLang))
	noteSignatureChecks(terminalStderr(), o.signatures)
	noteRemovals(terminalStderr(), rules)
	noteOutranked(terminalStderr(), rules)
	noteUnreceivedLabels(terminalStderr(), rules)
	noteIdleLines(terminalStderr(), rules)
	if !o.listsUnmatched {
		noteUnloadedExtends(terminalStderr(), rules, nil)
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

// addPackSets adds the rule sets of packs to the ones the run uses, and makes rules anew from all of them. The user's files are
// layered again with all the packs then in use, so that what they say of one that comes in here takes effect.
func (c *common) addPackSets(rules *model.Rules, sets []*model.RuleSet) error {
	if len(sets) == 0 {
		return nil
	}
	c.bundles.add(model.FromPack, sets...)
	return c.relayRules(rules)
}

// relayRules makes rules anew from the sets in use, the user's files layered again with the packs and without the entries
// whose signature does not fit (mismatched).
func (c *common) relayRules(rules *model.Rules) (err error) {
	// without the entries whose signature does not fit, the files may not go together: the run ends before it tells of
	// them, and the error alone does not say what left them out
	defer func() {
		if err != nil {
			noteSignatureChecks(terminalStderr(), slices.DeleteFunc(c.signatureChecks(nil), func(s report.SignatureCheck) bool {
				return s.Result != report.SignatureMismatch
			}))
		}
	}()
	if c.bundles.relayer == nil {
		return c.rebuildRules(rules)
	}
	// What this layering makes goes into the rules and is not kept: in c.bundles it would be in every summary that rivus
	// makes of itself. c.bundles says which packs are in use.
	y, err := c.bundles.relayer(c.bundles.packRefs(), c.mismatched())
	if err != nil {
		return c.bundles.named(err)
	}
	c.bundles.relaid = true
	return c.buildFrom(rules, c.bundles.with(y))
}
