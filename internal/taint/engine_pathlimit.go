package taint

import (
	"sort"
)

// pathLimitRecords are the records of the functions whose cells are coarser than the code, each with the list of its
// functions. A function whose merge dropped the part of a captured value is in the second record only: what it can
// lose is said there. The first says that a cut can lose flows too (ptrcut.go); a path that ends at the one part of the
// parts that the declared type lacks (typedCell) is a cut like that of the depth.
func (e *Engine) pathLimitRecords() []*Uncertainty {
	var coarser, lossy []string
	for fn := range e.coarsened {
		if !e.capMerged[fn] {
			coarser = append(coarser, e.funcID(fn))
		}
	}
	for fn := range e.capMerged {
		lossy = append(lossy, e.funcID(fn))
	}
	depth := "at depth " + itoa(e.opts.K) + " (in the functions of the dependencies: " + itoa(e.depK()) + ")"
	var out []*Uncertainty
	add := func(ids []string, detail string) {
		if len(ids) == 0 {
			return
		}
		sort.Strings(ids)
		u := newUncertainty(KindDepthLimit, "path_limit: in "+itoa(len(ids))+detail, "")
		u.Candidates = ids
		out = append(out, u)
	}
	add(coarser, " functions the access paths were cut "+depth+
		", a part that the declared type of a value does not have was kept as one with the other such parts of the value, or the cells of a parameter were merged into the whole of it: what is told apart in the code is not told apart here. This mostly adds flows, but it can also lose some (a value written below a cut through several pointers is not followed): it does not say that no flow is missing")
	add(lossy, " functions the cells of a parameter were merged into the whole of it, the parts of captured values with them, "+
		"and the whole does not carry what a function value captured: flows of captured values can be lost here (not only added). "+
		"Access paths may have been cut in these functions too, "+depth)
	return out
}
