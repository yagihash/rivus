package taint

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// This file makes the flows that are not reported because a source says its value is checked from the start
// (already_checked). Where such a source gives a value, the value as it would be with nothing said of it goes along
// with it, under an origin of its own. A flow of that origin to a sink that the source's own origin does not reach is
// one that already_checked alone took away: what a function's check stops, it stops on both. The second value is never
// part of a finding, and no limit on the work or on the size of a set counts it (Elem.unchecked), so that it takes
// nothing from the real values. The measures of the work in the stats (adds, summary_elems) do count it: it is work done.

// uncheckedPrefix is before the site ID in the origin of the value as it would be without already_checked.
const uncheckedPrefix = "unchecked:"

func isUnchecked(origin string) bool { return strings.HasPrefix(origin, uncheckedPrefix) }

// unchecked reports whether e is the second value: the value as it would be without already_checked.
func (e Elem) unchecked() bool { return e.Kind == Real && isUnchecked(e.Origin()) }

// countedElems is how many elements of a cell the limits count.
func countedElems(set Set) int {
	n := 0
	for e := range set {
		if !e.unchecked() {
			n++
		}
	}
	return n
}

// appliedCheck is one item of already_checked that was put on a value of the source site.
type appliedCheck struct {
	site string
	item model.Guarantee
}

// CheckedFlow is a flow that is not a finding because its source says the value is checked from the start: without
// what Checks says, it would be one.
type CheckedFlow struct {
	Source     SiteRef  `json:"source"`
	Sink       SiteRef  `json:"sink"`
	Category   string   `json:"category,omitempty"`
	Categories []string `json:"categories,omitempty"`
	// Checks are the items of already_checked of the source that the rules of the sink name (all of them where the
	// rules name none).
	Checks []SourceCheck `json:"checks"`
}

// SourceCheck is one item of already_checked: the check, the reason it says, and where it is written.
type SourceCheck struct {
	Label        string `json:"label"`
	GuaranteedBy string `json:"guaranteed_by"`
	File         string `json:"file"`
	Line         int    `json:"line"`
}

// addUnchecked puts beside the checked value of the label on dst what it would be with no check, and records the items
// that said the check.
func (s *state) addUnchecked(dst Loc, site *sites.Site, rules []model.Source, label string, path strID, w *why) {
	for _, g := range model.SharedGuarantees(rules, label) {
		s.eng.appliedChecks.LoadOrStore(appliedCheck{site.ID, g}, struct{}{})
	}
	e := RealElem(label, uncheckedPrefix+site.ID)
	e.path = path
	s.add(dst, e, w)
}

// takeUnchecked takes the flows of the unchecked values out of the findings, and gives those that no finding of the
// same source and sink stands for. It also gives every item of already_checked that was put on a value.
func (e *Engine) takeUnchecked(findings map[findingKey]*rawFinding) ([]*CheckedFlow, map[model.Guarantee]bool) {
	applied := map[model.Guarantee]bool{}
	bySite := map[string][]model.Guarantee{}
	e.appliedChecks.Range(func(k, _ any) bool {
		a := k.(appliedCheck)
		applied[a.item] = true
		bySite[a.site] = append(bySite[a.site], a.item)
		return true
	})
	// A place can be two sites (a parameter that two type rows name, one with the check): the finding of one is the
	// flow of the other.
	type flowAt struct {
		fn, file string
		offset   int
		sink     string
	}
	at := func(src *sites.Site, sink string) flowAt {
		return flowAt{src.Func, src.Position.File, src.Position.Offset, sink}
	}
	reported := map[flowAt]bool{}
	for k := range findings {
		if src := e.sites.ByID[k.origin]; src != nil {
			reported[at(src, k.sink)] = true
		}
	}
	var out []*CheckedFlow
	var taken []findingKey
	for k, rf := range findings {
		origin, ok := strings.CutPrefix(k.origin, uncheckedPrefix)
		if !ok {
			continue
		}
		taken = append(taken, k)
		src := e.sites.ByID[origin]
		if src == nil || rf.site == nil || reported[at(src, k.sink)] {
			continue
		}
		f := &CheckedFlow{Source: e.siteRef(src), Sink: e.siteRef(rf.site), Category: rf.site.Category, Categories: rf.site.Categories}
		items := model.JoinGuarantees(nil, bySite[origin])
		named := slices.DeleteFunc(slices.Clone(items), func(g model.Guarantee) bool {
			return g.Check != model.CheckForEveryRule && !e.table.names(k.sink, g.Check)
		})
		if len(named) == 0 {
			named = items
		}
		for _, g := range named {
			f.Checks = append(f.Checks, SourceCheck{Label: g.Check, GuaranteedBy: g.GuaranteedBy, File: g.File, Line: g.Line})
		}
		out = append(out, f)
	}
	for _, k := range taken {
		delete(findings, k)
	}
	slices.SortFunc(out, func(a, b *CheckedFlow) int {
		return cmp.Or(comparePlaces(a.Sink, b.Sink), comparePlaces(a.Source, b.Source))
	})
	return out, applied
}

func comparePlaces(a, b SiteRef) int {
	return cmp.Or(
		cmp.Compare(a.Position.File, b.Position.File),
		cmp.Compare(a.Position.Offset, b.Position.Offset),
		cmp.Compare(a.ID, b.ID),
	)
}
