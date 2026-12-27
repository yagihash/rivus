package taint

// Uncertainties of a dependency are not in the output (newNote). Two of them are: a call of a function value that was not
// followed because more functions reach it than rivus keeps, and (Dart) one that was not followed because its callers
// were not followed far enough (also when nearer callers gave functions, which are followed). The project passes those functions, and without the note their flows are missing with
// nothing said. Each is told once for each function of a dependency that has such a call.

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

// keepDepCallers is keepDepLimit for the note n of the call c, when callers of the called value were not followed far
// enough (with or without functions found nearer). It is kept for Dart only.
func (s *state) keepDepCallers(n *Uncertainty, c *ir.Callee) {
	if !c.CallersCut() || !s.inDep() || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return
	}
	n.depCallers = true
	s.uncertain = append(s.uncertain, n)
}

// depLimits collects those notes: the function of the dependency and the limit -> its call places.
type depLimits map[depLimitKey]*depLimit

type depLimitKey struct {
	fn      string
	callers bool // the limit on the callers, not the one on the number of candidates
}

type depLimit struct {
	first *Uncertainty // the note at the smallest place, so that the order of the work does not matter
	sites map[string]bool
	most  int
}

func (d depLimits) add(s *state) {
	for _, u := range s.uncertain {
		if u.depCandidates == 0 && !u.depCallers {
			continue
		}
		k := depLimitKey{u.Func, u.depCallers}
		l := d[k]
		if l == nil {
			l = &depLimit{first: u, sites: map[string]bool{}}
			d[k] = l
		}
		if posBefore(u.pos, l.first.pos) {
			l.first = u
		}
		l.sites[posKey(u.pos)+":"+itoa(u.pos.Line)+":"+itoa(u.pos.Col)] = true
		l.most = max(l.most, u.depCandidates)
	}
}

// notes are the uncertainties of the output, one for each function and limit, in the order of the functions.
func (d depLimits) notes(e *Engine) []*Uncertainty {
	keys := make([]depLimitKey, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].fn != keys[j].fn {
			return keys[i].fn < keys[j].fn
		}
		return !keys[i].callers && keys[j].callers
	})
	var out []*Uncertainty
	for _, k := range keys {
		l := d[k]
		u := *l.first
		u.Dependency = true
		number := ""
		if k.callers {
			// a new note: the first may be that of a call that found some functions, which is of another kind
			n := newUncertainty(KindDepthLimit, "caller_depth_limit: "+k.fn+", a function of a dependency, calls a function value whose callers were followed only "+
				itoa(ir.ValueCallerDepth)+" calls up; what is passed from further up is not followed (rivus' limit, not the code's)", u.Symbol)
			n.Func, n.pos, n.Dependency = u.Func, u.pos, true
			// what a call with no function told of itself stays
			n.Recv, n.Operands, n.StopsFlow = u.Recv, u.Operands, u.StopsFlow
			u = *n
		} else {
			u.Detail = "candidate_limit: " + k.fn + ", a function of a dependency, calls a function value that " + itoa(l.most) +
				" functions are passed to, more than the " + itoa(ir.ValueEnumerateMost) + " that rivus keeps; none of them is followed (rivus' limit, not the code's)"
			number = "the number is the largest and "
		}
		if n := len(l.sites); n > 1 {
			u.Detail += " [" + itoa(n) + " such calls in the function; " + number + "the place is the first]"
		}
		e.fill(&u)
		out = append(out, &u)
	}
	return out
}
