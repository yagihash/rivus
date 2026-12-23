package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
)

// specCandidates are the candidates of a call of a function value that an analysis with function values given
// (funcspec.go) applies. A call of a parameter has all the functions that any caller of the function passes there as
// candidates (valuecalls), but this analysis was given the ones one caller passes (a seed of the parameter, at the step
// of the parameter itself): the others are not called here, and applying them is what made N callers that each pass
// another function cost N analyses of N summaries. The candidates that came through a parameter with such a seed are
// narrowed to the seeds; the others (chosen in the function, through a parameter without a seed, or when the candidates
// are the elements of a container) stay. When no candidate of a parameter is among its seeds (the seeds name functions
// that valuecalls does not list) all of them stay, so that the narrowing never leaves a call without what it did before.
//
// narrowed is false when all of them stay; else kept are the places of the ones that stay, ascending. The candidates
// that are dropped are not gone over, so the cost is that of the ones kept and of the seeds.
//
// The result is a subset of the candidates, so a flow that is lost is one that this caller cannot make (an over-approximation
// of the general analysis, which keeps every caller's functions); the general analysis is as before.
func (s *state) specCandidates(callee *ir.Callee, site *candSite) (kept []int, narrowed bool) {
	if s.spec == nil || len(s.spec.seeds) == 0 || callee.ValueElems {
		return nil, false
	}
	seeded := map[int]map[string]bool{}
	for _, sd := range s.spec.seeds {
		if sd.path != "" {
			continue
		}
		if seeded[sd.param] == nil {
			seeded[sd.param] = map[string]bool{}
		}
		seeded[sd.param][sd.id] = true
	}
	// came says whether the candidate at the place i came through the parameter
	came := func(i, param int) bool { return callee.ValueCands[i].Param == param }
	hit := map[int]bool{}
	for param, ids := range seeded {
		for id := range ids {
			if param >= 0 && slices.ContainsFunc(site.at[id], func(i int) bool { return came(i, param) }) {
				hit[param] = true
			}
		}
	}
	if len(hit) == 0 {
		return nil, false
	}
	for param, places := range site.byParam {
		if !hit[param] {
			kept = append(kept, places...)
			continue
		}
		for id := range seeded[param] {
			for _, i := range site.at[id] {
				if came(i, param) {
					kept = append(kept, i)
				}
			}
		}
	}
	slices.Sort(kept)
	return kept, true
}

// noteCandidateParams records that the parameters the candidates of the call came through hold a function value that this
// function calls (Summary.FuncCallParams): a caller whose argument holds functions has the function analysed with them, and
// specCandidates then applies only the ones that caller gave.
func (s *state) noteCandidateParams(site *candSite, callee *ir.Callee) {
	if !s.funcCellsOn() || callee.ValueElems {
		return
	}
	for param := range site.byParam {
		if param < 0 || param >= len(s.fn.Params) {
			continue
		}
		if s.funcParams == nil {
			s.funcParams = map[int]bool{}
		}
		s.funcParams[param] = true
	}
}
