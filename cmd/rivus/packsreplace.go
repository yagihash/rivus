package main

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
)

// loadShippedPacks is packs.LoadScope. A test puts packs of its own here (no shipped pack can be made to need a fixture's
// library).
var loadShippedPacks = packs.LoadScope

// replacing decides the replacement packs of one reading of the code before the bodies are read (Go: once the packages are
// loaded, before go/ssa is built; Dart, Rust: from the lock file, before the extractor runs), so that what they stand for is not
// built, lowered or analysed. What it does not decide here (a stream of IR, -no-deps) is decided after the read, with the other
// packs, and left out then.
//
// It holds neither the options it was made from nor the packs: the options hold it, so a pointer back would make rivus's own
// summaries of them recursive, and packs kept in them would put every field of a pack, on its way to the rules, in those
// summaries.
type replacing struct {
	scope builtin.Scope
	req   packs.Request
	// decided are the decisions made so far, added the packs (by ref) whose rule sets are in the rules already.
	decided packs.Decisions
	added   map[string]bool
}

// startReplacing sets o.replacing for a reading: nil when rivus ships no replacement pack.
func (o *analyzeOpts) startReplacing() error {
	o.replacing = nil
	all, err := loadShippedPacks(o.scope)
	if err != nil || !slices.ContainsFunc(all, (*packs.Pack).Replaces) {
		return err
	}
	o.replacing = &replacing{scope: o.scope, req: o.packRequest(all), decided: packs.Decisions{}, added: map[string]bool{}}
	return nil
}

// decide returns the rule sets of the replacement packs of lang that apply to a program that has these libraries, those that
// an earlier call returned left out. The caller adds them to the rules.
func (r *replacing) decide(lang string, present *packs.Deps) ([]*model.RuleSet, error) {
	all, err := loadShippedPacks(r.scope)
	if err != nil {
		return nil, err
	}
	got, err := packs.Decide(all, lang, present, r.req)
	if err != nil {
		return nil, err
	}
	var sets []*model.RuleSet
	for _, p := range all {
		d, ok := got[p.Ref()]
		if !ok {
			continue
		}
		r.decided[p.Ref()] = d
		if d.Apply && !r.added[p.Ref()] {
			r.added[p.Ref()] = true
			rs, err := p.RuleSet()
			if err != nil {
				return nil, err
			}
			sets = append(sets, rs)
		}
	}
	return sets, nil
}

// decisions are what was decided before the read, for packs.Select.
func (c *common) decisions() packs.Decisions {
	if c.replacing == nil {
		return nil
	}
	return c.replacing.decided
}

// notAdded leaves out of sets the ones that are in the rules since before the read.
func (c *common) notAdded(sets []*model.RuleSet) []*model.RuleSet {
	if c.replacing == nil {
		return sets
	}
	return slices.DeleteFunc(sets, func(rs *model.RuleSet) bool { return rs.Pack != nil && c.replacing.added[rs.Pack.Ref()] })
}

// noteBodiesReplaced says, for each pack that was loaded, how many functions its declarations left out.
func noteBodiesReplaced(s *packs.Summary, pkgs []report.BodyReplacedPackage, types []report.BodyReplacedType) {
	if s == nil {
		return
	}
	for i := range s.Loaded {
		l := &s.Loaded[i]
		l.BodiesReplaced = 0
		for _, p := range pkgs {
			if p.Pack == l.Pack {
				l.BodiesReplaced += p.Functions + p.FunctionsDeclared
			}
		}
		for _, t := range types {
			if t.Pack == l.Pack {
				l.BodiesReplaced += t.Functions
			}
		}
	}
}
