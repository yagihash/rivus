package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A store that overwrites a place of a cell of the function whole takes away what was written there before: in
// `x := source(); p := &x; x = "k"; sink(*p)` the read through p sees "k" only. Cells add and never take away, so the read is
// told to leave out an element when every write of it (cellorder.go) is overwritten on all the ways to the read.
//
// A store is such a strong write where all of these hold, decided from the function alone before the analysis runs (so the
// answer is the same in every pass and every run):
//
//   - it is a store or a field store whose address is one place of one cell of cellorder.go (the address is that variable
//     itself or a field of it, no other cell is a possible target, and the write is not one that goes through a pointer
//     that was loaded: ptrAlias);
//   - the path of the place is exact: fields and `*` only (no element, however it is written, no view of a slice; but the
//     update of a key of a map that has a cell of its own, whose element "[k]" is the last segment), and not
//     cut at the depth limit. A store of a value writes the place and all that is below it, so it overwrites all of that.
//
// A write w of an element at a path is overwritten at the read r when every way from w to r goes through a strong store of
// the place of the element or above it (not w itself). Then the last run of w before a run of r is followed by such a store.
// Where w is a call that goes on after it returns (goesOnAfter), its writes may come after that store once the function
// suspends: every way back from r must also meet such a store before a block that suspends. And where r is then a call of a
// function that reads after it has suspended (readsLate), those writes may have run by the time it reads: nothing is
// overwritten.
// What the store writes itself is another element, with the store as its writer: it stays for the read.
// A call or a goroutine that writes a cell is not seen from here. The cells they could write are not these cells (their
// address leaves, or the cell is seeded: any) but the escaped cells of strongescaped.go, where storedSinceOtherCode covers
// the calls: a store counts only while no other code runs after it. The exception is a call of a function of the project that
// keeps the address to itself and overwrites its place of it, or returns it as its result, which is then looked at as the
// address is (strongcall.go). A call that overwrites is a strong write itself, and a write of the cell as well.

type strongWrite struct {
	in   *sg.Instr
	path string
}

// initStrong finds the strong writes of the cells. Called by initOrder once the cells are known.
func (s *state) initStrong() {
	if !s.locsComplete {
		return // a cut fixed point may hold one location of several: no write is the only one
	}
	o := s.order
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			var addr []Loc
			var val *sg.Value
			var alias map[Loc]bool
			switch in.Op {
			case ir.OpStore:
				if len(in.Args) != 2 {
					continue
				}
				addr, val, alias = s.locs(in.Args[0]), in.Args[1], s.ptrAliasLocs(in.Args[0])
			case ir.OpFieldStore:
				if len(in.Args) != 2 || in.IR == nil {
					continue
				}
				addr, val, alias = suffix(s.locs(in.Args[0]), in.IR.Field), in.Args[1], s.aliasSuffix(in.Args[0], in.IR.Field)
			case ir.OpIndexStore:
				// the update of a key of a map that has a cell of its own, with a value that is not a pointer: it writes
				// over what the cell of the key held (goir/mapelem.go: the delete of a constant key is one)
				if len(in.Args) != 3 || in.IR == nil || !in.IR.Keyed || in.IR.Elem == 0 || pointerLike(in.Args[2]) {
					continue
				}
				addr, val = s.elemLocs(in, s.locs(in.Args[0]), false), in.Args[2]
			case ir.OpCall:
				s.initStrongCall(in)
				continue
			default:
				continue
			}
			if len(addr) != 1 || len(alias) > 0 || val == nil {
				continue
			}
			c := o.cells[addr[0].Root]
			if c == nil || (c.escaped != nil && madeBy(in.Args[0]) != c.escaped) {
				continue
			}
			p := addr[0].Path
			if in.Op == ir.OpStore && !s.uncutAddr(in.Args[0], p) {
				continue
			}
			if pointerLike(val) {
				p = pathJoin(p, "*")
			}
			if in.Op == ir.OpIndexStore {
				// the one element "[k]" at the end of the path
				if i := strings.LastIndexByte(p, '/'); i < 0 || !isIdxSeg(p[i+1:]) || strings.Contains(p[:i], "[") {
					continue
				}
			} else if strings.Contains(p, "[") {
				continue
			}
			if cut, trunc := s.trunc(addr[0].Root, p, s.k()); trunc || cut != p {
				continue
			}
			c.strong = append(c.strong, strongWrite{in, p})
		}
	}
}

