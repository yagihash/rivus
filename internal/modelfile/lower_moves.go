package modelfile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// forEveryRule is the check that no rule reports past.
const forEveryRule = model.CheckForEveryRule

// modelCheck is what the checks on one flow do to the value that moves along it.
type modelCheck struct {
	drops, adds []string
	forEvery    bool
	everyVararg bool // the check is at `varargs`
	caveat      string
	// label is the check as written, of one item; said is the caveat, "" for none, that each label on the move came with.
	label string
	said  map[string]string
	part  RowPart
	more  []RowPart // of the other checks on the same move
}

// covers says how far a check at `at` reaches a flow that writes to `to`: the whole of what it writes, a part of it, or
// nothing. Two varargN are two elements. `varargs` covers any of them, while one of them is only a part of `varargs`, as
// argN is of `args`.
func covers(at, to Position) (whole, part bool) {
	// `varargs` has no number; `result` is result0
	unnumbered := at.Base == BaseVarargs && at.Index < 0
	same := at.Base == to.Base && (unnumbered || max(at.Index, 0) == max(to.Index, 0)) && at.Name == to.Name
	all := at.Base == BaseResults && to.Base == BaseResult || at.Base == BaseArgs && to.Base == BaseArg
	wider := to.Base == BaseResults && at.Base == BaseResult || to.Base == BaseArgs && at.Base == BaseArg ||
		to.Base == BaseVarargs && to.Index < 0 && at.Base == BaseVarargs && at.Index >= 0
	switch {
	case all:
		return len(at.Steps) == 0, len(at.Steps) > 0
	case wider:
		return false, true
	case !same:
		return false, false
	case len(at.Steps) <= len(to.Steps):
		return slices.Equal(at.Steps, to.Steps[:len(at.Steps)]), false
	}
	return false, slices.Equal(to.Steps, at.Steps[:len(to.Steps)])
}

// checkOf is one item of adds_check as what it does to a value, false where the rules cannot say it.
func (lw *lowering) checkOf(s said[CheckUse]) (modelCheck, bool) {
	lw.onlyKnown(s.part.Ref, s.v, "Label", "At", "Caveat", "OnlyOnValuesFrom")
	c := modelCheck{part: s.part, label: s.v.Label} // no drops: every value
	if from := s.v.OnlyOnValuesFrom; len(from) > 0 {
		for _, label := range from {
			name, ok := currentName(RoleSource, label)
			if !ok {
				lw.no(s.part.Ref, "adds_check.only_on_values_from", label+" has no name in the analysis")
				return c, false
			}
			c.drops = append(c.drops, name)
		}
		for _, label := range from {
			if other := unlisted(label, from); other != "" {
				lw.no(s.part.Ref, "adds_check.only_on_values_from", fmt.Sprintf("the analysis cannot tell %s from %s, so a check on the one would be a check on the other too", label, other))
				return c, false
			}
		}
		c.drops = sortedSet(c.drops)
	}
	if !lw.addCheck(&c, s.v.Label, s.part.Ref, "adds_check.label") {
		return c, false
	}
	if cv := s.v.Caveat; cv != nil {
		if !slices.Equal(cv.WhenUsedAs, []string{"html.*"}) {
			lw.no(s.part.Ref, "adds_check.caveat.when_used_as", "a caveat is shown only for html.*")
			return c, false
		}
		c.caveat = cv.Says
		if cv.Confirm != "" {
			c.caveat += " (confirm: " + cv.Confirm + ")"
		}
	}
	return c, true
}

// addCheck puts the check of a label on c, false where the label has none; key is where it is written.
func (lw *lowering) addCheck(c *modelCheck, label string, at Ref, key string) bool {
	if label == forEveryRule {
		c.forEvery = true
		return true
	}
	name, ok := currentName(RoleCheck, label)
	if !ok {
		lw.no(at, key, label+" has no name in the analysis")
		return false
	}
	c.adds = sortedSet(append(slices.Clone(c.adds), name))
	return true
}

// checkSanitizer is what the check c does to a value, with no function and no flow; key is where it is written.
func (lw *lowering) checkSanitizer(c modelCheck, key string) model.Sanitizer {
	adds := c.adds
	if c.forEvery {
		adds = nil // hidden from every rule, whatever else was added
	}
	san := model.Sanitizer{Provenance: lw.origin(c.part), Drops: c.drops, Adds: adds}
	if c.forEvery {
		if san.Drops == nil {
			san.Drops = []string{"*"}
		}
		return san
	}
	if san.Drops == nil {
		san.Drops = lw.everyOrigin()
	}
	san.Neutralises = &[]string{} // which rules it hides from is for the rules to say
	lw.neutralise(&san, c.part.Ref, key)
	return san
}

// everyOrigin is the name of every label that says where a value is from. A check that no rule hides on has to name the
// values it is added to, so one on every value names them all.
func (lw *lowering) everyOrigin() []string {
	var names []string
	for _, name := range currentNames[RoleSource] {
		names = append(names, name)
	}
	for _, m := range lw.l.models {
		for _, label := range m.Labels[RoleSource] {
			names = append(names, label.Name)
		}
	}
	return sortedSet(names)
}

