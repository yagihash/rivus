package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/sg"
)

// What the objects that a function makes hold, for its summary (Go): a walk over ptrAlias from an object to the cells that
// point to a parameter.

// heldGraph is ptrAlias as the walks of one summary read it, made when first asked for, and what the walks left out. The zero
// value is ready.
type heldGraph struct {
	cells map[Root][]Loc // the cells of ptrAlias by their root, sorted
	leads map[Root]bool  // the objects from whose cells a parameter can be reached
	// deep and many say that a walk left out an alias: over the depth of aliasDepth, or over maxAliasOuts of them or of the
	// ways to one object.
	deep, many bool
	walked     int // the objects that the walks have gone into
}

func (s *state) readHeld(g *heldGraph) {
	if g.cells != nil {
		return
	}
	g.cells, g.leads = map[Root][]Loc{}, map[Root]bool{}
	from := map[Root][]Root{} // the objects that hold a root
	var work []Root
	lead := func(r Root) {
		if !g.leads[r] {
			g.leads[r] = true
			work = append(work, r)
		}
	}
	var direct []Root
	for c, ts := range s.ptrAlias {
		g.cells[c.Root] = append(g.cells[c.Root], c)
		for t := range ts {
			if _, ok := s.paramRoot[t.Root]; ok {
				if t.Root.V.Kind == sg.KParam {
					direct = append(direct, c.Root)
				}
			} else if t.Path == "" {
				from[t.Root] = append(from[t.Root], c.Root)
			}
		}
	}
	for _, cs := range g.cells {
		slices.SortFunc(cs, cmpLoc)
	}
	for _, r := range direct {
		lead(r)
	}
	for len(work) > 0 {
		r := work[len(work)-1]
		work = work[:len(work)-1]
		for _, holder := range from[r] {
			lead(holder)
		}
	}
}

// heldObject is an object on the way of heldParams: its cells at or below from are said below above. on are the objects
// on the way to it and itself.
type heldObject struct {
	from  Loc
	above string
	on    []Root
}

// heldParams are the cells that ptrAlias says point to a parameter, among those of the object at from and of the objects
// that those cells hold, as entries with Path, Param and TPath set. holder is the object that from is put into (from's own
// root when into none), which stops a circle, as the objects on the way do.
//
// Objects that point at each other give a number of ways that is exponential in their number, so the walk goes nearest
// first, only into objects from which a parameter can be reached, at most maxAliasOuts times into one, and stops at
// maxAliasOuts entries, which is all that a summary keeps (boundAliases); the entries of the cells of from itself are all
// said whatever their number (Summary.Unfollowed keeps them all). An entry over the depth of aliasDepth is said
// too: boundAliases leaves it out and notes it. What the walk does not say is told in g.deep and g.many.
func (s *state) heldParams(g *heldGraph, from Loc, above string, holder Root) []AliasOut {
	s.readHeld(g)
	depth := aliasDepth(s.eng.opts.K)
	var out []AliasOut
	said := map[AliasOut]bool{}
	into := map[Root]int{}
	work := []heldObject{{from, above, []Root{holder, from.Root}}}
	for i := 0; i < len(work); i++ {
		o := work[i]
		g.walked++
		for _, c := range g.cells[o.from.Root] {
			if !pathHasPrefix(c.Path, o.from.Path) {
				continue
			}
			path := o.above + c.Path[len(o.from.Path):]
			if path == "" || elementOfParam(path) {
				continue
			}
			targets := make([]Loc, 0, len(s.ptrAlias[c]))
			for t := range s.ptrAlias[c] {
				targets = append(targets, t)
			}
			slices.SortFunc(targets, cmpLoc) // which entries are kept must not depend on the order of the map
			for _, t := range targets {
				if param, ok := s.paramRoot[t.Root]; ok {
					a := AliasOut{Path: path, Param: param, TPath: t.Path}
					if t.Root.V.Kind != sg.KParam || said[a] {
						continue
					}
					// the cells of the object itself are as many as the function has, and boundAliases cuts what is said;
					// the objects that they hold are where the entries multiply
					if i > 0 && len(out) >= maxAliasOuts {
						g.many = true
						return out
					}
					said[a] = true
					out = append(out, a)
					continue
				}
				if t.Path != "" || !g.leads[t.Root] || slices.Contains(o.on, t.Root) {
					continue
				}
				switch {
				case pathDepth(path) > depth:
					g.deep = true
				case into[t.Root] == maxAliasOuts:
					g.many = true
				default:
					into[t.Root]++
					work = append(work, heldObject{Loc{t.Root, ""}, path + "/*", append(slices.Clip(o.on), t.Root)})
				}
			}
		}
	}
	return out
}
