package main

import (
	"fmt"
	"strings"
)

// Hop is a layer that a flow of programs/ or combos/ crosses: the function that the call enters (its name, and the place of its declaration when the
// ground truth gives one) and the place of the call.
type Hop struct {
	Name string
	Decl Pos // zero (File empty) for a callee that has no declaration of its own ("func-lit" has the place of the literal)
	Site Pos
}

// parseHop reads a hop of the ground truth: callee is "<file>:<line>:<col> <name>" and site is "<file>:<line>:<col>". A hop that enters no function (a
// capture of a closure: the edge says so) has no callee.
func parseHop(callee, site string) (Hop, error) {
	var h Hop
	if callee == "" {
		s, err := parseLoc(site)
		if err != nil {
			return h, fmt.Errorf("site: %w", err)
		}
		return Hop{Site: s}, nil
	}
	loc, name, ok := strings.Cut(callee, " ")
	if !ok {
		return h, fmt.Errorf("callee %q is not '<place> <name>'", callee)
	}
	d, err := parseLoc(loc)
	if err != nil {
		return h, fmt.Errorf("callee: %w", err)
	}
	s, err := parseLoc(site)
	if err != nil {
		return h, fmt.Errorf("site: %w", err)
	}
	return Hop{Name: name, Decl: d, Site: s}, nil
}

// uncertainForRow says whether a row that is not reported has an uncertainty. A row with a path (OnPath) counts only the uncertainties that stand on a
// line that the path names: the call of a hop (its site), the source or the sink. An uncertainty elsewhere in a function that the path goes through (a
// call that the value never reaches: strings.ContainsRune in a lexer that the path only calls) says nothing of why this flow was lost, and counting it
// hid a silent miss as an uncertain_miss, out of the ratchet's reach (a silent_miss is judged, an uncertain_miss is not). The lines are compared, not
// the columns: rivus and the ground truth take the column of a call differently. Any other row counts the uncertainties in its function and in the
// functions of the fixture that it calls (uncertainFor).
func (r *Result) uncertainForRow(t Truth) bool {
	if !t.OnPath {
		return r.uncertainFor(t.Func)
	}
	lines := map[Pos]bool{}
	add := func(p Pos) {
		if p.File != "" {
			lines[Pos{File: fileKey(p.File), Line: p.Line}] = true
		}
	}
	add(t.Source)
	add(t.Sink)
	for _, h := range t.Hops {
		add(h.Site)
	}
	for _, u := range r.Uncertainties {
		if u.InFixture && lines[Pos{File: u.Pos.File, Line: u.Pos.Line}] {
			return true
		}
	}
	return false
}
