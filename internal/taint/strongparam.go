package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A store through a parameter's pointee (`n.St.Last = ev.Msg`) followed, in the same block, by a read of the same place
// (`n.Out.Text("last", n.St.Last)`) reads what the store wrote and nothing of what the caller held there before. The cell of the
// parameter holds the caller's content as the symbolic element of the parameter (seed), and cells add and never take away, so the
// read saw it too, and the summary said "what the caller held in Last reaches Text" where the caller's value is gone at that read.
//
// The read leaves out that symbolic element (and only it: what the function wrote stays, and so do the real elements of a source
// parameter) when all of these hold, decided from the instructions of the function alone:
//
//   - a store or a field store whose address is one place of one parameter (no other cell is a possible target, no pointer
//     alias of the address: ptrAlias), the path exact (fields and `*`, no element, not cut at the depth limit), of a value that
//     is not a pointer;
//   - it is before the read in the same block, and nothing between the two writes or calls (a call, a store of any kind): a call
//     or a store through another pointer could write the same object, and the caller's cell holds what it wrote;
//   - the read is of that place or below it, through the same parameter, and has no pointer alias of its address.
//
// A strong store on one branch only, or in a block that the read is not in, is not one: the weak update stays there. A store of a value
// that holds that symbolic element itself (`*a = *a`; `b := *a; b.A = "k"; *a = b`; `*a = edit(*a)`) writes a copy of what the caller
// held, so the read sees the caller's content through it, unless the part that is read was written in the copy on every way to the
// store (writeback.go: `a.A` after the second form). Where that cannot be told, the element is read with a note.

// paramStrong is a store that overwrites a place of what a parameter points to.
type paramStrong struct {
	in   *sg.Instr
	root Root
	path string
	val  *sg.Value // what is stored
}

// paramStrongs finds the strong stores of the function (once: it depends on the function alone).
func (s *state) paramStrongs() []paramStrong {
	if s.pstrongDone {
		return s.pstrong
	}
	s.pstrongDone = true
	if !s.isGo {
		return nil
	}
	params := map[Root]bool{}
	for _, p := range s.fn.Params {
		params[own(p)] = true
	}
	for _, b := range s.fn.Blocks {
		for _, e := range b.Edges {
			if e.Kind == ir.EdgeException || e.Kind == ir.EdgeDefer {
				return nil
			}
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			var addr []Loc
			var alias map[Loc]bool
			switch in.Op {
			case ir.OpStore:
				if len(in.Args) != 2 {
					continue
				}
				addr, alias = s.locs(in.Args[0]), s.ptrAliasLocs(in.Args[0])
			case ir.OpFieldStore:
				if len(in.Args) != 2 || in.IR == nil || in.IR.Field == "" {
					continue
				}
				addr, alias = suffix(s.locs(in.Args[0]), in.IR.Field), s.aliasSuffix(in.Args[0], in.IR.Field)
			default:
				continue
			}
			if len(addr) != 1 || len(alias) > 0 || pointerLike(in.Args[1]) || !params[addr[0].Root] {
				continue
			}
			p := addr[0].Path
			if strings.Contains(p, "[") {
				continue
			}
			if cut, trunc := s.trunc(addr[0].Root, p, s.k()); trunc || cut != p {
				continue
			}
			s.pstrong = append(s.pstrong, paramStrong{in, addr[0].Root, p, in.Args[1]})
		}
	}
	return s.pstrong
}

// seedRead says how a read takes the incoming symbolic element of a place that a store wrote before it: it leaves it out, or, with a
// note, takes it although the store may have overwritten it.
type seedRead struct {
	note *Uncertainty // nil: left out
}

const overwriteUnresolvedDetail = "a copy of what a parameter points to was written back there before this read, and whether the part that is read was written in the copy is not told: what the caller held there may be gone"

// dropIncoming is called before the read at in of the locations src: it marks how the read takes the incoming symbolic element of the
// places that were written (copyLocSkipping), and gives back the function that clears the marks.
func (s *state) dropIncoming(in *sg.Instr, src []Loc, alias map[Loc]bool) func() {
	if len(alias) > 0 || !s.locsComplete {
		return func() {}
	}
	ks := s.paramStrongs()
	if len(ks) == 0 {
		return func() {}
	}
	var marked []Loc
	for _, l := range src {
		for _, k := range ks {
			if p := untagged(l.Path); k.root == l.Root && pathHasPrefix(p, k.path) && quietBetween(k.in, in) {
				var r seedRead
				switch s.backPart(k.val, p[len(k.path):], l.Root) {
				case backCopy:
					continue
				case backUnknown:
					r.note = s.pathNote(KindOverwriteUnresolved, overwriteUnresolvedDetail, k.in.Pos)
				}
				if s.seedReads == nil {
					s.seedReads = map[Loc]seedRead{}
				}
				s.seedReads[l] = r
				marked = append(marked, l)
				break
			}
		}
	}
	if len(marked) == 0 {
		return func() {}
	}
	return func() {
		for _, l := range marked {
			delete(s.seedReads, l)
		}
	}
}

// quietBetween reports whether k is before r in one block, with no call and no write between them. A write is what mayWrite says: a
// store of any kind, and also an instruction that makes a closure (it may write what it closes over later) or one that rivus does not
// model (OpUnsupported).
func quietBetween(k, r *sg.Instr) bool {
	if k.Block != r.Block || k.Index >= r.Index {
		return false
	}
	for _, x := range k.Block.Instrs[k.Index+1 : r.Index] {
		if x.Op == ir.OpCall || mayWrite(x.Op) {
			return false
		}
	}
	return true
}

// backPart says what the stored value v holds at rel of what the parameter of root held. A value that does not hold the seeded
// element is another value.
func (s *state) backPart(v *sg.Value, rel string, root Root) backFate {
	other := func(v *sg.Value) backFate {
		if s.copiesSeed(v, root) {
			return backCopy
		}
		return backOver
	}
	if other(v) == backOver {
		return backOver
	}
	return s.writtenBack(s.fn, v, rel, 0, other)
}

// copiesSeed reports whether v holds, at its own place, the symbolic element that the parameter of root was seeded with: what is
// stored is then a copy of what the caller held. It only comes to hold more while the function is analysed, so a read that left the
// element out before the value held it adds it when it is looked at again.
func (s *state) copiesSeed(v *sg.Value, root Root) bool {
	return slices.ContainsFunc(s.collect(Loc{own(v), ""}), func(f found) bool { return f.Rel == "" && s.isSeed(f, root) })
}

// isSeed reports whether f is the symbolic element that the parameter of root was seeded with (seedParam), whatever cell holds it.
func (s *state) isSeed(f found, root Root) bool {
	idx, ok := s.paramRoot[root]
	return ok && f.E.Kind == Param && f.Orig.Kind == Param && int(f.Orig.Param) == idx && f.Orig.Path() == "" && f.Orig.Mods() == ""
}

// seedReadOf is how the read takes f, found in src: ok when f is the seed of the parameter of src, found at the root of its cell, and
// the read is one that a store marked.
func (s *state) seedReadOf(src Loc, f found) (seedRead, bool) {
	if len(s.seedReads) == 0 {
		return seedRead{}, false
	}
	r, ok := s.seedReads[src]
	return r, ok && f.Cell == (Loc{src.Root, ""}) && s.isSeed(f, src.Root)
}
