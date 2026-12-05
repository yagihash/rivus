package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// trace reconstructs the steps that led to the element in the cell.
func (s *state) trace(l Loc, e Elem) *rope {
	key := ref{l, e}
	if r, ok := s.traceMemo[key]; ok {
		return r
	}
	r := s.traceUncached(l, e)
	// The reason an element got into a cell never changes, so the steps do
	// not; but an element that is not there yet has none to give.
	if s.whyOf(key) != nil {
		if s.traceMemo == nil {
			s.traceMemo = map[ref]*rope{}
		}
		s.traceMemo[key] = r
	}
	return r
}

func (s *state) traceUncached(l Loc, e Elem) *rope {
	var chunks []*rope
	seen := map[ref]bool{}
	cur := ref{l, e}
	cut := false
	for len(chunks) < maxPathSteps {
		if seen[cur] {
			break
		}
		seen[cur] = true
		w := s.whyOf(cur)
		if w == nil {
			// An element read from the global store has no reason here: the
			// function that wrote it does (CORE-B).
			if g := cur.Loc.Root.V; g != nil && g.Kind == sg.KGlobal {
				if ws := s.eng.globals.writerSteps(g, cur.Loc.Path, cur.E); ws != nil {
					chunks = append(chunks, ws)
				}
			}
			break
		}
		chunks = append(chunks, s.stepsOf(w))
		if w.from == nil {
			break
		}
		cur = *w.from
		if len(chunks) == maxPathSteps && !seen[cur] {
			cut = true // the walk back to the source stops here: what is before is not in the path
		}
	}
	var out *rope
	if cut {
		n := newUncertainty(KindDepthLimit, "path_steps_omitted: the path was followed back for "+itoa(maxPathSteps)+
			" reasons and no further; the steps before this one (up to the source) were left out", "")
		out = leaf(newRec("", "the steps before this one were left out", cpos{}, nil, []*Uncertainty{n}))
	}
	for i := len(chunks) - 1; i >= 0; i-- {
		out = cat(out, chunks[i])
	}
	return out
}

// posKey names a position, for keys.
func posKey(p ir.Pos) string { return p.File + ":" + itoa(p.Offset) }

// guardAnswer is a remembered answer of guardsOfChain; it holds until a
// guard is dropped from some element (the epoch changes).
type guardAnswer struct {
	epoch    int
	gs       []Guard
	overflow bool
}

// cachedCollect is a remembered answer of collect, valid while the root has
// the version it had.
type cachedCollect struct {
	ver   int
	found []found
}
