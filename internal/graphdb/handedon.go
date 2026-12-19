package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// HandedOn answers, for the paths of the findings, where the call of a sync* generator that a `yield*` hands on runs.
//
// The call graph has no line for the call `inner(v)` of `yield* inner(v)` in a generator that is only iterated by loops (see
// deferred): the body of inner runs in those loops, and the edge to it is theirs. A path of the analysis goes through the call
// all the same (outer yields what inner yields), so its hop from outer into inner has no edge of the graph. The paths are put
// where the graph has the edge: Loop gives the place of the loop that runs the body.
type HandedOn struct {
	deferred map[handedKey]bool
	loops    map[[2]string]ir.Position
}

type handedKey struct {
	fn     string
	file   string
	offset int
}

// NewHandedOn reads the program once: the calls that the graph does not write (deferred), and the loops with the sync*
// functions whose bodies they run.
func NewHandedOn(p *sg.Program) *HandedOn {
	h := &HandedOn{deferred: map[handedKey]bool{}, loops: map[[2]string]ir.Position{}}
	if p == nil {
		return h
	}
	s := newSyncStar(p)
	for _, fn := range p.Funcs {
		if LangOf(fn.ID) != ir.LangDart {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee == nil {
					continue
				}
				pos := in.Pos
				if pos.File == "" {
					pos.File = fn.Pos.File
				}
				if s.deferred(in) {
					h.deferred[handedKey{fn.ID, pos.File, pos.Offset}] = true
				}
				ids, _ := s.iterated(in)
				for _, id := range ids {
					k := [2]string{fn.ID, string(id)}
					if old, ok := h.loops[k]; !ok || pos.Offset < old.Offset {
						h.loops[k] = pos.Position()
					}
				}
			}
		}
	}
	return h
}

// Deferred says whether the call at the position, in the function, has no line in the graph.
func (h *HandedOn) Deferred(fn string, pos ir.Position) bool {
	return h.deferred[handedKey{fn, pos.File, pos.Offset}]
}

// Loop gives the place of the loop in consumer that runs the body of callee (the one that has the implicit edge to it).
func (h *HandedOn) Loop(consumer, callee string) (ir.Position, bool) {
	p, ok := h.loops[[2]string{consumer, callee}]
	return p, ok
}