// saysMoves says whether moves makes a sanitizer or a propagator of a row that says these effects.
func saysMoves(e Effects) bool { return len(e.Moves.Flows) > 0 || e.Moves.None || len(e.Calls) > 0 }

// moves are the moves and the checks of a function. A flow that a check covers is a flow of a sanitizer, the others are
// those of a propagator: each sanitizer and propagator of a function passes on what its own flows carry, so no flow is
// in two of them. A check on a place that a call returns to, or on a part of it, is refused: the rules have no check for
// what a call returns.
func (lw *lowering) moves(row *Row, none *RowPart) {
	flows := gather(row.Parts, func(e Effects) []Flow { return e.Moves.Flows })
	on := make([]*modelCheck, len(flows))
	returning := gather(row.Parts, func(e Effects) []Call { return e.Calls })
	for _, s := range gather(row.Parts, func(e Effects) []CheckUse { return e.AddsCheck }) {
		c, ok := lw.checkOf(s)
		if !ok {
			continue
		}
		reached := false
		for _, call := range returning {
			to := call.v.ReturnTo
			if to == nil {
				continue
			}
			if whole, part := covers(s.v.At, *to); whole || part {
				reached = true
				lw.no(s.part.Ref, "adds_check.at", "what a call returns to "+to.Text+" cannot be checked")
				break
			}
		}
		for i, f := range flows {
			whole, part := covers(s.v.At, f.v.To)
			if part {
				lw.no(s.part.Ref, "adds_check.at", s.v.At.Text+" is only a part of what moves to "+f.v.To.Text)
			}
			if !whole {
				reached = reached || part
				continue
			}
			reached = true
			c.everyVararg = s.v.At.Base == BaseVarargs && s.v.At.Index < 0
			old := on[i]
			// without this, the item with a caveat would stand for the same one written without
			var before string
			var twice bool
			if old != nil {
				before, twice = old.said[c.label]
			}
			switch {
			case old == nil:
				x := c
				x.said = map[string]string{c.label: c.caveat}
				on[i] = &x
			case !slices.Equal(old.drops, c.drops) || c.caveat != "" && old.caveat != "" && c.caveat != old.caveat ||
				twice && before != c.caveat:
				lw.no(s.part.Ref, "adds_check", "two checks on one move differ in only_on_values_from or in caveat")
			default:
				old.more = append(old.more, s.part)
				old.said[c.label] = c.caveat
				old.adds = sortedSet(append(slices.Clone(old.adds), c.adds...))
				old.forEvery = old.forEvery || c.forEvery
				old.everyVararg = old.everyVararg || c.everyVararg
				if old.caveat == "" {
					old.caveat = c.caveat
				}
			}
		}
		if !reached {
			lw.no(s.part.Ref, "adds_check.at", "no move of the row writes to "+s.v.At.Text)
		}
	}
	var plain []model.Flow
	var plainParts []RowPart
	sanitizers := map[string]int{}
	for i, f := range flows {
		if strings.HasSuffix(f.v.From.Text, model.ContentSuffix) {
			lw.no(f.part.Ref, "moves.from", "what a writer was given (.content) can be written to, not read from")
		}
		out := lw.flow(f)
		out.Standard = lw.standard(f.part)
		if out.Standard && row.Name == urlString && lw.rs.URLPartsCheck == nil {
			lw.urlPartsCheck(f.part)
		}
		c := on[i]
		if c == nil {
			plainParts = append(plainParts, f.part)
			plain = append(plain, out)
			continue
		}
		out.ContextDependent = c.caveat
		if c.forEvery {
			c.adds = nil // hidden from every rule, whatever else was added
		}
		k := strings.Join(c.drops, ",") + "+" + strings.Join(c.adds, ",")
		n, ok := sanitizers[k]
		if !ok {
			n = len(lw.rs.Sanitizers)
			sanitizers[k] = n
			san := lw.checkSanitizer(*c, "adds_check")
			san.Symbol = row.Name
			lw.rs.Sanitizers = append(lw.rs.Sanitizers, san)
		}
		lw.join(&lw.rs.Sanitizers[n].Provenance, f.part, c.part)
		lw.join(&lw.rs.Sanitizers[n].Provenance, c.more...)
		lw.rs.Sanitizers[n].EveryVararg = lw.rs.Sanitizers[n].EveryVararg || c.everyVararg
		lw.rs.Sanitizers[n].Flows = append(lw.rs.Sanitizers[n].Flows, out)
	}
	// the calls of a function are on its one propagator, which there is for them alone too
	calls, callParts := lw.calls(row)
	for i := range calls {
		calls[i].Standard = lw.standard(callParts[i])
	}
	p := model.Propagator{Symbol: row.Name, Flows: plain, Calls: calls}
	switch {
	case len(plain) > 0:
		p.Provenance = lw.origin(plainParts[0])
	case none != nil:
		p.Provenance, p.Pure = lw.origin(*none), true
	case len(calls) > 0:
		p.Provenance = lw.origin(callParts[0])
	default:
		return
	}
	lw.join(&p.Provenance, plainParts...)
	lw.join(&p.Provenance, callParts...)
	lw.rs.Propagators = append(lw.rs.Propagators, p)
}
