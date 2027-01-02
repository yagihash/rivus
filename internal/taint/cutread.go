package taint

import "github.com/yagihash/rivus/internal/ir"

// The locations of a value are cut at the depth limit before the steps of what is done with the value are added (prepareLocs),
// so a cell can lack the steps in the middle of its path: below "/V/V/V" an element of a slice that is a field S is at
// "/V/V/V/[]/*". A callee that reads the parameter at a deep path ("/V/V/V/S/*/[]/*/A") does not match such a cell, so the
// path of the read is also cut at the depth of the caller, as a write is (cutOf).

// cutReads is what the reads find only when their paths are cut: the cells below the cut that no read of the whole path
// found (full is what those found). The read of the whole path stays what it was, with what it knows about where each
// element is below it; of these nothing is known but that they are below the cut, so they have no Rel and are Cut.
func (s *state) cutReads(reads []Loc, full [][]found) []found {
	var out []found
	var had map[ref]bool // made for the first path that is cut: most are not
	for _, l := range reads {
		p, _ := normPath(l.Path)
		kept, cut := s.trunc(l.Root, p, s.k())
		if !cut {
			continue
		}
		if had == nil {
			had = map[ref]bool{}
			for _, fs := range full {
				for _, f := range fs {
					had[ref{f.Cell, f.Orig}] = true
				}
			}
		}
		for _, f := range s.collect(Loc{l.Root, kept}) {
			// what a closure captured is not a part of the value (capcells.go)
			if r := (ref{f.Cell, f.Orig}); !had[r] && !hasCapSeg(f.Rel) {
				had[r] = true
				f.Rel, f.Cut = "", true
				out = append(out, f)
			}
		}
	}
	return out
}

// cutReadNote is the access_path_truncated note of the hop that takes an element that cutReads found.
func (s *state) cutReadNote(f *found, pos ir.Pos) *Uncertainty {
	return s.cutNote(f.Cell.Root, f.Cell.Path, -1, "read", pos)
}
