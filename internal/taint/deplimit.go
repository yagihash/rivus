package taint

// Uncertainties of a dependency are not in the output (newNote). One of them is: a call of a function value that was not
// followed because more functions reach it than rivus keeps. The project passes those functions, and without the note
// their flows are missing with nothing said. It is told once for each function of a dependency that has such a call.

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
)

// keepDepLimit keeps the note n of a call that left out found functions, when the state is of a dependency (that of a
// project function is kept by newNote already).
func (s *state) keepDepLimit(n *Uncertainty, found int) {
	if !s.inDep() {
		return
	}
	n.depCandidates = found
	s.uncertain = append(s.uncertain, n)
}

// depLimits collects those notes: the function of the dependency -> its call places -> the number of functions there.
type depLimits map[string]*depLimit

type depLimit struct {
	first *Uncertainty // the note at the smallest place, so that the order of the work does not matter
	sites map[string]bool
	most  int
}

func (d depLimits) add(s *state) {
	for _, u := range s.uncertain {
		if u.depCandidates == 0 {
			continue
		}
		l := d[u.Func]
		if l == nil {
			l = &depLimit{first: u, sites: map[string]bool{}}
			d[u.Func] = l
		}
		if posBefore(u.pos, l.first.pos) {
			l.first = u
		}
		l.sites[posKey(u.pos)+":"+itoa(u.pos.Line)+":"+itoa(u.pos.Col)] = true
		l.most = max(l.most, u.depCandidates)
	}
}

// notes are the uncertainties of the output, one for each function, in the order of the functions.
func (d depLimits) notes(e *Engine) []*Uncertainty {
	funcs := make([]string, 0, len(d))
	for f := range d {
		funcs = append(funcs, f)
	}
	sort.Strings(funcs)
	var out []*Uncertainty
	for _, f := range funcs {
		l := d[f]
		u := *l.first
		u.Dependency = true
		u.Detail = "candidate_limit: " + f + ", a function of a dependency, calls a function value that " + itoa(l.most) +
			" functions are passed to, more than the " + itoa(ir.ValueEnumerateMost) + " that rivus keeps; none of them is followed (rivus' limit, not the code's)"
		if n := len(l.sites); n > 1 {
			u.Detail += " [" + itoa(n) + " such calls in the function; the number is the largest and the place is the first]"
		}
		e.fill(&u)
		out = append(out, &u)
	}
	return out
}
