package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// traced is what trace gives for an element: its steps, and the part of them that comes first and is not the work of the
// function (lead).
type traced struct {
	steps, lead *rope
}

// trace reconstructs the steps that led to the element in the cell.
func (s *state) trace(l Loc, e Elem) *rope {
	return s.traceWithLead(l, e).steps
}

// traceWithLead is trace that also gives the lead: the steps of the function that wrote a global variable the element was read
// from. It is a part of the rope of the steps (nil when the element was not read from a global variable). A caller that applies
// the summary puts it before its call: the writer ran before the call and not in it.
func (s *state) traceWithLead(l Loc, e Elem) traced {
	key := ref{l, e}
	if t, ok := s.traceMemo[key]; ok {
		return t
	}
	r, lead := s.traceUncached(l, e)
	t := traced{r, lead}
	// The reason an element got into a cell never changes, so the steps do
	// not; but an element that is not there yet has none to give.
	if s.whyOf(key) != nil {
		if s.traceMemo == nil {
			s.traceMemo = map[ref]traced{}
		}
		s.traceMemo[key] = t
	}
	return t
}

func (s *state) traceUncached(l Loc, e Elem) (out, lead *rope) {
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
					lead = ws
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
	if cut {
		n := newUncertainty(KindDepthLimit, "path_steps_omitted: the path was followed back for "+itoa(maxPathSteps)+
			" reasons and no further; the steps before this one (up to the source) were left out", "")
		out = leaf(newRec("", "the steps before this one were left out", cpos{}, nil, []*Uncertainty{n}))
	}
	for i := len(chunks) - 1; i >= 0; i-- {
		out = cat(out, chunks[i])
	}
	return out, lead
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

// stepsAfterLead is the steps of the element without its lead, and the lead (the steps of the writer of a global variable, which
// ran before the call that applies the summary and are shown before it). The steps as they are, and no lead, when the lead is not
// the first part of them (a summary that was joined with another keeps the steps of the shorter one).
//
// The lead is found by its node. It is made as the leftmost part of the steps (traceUncached), and a summary keeps the two
// together. Ropes that are the same are made one node (rope_share.go), which adds no match: on the way down the left side
// every node is a part of the one above it, so no two of them have the same content, and the lead matches only where it was.
func (oe OutElem) stepsAfterLead() (steps, lead *rope) {
	if rest, ok := oe.Steps.dropLead(oe.Lead); ok {
		return rest, oe.Lead
	}
	return oe.Steps, nil
}
