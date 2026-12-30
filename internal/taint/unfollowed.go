package taint

import (
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A Go method that makes an object holding a parameter or the receiver says no alias of it (constructorAliases), unless a
// constructor that it calls handed it back (handedOnAliases). A write that its caller makes through the result of the others
// does not reach the argument. The summary still says what the object holds
// (Summary.Unfollowed), and nothing applies it: it only tells whether the caller does what the alias would matter for, which
// is to write tainted data through the result and then read what the argument holds. Then the call has a note.

const unfollowedDetail = "alias_unfollowed: this method returns an object that holds what it was passed (or its receiver), and a write made through that object is not followed to it: the later read here of what was passed may not have what was written (rivus' limit, not the code's)"

// distinctAliases sorts the entries of Summary.Unfollowed and drops the repeats. They are not bounded as Aliases are
// (boundAliases): no caller makes aliases of them, so they do not grow along calls. They are those of the method's own stores
// and of what the objects that it hands back hold, which each walk bounds (heldParams).
func distinctAliases(out []AliasOut) []AliasOut {
	sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
	return dedupAliases(out)
}

// heldRead is a place that an instruction reads.
type heldRead struct {
	in  *sg.Instr
	loc Loc
}

// unfollowedNotes says unfollowedDetail for each call whose result is written through and whose argument is read afterwards.
// Only what this function itself does is looked at: not a read that its callers make.
func (s *state) unfollowedNotes() {
	if s.inDep() {
		return
	}
	var reads []heldRead // made when first asked for
	var at map[cpos][]*sg.Instr
	for _, in := range s.aliasCalls {
		fns, bindings := s.callees(in)
		if len(fns) != 1 || fns[0].fn == nil {
			continue
		}
		sum := s.sumOf(fns[0].fn)
		if sum == nil || len(sum.Unfollowed) == 0 {
			continue
		}
		argv := append(append([]*sg.Value(nil), in.Args...), bindings...)
		if slices.ContainsFunc(sum.Unfollowed, func(a AliasOut) bool {
			if a.Index >= len(in.Dsts) || a.Param >= len(argv) || argv[a.Param] == nil {
				return false
			}
			cm := s.cells[own(in.Dsts[a.Index])]
			// a write through the pointer in the cell (of a copy: through a pointer inside it, not to a field of its own)
			below := a.Path + "/*"
			if a.Kind == aliasCopy {
				below = a.Path
			}
			for p, set := range cm {
				if !pathHasPrefix(p, below) || a.Kind == aliasCopy && !throughPointer(p[len(below):]) {
					continue
				}
				for e, w := range set {
					if w == nil || isFuncElem(e) || w.pos == packPos(in.Pos) {
						continue // (what the call itself put there is not a write of the caller)
					}
					if at == nil {
						reads, at = s.heldReads()
					}
					for _, t := range s.locs(argv[a.Param]) {
						if readAfter(reads, at[w.pos], Loc{t.Root, t.Path + a.TPath + p[len(below):]}) {
							return true
						}
					}
				}
			}
			return false
		}) {
			s.newNote(in, KindDepthLimit, unfollowedDetail, s.eng.funcID(fns[0].fn))
		}
	}
}

// heldReads are what the instructions of the function read, and the instructions by their position. A load reads its address;
// a call, a return, a panic, a closure, a conversion (`string(b)`) and a store (also into a package variable) read what the
// values that they are given hold.
func (s *state) heldReads() (reads []heldRead, at map[cpos][]*sg.Instr) {
	at = map[cpos][]*sg.Instr{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			at[packPos(in.Pos)] = append(at[packPos(in.Pos)], in)
			var locs []Loc
			var given []*sg.Value
			switch in.Op {
			case ir.OpFieldLoad:
				locs = suffix(s.locs(in.Args[0]), in.IR.Field)
			case ir.OpIndexLoad:
				locs = s.elemLocs(in, s.locs(in.Args[0]), false)
			case ir.OpLoad, ir.OpGlobalLoad:
				locs = s.loadAddr(in)
			case ir.OpCall, sg.OpReturn, sg.OpThrow, ir.OpMakeClosure, ir.OpConvert, ir.OpGlobalStore:
				given = in.Args
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
				given = []*sg.Value{storedValue(in)}
			}
			for _, v := range given {
				if v == nil {
					continue
				}
				locs = append(locs, s.locs(v)...)
				for _, p := range ifacePointers(v) {
					locs = append(locs, s.locs(p)...)
				}
			}
			for _, l := range locs {
				reads = append(reads, heldRead{in, l})
			}
		}
	}
	return reads, at
}

// readAfter says whether a read that can run after one of the writes reads t, a part of it or the whole that it is a part of.
func readAfter(reads []heldRead, writes []*sg.Instr, t Loc) bool {
	for _, r := range reads {
		if r.loc.Root != t.Root || !pathCovers(r.loc.Path, t.Path) && !pathCovers(t.Path, r.loc.Path) {
			continue
		}
		for _, w := range writes {
			if r.in != w && !storeBeforeCall(r.in, w) {
				return true
			}
		}
	}
	return false
}
