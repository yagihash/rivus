package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What a caller puts later into the object that a function returned is, for the function, a symbolic element of its result,
// as what a caller passes is one of a parameter (the cells below the parameter). A summary that has the sink reach of such an
// element lets the caller carry the flow: `b := newBus(); b.put(source())` reaches the sink of the reader that newBus started on
// the channel of b (unfilled.go says it where this is not done).
//
// The element is made only where it is needed: a function whose analysis left a read of a cell of what it made unfilled
// (unfilled.go) and that returns what it made is analysed again with the object seeded with the element of its result
// (resultSeeds), so that the read finds it and the sink reach is in the summary. The elements are numbered below
// resultParamBase, the index of a result going down from it (the parameters count up from 0, panicParam is -3).

const resultParamBase = -100

// resultParam is the index of the symbolic element of result i.
func resultParam(i int) int32 { return int32(resultParamBase - i) }

// resultIndex says whether a parameter index is that of a result, and which.
func resultIndex(p int32) (int, bool) {
	if p > resultParamBase {
		return 0, false
	}
	return int(resultParamBase - p), true
}

// resultSeed is an object that a function made and returns as its result i.
type resultSeed struct {
	root Root
	idx  int
}

// returnedMade lists the objects of the function that its returns hand out as a result: the roots that a returned value is.
func (s *state) returnedMade() []resultSeed {
	var out []resultSeed
	seen := map[resultSeed]bool{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				for _, l := range s.locs(r) {
					rs := resultSeed{l.Root, i}
					if madeValue(l.Root) && l.Path == "" && !seen[rs] {
						seen[rs] = true
						out = append(out, rs)
					}
				}
			}
		}
	}
	return out
}

// seedResults gives the objects that the function returns the symbolic element of their result.
func (s *state) seedResults() {
	for _, rs := range s.resultSeeds {
		var pos ir.Pos
		if rs.root.V.Instr != nil {
			pos = rs.root.V.Instr.Pos
		}
		s.add(Loc{rs.root, ""}, ParamElem(int(resultParam(rs.idx)), ""), s.origin(pos, "result"))
	}
}

// withResultSeeds is the analysis of fn, again with its returned objects seeded, when the first one left a sink read of one of
// them unfilled (and returns s itself otherwise, or when the second did not finish).
func (e *Engine) withResultSeeds(fn *sg.Func, s *state) *state {
	if len(s.unfilledLeft) == 0 || s.inDep() {
		return s
	}
	seeds := s.returnedMade()
	if len(seeds) == 0 {
		return s
	}
	s2 := e.newState(fn)
	s2.resultSeeds = seeds
	s2.notAfter = s.limit
	s2.analyze()
	e.noteCellPaths(s2)
	if s2.exceeded {
		e.noteClockSkip(fn, s2.exceededBy)
		return s
	}
	return s2
}

// watchResult makes the call be applied again when the cells of its result change, if the summary has a sink reach of the
// result: the cells are filled by the code after the call (callSig reads the cells of the operands only).
func (s *state) watchResult(cc *callCtx, sum *Summary) {
	for _, sr := range sum.Sinks {
		if _, ok := resultIndex(sr.Elem.Param); ok && sr.Elem.Kind == Param {
			if s.resWatch == nil {
				s.resWatch = map[*sg.Instr]bool{}
			}
			s.resWatch[cc.in] = true
			return
		}
	}
}
