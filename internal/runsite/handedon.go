package runsite

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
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
	// loops: for a call of a generator (where it is made, and which generator), the loops that run its body, the first
	// by offset. A function may have several loops over the same generator, each over the Iterable of its own call.
	loops map[siteKey]loopAt
}

type siteKey struct {
	loopFn string // the function that holds the loop
	fn     string
	file   string
	offset int
	callee string
}

type loopAt struct{ pos ir.Position }

type handedKey struct {
	fn     string
	file   string
	offset int
}

// NewHandedOn reads the program once: the calls that the graph does not write (deferred), and the loops with the sync*
// functions whose bodies they run.
func NewHandedOn(p *sg.Program, rules *model.Rules) *HandedOn {
	h := &HandedOn{deferred: map[handedKey]bool{}, loops: map[siteKey]loopAt{}}
	if p == nil {
		return h
	}
	s := NewSyncStar(p, rules)
	for _, fn := range p.Funcs {
		if ir.LangOf(ir.FuncID(fn.ID)) != ir.LangDart {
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
				if s.Deferred(in) {
					h.deferred[handedKey{fn.ID, pos.File, pos.Offset}] = true
				}
				s.reached = func(call *sg.Instr, gen *sg.Func) {
					if call.Block == nil || call.Block.Func == nil {
						return
					}
					cf := call.Block.Func
					cp := call.Pos
					if cp.File == "" {
						cp.File = cf.Pos.File
					}
					k := siteKey{fn.ID, cf.ID, cp.File, cp.Offset, gen.ID}
					if old, ok := h.loops[k]; !ok || pos.Offset < old.pos.Offset {
						h.loops[k] = loopAt{pos.Position()}
					}
				}
				s.Iterated(in)
				s.reached = nil
			}
		}
	}
	return h
}

// Deferred says whether the call at the position, in the function, has no line in the graph.
func (h *HandedOn) Deferred(fn string, pos ir.Position) bool {
	return h.deferred[handedKey{fn, pos.File, pos.Offset}]
}

// Loop gives the place of the loop in loopFn that runs the body of callee as called at pos in fn: the loop that the Iterable of
// that very call reaches (not another loop over the same generator).
func (h *HandedOn) Loop(loopFn, fn string, pos ir.Position, callee string) (ir.Position, bool) {
	l, ok := h.loops[siteKey{loopFn, fn, pos.File, pos.Offset, callee}]
	return l.pos, ok
}
