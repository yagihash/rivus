package taint

import "github.com/yagihash/rivus/internal/model"

// hasPartSeg reports whether a path (below the place that is read) goes through the step of a named part of a model (`#value`,
// model.PartStep). The content step of a writer is not one: what was written is the data of the writer.
func hasPartSeg(p string) bool {
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if len(seg) > 0 && seg[0] == '#' && seg != model.ContentStep {
			return true
		}
		i = end
	}
	return false
}

// bareFounds is what a bare read keeps of what was found: not what a cell below a named part holds, and the elements of a parameter
// that are left are made bare, so that the caller does not read the parts of what it passes either (Elem.bare). What was found in
// a cell that holds the place that is read (Rel is empty) is kept: a part is below the place, not above it.
func bareFounds(fs []found) []found {
	out := make([]found, 0, len(fs))
	for _, f := range fs {
		if hasPartSeg(f.Rel) {
			continue
		}
		f.E = f.E.WithBare()
		out = append(out, f)
	}
	return out
}
