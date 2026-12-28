package sites

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// A sink of a field (model.Sink.FieldWrite) is an assignment: its Symbol is a type and the names of the fields below it,
// "pkg.Type.F.G". Which assignments of a function are to that place is told here: the values of the function that are
// the named places of it are followed from the type through the reads of the fields (`u := q.URL; u.Host = v`), and an
// assignment to a field of one of them is at the place, or above it (`q.URL = u`, which writes all below URL), or below
// it (`q.URL.User.Name = v` for URL). A copy of a structure is a place of its own, so a value is followed only where it
// refers to the same memory.

// fieldWrite is one rule that an assignment is at: the sink of the rule, and what is still to be named below the
// assigned value to reach its place ("" for all of the value).
type fieldWrite struct {
	sink model.Sink
	rest string
}

// fieldWrites finds the assignments of one function that the field sinks are about.
type fieldWrites struct {
	fn    *ir.Func
	canon ir.TypeCanon
	sinks map[string][]model.Sink
	paths []string // the keys of sinks, sorted
	// at are, for each path, the places that each local may be: path[:i] names the local. Made at the first assignment
	// to a field of the path's names.
	at map[string]map[ir.LocalID]map[int]bool
}

func newFieldWrites(fn *ir.Func, canon ir.TypeCanon, sinks map[string][]model.Sink, paths []string) *fieldWrites {
	return &fieldWrites{fn: fn, canon: canon, sinks: sinks, paths: paths, at: map[string]map[ir.LocalID]map[int]bool{}}
}

// of are the sinks that the field_store in is at, in the order of their paths.
func (w *fieldWrites) of(in ir.Instr) []fieldWrite {
	if in.Op != ir.OpFieldStore || len(in.Args) != 2 {
		return nil
	}
	var out []fieldWrite
	for _, path := range w.paths {
		// a path that does not name the field cannot be written by it, unless it ends above it
		places := w.places(path)[in.Args[0]]
		best, found := "", false
		for i := range places {
			rest, ok := restBelow(path, i, in.Field)
			// the shortest is the one that reads the most
			if ok && (!found || len(rest) < len(best)) {
				best, found = rest, true
			}
		}
		if !found {
			continue
		}
		for _, s := range w.sinks[path] {
			out = append(out, fieldWrite{s, best})
		}
	}
	return out
}

// restBelow is what path names below the field of a value that is path[:i], and false where the field is beside it.
func restBelow(path string, i int, field string) (rest string, ok bool) {
	if i == len(path) {
		return "", true // below the place that is named
	}
	after, ok := strings.CutPrefix(path[i:], "."+field)
	if !ok || after != "" && after[0] != '.' {
		return "", false
	}
	return strings.TrimPrefix(after, "."), true
}

// typePlace is where path names the type of the local: the length of the type at its head.
func (w *fieldWrites) typePlace(path string, l ir.LocalID) (int, bool) {
	return TypeHead(path, TypeKey(w.canon.Canon(string(w.fn.Locals[l].Type))), w.canon)
}

// TypeHead is where the path of a field sink ("pkg.Type.F.G") names the type of the key (TypeKey): the length of the type
// at its head, which names of a field follow.
func TypeHead(path, key string, canon ir.TypeCanon) (int, bool) {
	if key == "" {
		return 0, false
	}
	for i := range len(path) {
		if path[i] != '.' {
			continue
		}
		if head := path[:i]; model.MatchMajor(head, key) || canon.Canon(head) == key {
			return i, true
		}
	}
	return 0, false
}

// places follows the values of the function that path names, to a fixed point: there are finitely many places.
func (w *fieldWrites) places(path string) map[ir.LocalID]map[int]bool {
	if at, ok := w.at[path]; ok {
		return at
	}
	at := map[ir.LocalID]map[int]bool{}
	w.at[path] = at
	changed := true
	add := func(l ir.LocalID, i int) {
		if at[l] == nil {
			at[l] = map[int]bool{}
		}
		if !at[l][i] {
			at[l][i], changed = true, true
		}
	}
	for l := range w.fn.Locals {
		if i, ok := w.typePlace(path, ir.LocalID(l)); ok {
			add(ir.LocalID(l), i)
		}
	}
	if len(at) == 0 {
		return at // the function has no value of the type
	}
	// what a value of the class is not: a copy of what it was read from
	refers := func(l ir.LocalID) bool { return w.fn.Locals[l].Class != ir.ClassStruct }
	for changed {
		changed = false
		for _, b := range w.fn.Blocks {
			for _, in := range b.Instrs {
				switch in.Op {
				case ir.OpCopy, ir.OpConvert, ir.OpTypeAssert, ir.OpLoad:
					if len(in.Args) == 1 && len(in.Dsts) > 0 && refers(in.Dsts[0]) {
						for i := range at[in.Args[0]] {
							add(in.Dsts[0], i)
						}
					}
				case ir.OpStore: // a variable that stayed in memory
					if len(in.Args) == 2 && refers(in.Args[1]) {
						for i := range at[in.Args[1]] {
							add(in.Args[0], i)
						}
					}
				case ir.OpFieldLoad, ir.OpAddrOf:
					field := in.Field
					if in.Op == ir.OpAddrOf {
						if len(in.Path) != 1 || in.Path[0].Kind != ir.StepField {
							continue
						}
						field = in.Path[0].Field
					}
					if len(in.Args) == 0 || len(in.Dsts) != 1 || !refers(in.Dsts[0]) {
						continue
					}
					for i := range at[in.Args[0]] {
						if rest, ok := restBelow(path, i, field); ok {
							add(in.Dsts[0], len(path)-len(rest)-min(len(rest), 1))
						}
					}
				}
			}
		}
	}
	return at
}

// fieldWriteSites are the sites of the assignment at `at`: one for each category, and each set of labels that it takes.
func fieldWriteSites(writes []fieldWrite, at *IRRef, pos ir.Pos) []*Site {
	var out []*Site
	byKey := map[string]*Site{}
	for _, w := range writes {
		s := w.sink
		s.Field = w.rest
		key := s.Category + "\x00" + strings.Join(acceptsOf([]model.Sink{s}), "\x00")
		site := byKey[key]
		if site == nil {
			site = &Site{Role: RoleSink, Kind: KindFieldWrite, Symbol: s.Symbol, Category: s.Category, Labels: acceptsOf([]model.Sink{s}), IR: at, irpos: pos}
			byKey[key] = site
			out = append(out, site)
		}
		if !slices.ContainsFunc(site.Sink, func(o model.Sink) bool { return o.Field == s.Field }) {
			site.Sink = append(site.Sink, s)
		}
	}
	return out
}