// uncutAddr reports whether path is certainly the whole path of the address v, for a write that appends no step to it. The
// path of an address is cut at the depth limit with no mark (`&x.a.b.c.d` is then the place of `x.a.b.c`), so one that is as
// long as the limit may stand for a place above the one written, with its siblings; the variable itself is never cut.
func (s *state) uncutAddr(v *sg.Value, path string) bool {
	a := madeBy(v)
	return a.Instr != nil && a.Instr.Op == ir.OpAlloc && path == "" || pathDepth(path) < s.k()
}

// placeRead is the path of the cell that a read takes of an element held at path: what is read of the location src may be an
// element held above it (a struct stored whole, read by a field), and then a store of the place that is read writes over what
// is taken of the element, though not over the rest of it. A read through a pointer held in the cell (a `*` step) is of
// what the pointer pointed to when it was loaded, which a later store into the pointer does not change: the element is then
// looked at where it is held. Only Go: elsewhere a field may hold a reference with no such step.
func placeRead(src, path string, isGo bool) string {
	if isGo && !strings.Contains(src, "*") && pathHasPrefix(untagged(src), untagged(path)) {
		return src
	}
	return path
}

// overwritten reports whether the element at path of the cell, written by w, is overwritten before the read r: every way from
// w to r goes through a strong store of the place (or above it). Where it does, the last run of w before a run of r is
// followed by such a store, which writes over what w wrote. Where no way from w to r exists, w is not seen at all (canRunBefore).
func (s *state) overwritten(c *cellWrites, path string, w, r *sg.Instr) bool {
	ks := c.strongStores(path, w)
	if len(ks) == 0 {
		return false
	}
	o := s.order
	key := killKey{w, r, path, c}
	if v, ok := o.kills[key]; ok {
		return v
	}
	v := !flowReaches(w.Block, w.Index+1, ks, func(in *sg.Instr) bool { return in == r }) &&
		(!s.goesOnAfter(w) || !s.readsLate(r) && storedBack(c, path, r, func(*sg.Instr) bool { return false }))
	if o.kills == nil {
		o.kills = map[killKey]bool{}
	}
	o.kills[key] = v
	return v
}

// strongStores is the strong writes of the cell that overwrite the element at path, but not `not`.
func (c *cellWrites) strongStores(path string, not *sg.Instr) []*sg.Instr {
	var ks []*sg.Instr
	for _, k := range c.strong {
		if k.in != not && pathHasPrefix(untagged(path), k.path) { // a store of a field writes over it in every tag (kindtag.go)
			ks = append(ks, k.in)
		}
	}
	return ks
}

// flowReaches reports whether control can go from the instruction at index i of block b to one that found reports, without
// running any of ks on the way (found is asked first: a call of ks may panic before it writes).
func flowReaches(b *sg.Block, i int, ks []*sg.Instr, found func(*sg.Instr) bool) bool {
	isK := make(map[*sg.Instr]bool, len(ks))
	for _, k := range ks {
		isK[k] = true
	}
	seen := map[*sg.Block]bool{}
	type start struct {
		b    *sg.Block
		from int
	}
	work := []start{{b, i}}
	for len(work) > 0 {
		st := work[len(work)-1]
		work = work[:len(work)-1]
		blocked := false
		for i := st.from; i < len(st.b.Instrs) && !blocked; i++ {
			in := st.b.Instrs[i]
			if found(in) {
				return true
			}
			blocked = isK[in]
		}
		if blocked {
			continue
		}
		for _, x := range st.b.Succs {
			if !seen[x] {
				seen[x] = true
				work = append(work, start{x, 0})
			}
		}
	}
	return false
}
