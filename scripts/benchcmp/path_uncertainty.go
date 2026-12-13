package main

import (
	"fmt"
	"sort"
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
//
// One kind is counted in the function of the row wherever it stands: numeric_stop, which says that the data of a source of that function became a
// number or a bool and is not followed (the default flags). A row whose context has no call (an element of an array, a field, a reference) has no hop
// at the line of the call that turns the data into a number, so the lines of its path never name it, and the flow lost there would be a silent miss
// that rivus did say something about.
func (r *Result) uncertainForRow(t Truth) bool {
	if !t.OnPath {
		return r.uncertainFor(t.Func)
	}
	return len(r.pathHits(t)) > 0
}

// pathHits are the uncertainties that uncertainForRow counts for a row with a path, as "<kind>@<place>/<role>" (role: source, sink or hop<N>, the
// number being the place of the hop in the path from 1; sorted, each once). The column of uncertainty_kinds of an uncertain_miss row carries them, so
// that whoever reads the output can see whether the uncertainty is of this flow or of another call on the same line.
func (r *Result) pathHits(t Truth) []string {
	roles := map[Pos][]string{}
	add := func(p Pos, role string) {
		if p.File != "" {
			k := Pos{File: fileKey(p.File), Line: p.Line}
			roles[k] = append(roles[k], role)
		}
	}
	add(t.Source, "source")
	add(t.Sink, "sink")
	for i, h := range t.Hops {
		add(h.Site, fmt.Sprintf("hop%d", i+1))
	}
	seen := map[string]bool{}
	var out []string
	for _, u := range r.Uncertainties {
		if !u.InFixture {
			continue
		}
		for _, role := range roles[Pos{File: u.Pos.File, Line: u.Pos.Line}] {
			h := u.Kind + "@" + u.Pos.String() + "/" + role
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	for _, u := range r.Uncertainties {
		if u.InFixture && u.Kind == "numeric_stop" && inFunc(u, t.Func) && len(roles[Pos{File: u.Pos.File, Line: u.Pos.Line}]) == 0 {
			h := u.Kind + "@" + u.Pos.String() + "/func"
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	sort.Strings(out)
	return out
}

// inFunc says whether the uncertainty u is in the function fn of a row: by the name that funcName makes of it, or, for a symbol that funcName does not
// cut (Rust: "crate::module::fn"), by the last part of the symbol.
func inFunc(u Uncertainty, fn string) bool {
	if fn == "" {
		return false
	}
	if u.Func == fn {
		return true
	}
	i := strings.LastIndex(u.Sym, "::")
	return i >= 0 && u.Sym[i+2:] == fn
}
