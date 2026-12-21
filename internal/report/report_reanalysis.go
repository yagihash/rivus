package report

import (
	"sort"
)

// MaxReanalysisRounds is how many times in all the code is analysed when functions of dependencies are stopped by a limit: the
// first analysis, and up to two more that leave the stopped functions out.
const MaxReanalysisRounds = 3

// Reanalysis says that the code was analysed more than once: after an analysis in which only functions of dependencies were stopped by
// a limit (the work limit, -func-timeout), those functions are left out as a package declared with -body-replaced is (the
// model's row for a call of them, unmodeled_library_call where there is none; their partial summaries are not used) and
// everything is analysed again. The result of an earlier analysis is not kept; the functions are in summary.functions_cut
// (treated_as: unread_dependency).
type Reanalysis struct {
	// Rounds is how many analyses were made (2 or 3).
	Rounds int `json:"rounds"`
	// Removed are the functions that each round's stop left out of the next, in the order of the rounds.
	Removed []RemovedRound `json:"removed"`
	// BodyReplaced are the packages of all the removed functions, sorted: given to -body-replaced (each is left out whole, more than
	// the functions) they keep the bodies from being read from the first analysis, so that one is enough.
	BodyReplaced []string `json:"body_replaced"`
}

// RemovedRound is the functions that the stop of one analysis left out of the next one.
type RemovedRound struct {
	Round     int `json:"round"`
	Functions int `json:"functions"`
	// Top are the first ten, by name.
	Top []CutFunction `json:"top"`
}

// ReanalysisOf makes the Reanalysis of the rounds before the last one. cuts[i] are the dependency functions that analysis i+1
// had stopped (all, not ten). nil when there is none.
func ReanalysisOf(cuts [][]CutFunction) *Reanalysis {
	if len(cuts) == 0 {
		return nil
	}
	out := &Reanalysis{Rounds: len(cuts) + 1, Removed: []RemovedRound{}}
	pkgs := map[string]bool{}
	for i, c := range cuts {
		fs := append([]CutFunction(nil), c...)
		sortCut(fs)
		rr := RemovedRound{Round: i + 1, Functions: len(fs), Top: fs}
		if len(rr.Top) > maxCutFunctions {
			rr.Top = rr.Top[:maxCutFunctions]
		}
		out.Removed = append(out.Removed, rr)
		for _, f := range fs {
			if f.Package != "" {
				pkgs[f.Package] = true
			}
		}
	}
	for p := range pkgs {
		out.BodyReplaced = append(out.BodyReplaced, p)
	}
	sort.Strings(out.BodyReplaced)
	return out
}

// Treated returns fs marked as left out of the analysis (TreatedAs), for the list of the functions that a limit stopped.
func Treated(fs []CutFunction) []CutFunction {
	out := make([]CutFunction, len(fs))
	for i, f := range fs {
		f.TreatedAs = TreatedUnreadDependency
		out[i] = f
	}
	return out
}

// AddReanalysisReasons makes the report of the last analysis say what the earlier ones stopped on. A function stopped by the work
// limit and left out is no reason to call the result incomplete (exit 0); one stopped by -func-timeout is (func_timeout:
// which functions the clock stops depends on the load of the machine, so the result is not the same on every run).
func (r *Report) AddReanalysisReasons(cuts [][]CutFunction) {
	for _, c := range cuts {
		for _, f := range c {
			if f.Limit == "func_timeout" {
				for _, x := range r.Summary.IncompleteReasons {
					if x == ReasonFuncTimeout {
						return
					}
				}
				r.Summary.IncompleteReasons = append(r.Summary.IncompleteReasons, ReasonFuncTimeout)
				r.Summary.Incomplete = true
				return
			}
		}
	}
}
