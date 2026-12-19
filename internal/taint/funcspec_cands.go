package taint

import "github.com/yagihash/rivus/internal/ir"

// specCandidates are the candidates of a call of a function value that an analysis with function values given
// (funcspec.go) applies. A call of a parameter has all the functions that any caller of the function passes there as
// candidates (valuecalls), but this analysis was given the ones one caller passes (a seed of the parameter, at the step
// of the parameter itself): the others are not called here, and applying them is what made N callers that each pass
// another function cost N analyses of N summaries. The candidates that came through a parameter with such a seed are
// narrowed to the seeds; the others (chosen in the function, through a parameter without a seed, or when the candidates
// are the elements of a container) stay. When no candidate of a parameter is among its seeds (the seeds name functions
// that valuecalls does not list) all of them stay, so that the narrowing never leaves a call without what it did before.
//
// The result is a subset of the candidates, so a flow that is lost is one that this caller cannot make (an over-approximation
// of the general analysis, which keeps every caller's functions); the general analysis is as before.
func (s *state) specCandidates(callee *ir.Callee) func(ir.ValueCand) bool {
	if s.spec == nil || len(s.spec.seeds) == 0 || callee.ValueElems {
		return nil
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
	if len(seeded) == 0 {
		return nil
	}
	hit := map[int]bool{}
	for _, c := range callee.ValueCands {
		if ids := seeded[c.Param]; c.Param >= 0 && ids[string(c.ID)] {
			hit[c.Param] = true
		}
	}
	return func(c ir.ValueCand) bool {
		ids := seeded[c.Param]
		if c.Param < 0 || ids == nil || !hit[c.Param] {
			return true
		}
		return ids[string(c.ID)]
	}
}

// noteCandidateParams records that the parameters the candidates of the call came through hold a function value that this
// function calls (Summary.FuncCallParams): a caller whose argument holds functions has the function analysed with them, and
// specCandidates then applies only the ones that caller gave.
func (s *state) noteCandidateParams(callee *ir.Callee) {
	if !s.funcCellsOn() || callee.ValueElems {
		return
	}
	for _, c := range callee.ValueCands {
		if c.Param < 0 || c.Param >= len(s.fn.Params) {
			continue
		}
		if s.funcParams == nil {
			s.funcParams = map[int]bool{}
		}
		s.funcParams[c.Param] = true
	}
}
