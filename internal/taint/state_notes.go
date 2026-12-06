package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// withCutNote is the hop with the access_path_truncated note added (a copy: the hop may be shared with the other
// destinations of a write). Only the hop that goes through a cut path has it: the part below the cut is taken to be
// tainted as well, so a flow that goes on from here may be there only because of the cut. The note says where (the
// function, the root, the path kept: the first levels before the cut), at which depth, and how deep the path was.
// verb is "stored" (the element was put into the cell at the cut path) or "read" (the element was read below it).
func (s *state) withCutNote(w *why, root Root, kept string, fullDepth int, verb string) *why {
	if w == nil || s.fn == nil || hasKind(w.notes(), KindAccessPathTruncated) {
		return w
	}
	c := *w
	c.rare = w.copyRare()
	scope := "project"
	if s.fn.Dep {
		scope = "dependency"
	}
	rn := "?"
	if root.V != nil {
		rn = root.V.Name
	}
	if len(kept) > 80 {
		kept = kept[:80] + "..."
	}
	c.setNotes(appendNote(c.notes(), s.pathNote(KindAccessPathTruncated,
		"an access path was cut at depth "+itoa(s.k())+" ("+scope+" function "+s.eng.funcID(s.fn)+"): the value was "+verb+" at "+rn+kept+
			" from "+deepText(fullDepth)+"; what is below the cut is taken to be tainted as well, so the flow from here "+
			"may exist only because of the cut (more flows than there are, never fewer)", w.pos.pos())))
	return &c
}

func deepText(n int) string {
	if n > 0 {
		return "a path " + itoa(n) + " levels deep"
	}
	return "a longer path"
}

// pathNote is an uncertainty that belongs to one hop of a path. It is shown
// with the findings whose path contains the hop, not in the program-level
// list: "container_element_imprecision" only matters where it influenced a
// result.
func (s *state) pathNote(kind, detail string, pos ir.Pos) *Uncertainty {
	u := newUncertainty(kind, detail, "")
	u.Func = s.eng.funcID(s.fn)
	u.pos = pos
	return u
}

func hasKind(notes []*Uncertainty, kind string) bool {
	for _, n := range notes {
		if n.Kind == kind {
			return true
		}
	}
	return false
}

// appendNote adds a note without touching the slice other hops share.
func appendNote(notes []*Uncertainty, u *Uncertainty) []*Uncertainty {
	if u == nil {
		return notes
	}
	return append(append([]*Uncertainty(nil), notes...), u)
}

func hasElementSegment(p string) bool {
	return strings.Contains(p, "/[]") || hasIdxSeg(p) || strings.HasSuffix(p, "/[k]") || strings.Contains(p, "/[k]/")
}

// withContainerNote marks a hop that moves data in or out of the elements of
// a slice, array, map or channel: the elements are not told apart, and
// writes through aliases of the container are not followed.
func (s *state) withContainerNote(w *why, from, to string) *why {
	if w == nil || hasKind(w.notes(), KindContainerImprecision) || !(hasElementSegment(from) || hasElementSegment(to)) {
		return w
	}
	w.setNotes(appendNote(w.notes(), s.pathNote(KindContainerImprecision,
		"the elements of the container are not told apart, and writes through other references to it are not followed", w.pos.pos())))
	return w
}
