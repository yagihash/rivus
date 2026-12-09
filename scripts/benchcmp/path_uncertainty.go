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

// pathFuncs are the functions that the path of the row goes through: the function of the row, the functions that hold its source, its sink, and each
// hop's call and callee. A closure is the function that holds it (the names of the uncertainties have their closures cut). For a row that has no hops
// the path is the function of the row and the functions of its two places. Without a Source (Dart, Rust) the places cannot be turned into functions: the
// names of the hops are used, as the names of the uncertainties are made (funcName).
func (r *Result) pathFuncs(t Truth) map[string]bool {
	set := map[string]bool{t.Func: true}
	add := func(name string) {
		if name != "" {
			set[name] = true
		}
	}
	if r.src != nil {
		add(r.src.funcAt(t.Source))
		add(r.src.funcAt(t.Sink))
		for _, h := range t.Hops {
			add(r.src.funcAt(h.Site))
			add(r.src.funcAt(h.Decl))
			if h.Name != "" && r.src.funcs[h.Name] {
				add(h.Name)
			}
		}
		return set
	}
	for _, h := range t.Hops {
		if h.Name != "" && h.Name != "func-lit" {
			add(funcName("#" + h.Name))
		}
	}
	return set
}

// uncertainForRow says whether a row that is not reported has an uncertainty. A row with a path (OnPath) counts only the uncertainties in the functions of
// the path: the ones that lie in a function that the path only calls, or that the program only has, say nothing of why this flow was lost. Any other row
// counts the ones in its function and in the functions of the fixture that it calls (uncertainFor).
func (r *Result) uncertainForRow(t Truth) bool {
	if !t.OnPath {
		return r.uncertainFor(t.Func)
	}
	return r.uncertainIn(r.pathFuncs(t))
}
