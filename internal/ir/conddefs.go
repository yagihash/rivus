package ir

import "slices"

// condDefs is what buildCond reads a condition of one function from.
type condDefs struct {
	f      *Func
	lang   Lang
	defs   map[LocalID]*Instr
	counts map[LocalID]int // how many instructions write the local
	cells  map[LocalID]LocalID
}

func newCondDefs(f *Func) *condDefs {
	d := &condDefs{f: f, lang: LangOf(f.ID), defs: map[LocalID]*Instr{}, counts: map[LocalID]int{}}
	for i := range f.Blocks {
		for j := range f.Blocks[i].Instrs {
			in := &f.Blocks[i].Instrs[j]
			for _, dst := range in.Dsts {
				d.counts[dst]++
				d.defs[dst] = in
			}
		}
	}
	return d
}

// cell is the local that the variable at the address v holds wherever it is read; false when that is not known from the
// function alone.
func (d *condDefs) cell(v LocalID) (LocalID, bool) {
	if d.cells == nil {
		d.cells = onceStored(d.f)
	}
	s, ok := d.cells[v]
	return s, ok
}

// onceStored are the variables (allocs) that hold one stored value at every read, with the local that was stored: the
// address is only loaded from and stored through, one store writes it, and that store follows the alloc in the alloc's own
// block with no load between them (so no read sees the zero value). An address that goes anywhere else (a call, a closure,
// another variable, a return) may be written by code that is not seen here.
func onceStored(f *Func) map[LocalID]LocalID {
	type at struct{ block, index int }
	allocs := map[LocalID]at{}
	for bi := range f.Blocks {
		for i, in := range f.Blocks[bi].Instrs {
			if in.Op == OpAlloc && len(in.Dsts) == 1 {
				allocs[in.Dsts[0]] = at{bi, i}
			}
		}
	}
	stored := map[LocalID]LocalID{}
	stores := map[LocalID]int{}
	early := map[LocalID]bool{} // read before the store, or used in another way
	for bi := range f.Blocks {
		b := &f.Blocks[bi]
		for i, in := range b.Instrs {
			for n, a := range in.Args {
				al, ok := allocs[a]
				if !ok {
					continue
				}
				switch {
				case in.Op == OpLoad && len(in.Args) == 1:
					if al.block == bi && stores[a] == 0 {
						early[a] = true
					}
				case in.Op == OpStore && n == 0 && len(in.Args) == 2 && al.block == bi && i > al.index:
					stores[a]++
					stored[a] = in.Args[1]
				default:
					early[a] = true
				}
			}
		}
		if b.Term.Kind == TermBranch {
			early[b.Term.Cond] = true
		}
		for _, v := range b.Term.Values {
			early[v] = true
		}
	}
	for a := range stored {
		if stores[a] != 1 || early[a] {
			delete(stored, a)
		}
	}
	return stored
}

// storedBefore is what the load reads when the function alone says so although the variable is written again later: the
// load is in the block of the variable's alloc, after a store there (the last one before it is what it reads), and the
// address is only loaded from and stored through.
func storedBefore(f *Func, load *Instr) (LocalID, bool) {
	addr := load.Args[0]
	var out LocalID
	found := false
	var stored LocalID
	for bi := range f.Blocks {
		b := &f.Blocks[bi]
		allocated, written := false, false
		for i := range b.Instrs {
			in := &b.Instrs[i]
			if in.Op == OpAlloc && len(in.Dsts) == 1 && in.Dsts[0] == addr {
				allocated = true
				continue
			}
			for n, a := range in.Args {
				switch {
				case a != addr:
				case in.Op == OpLoad && len(in.Args) == 1:
					if in == load && written {
						out, found = stored, true
					}
				case in.Op == OpStore && n == 0 && len(in.Args) == 2:
					if allocated {
						written, stored = true, in.Args[1]
					}
				default:
					return 0, false
				}
			}
		}
		if b.Term.Kind == TermBranch && b.Term.Cond == addr || slices.Contains(b.Term.Values, addr) {
			return 0, false
		}
	}
	return out, found
}

// onEntry is the parameter that the local still is at the instruction of the entry block: nothing there has written it
// since its param.
func onEntry(f *Func, l LocalID, at *Instr) (int, bool) {
	if len(f.Blocks) == 0 {
		return 0, false
	}
	param, is := 0, false
	for i := range f.Blocks[0].Instrs {
		in := &f.Blocks[0].Instrs[i]
		if in == at {
			return param, is
		}
		if slices.Contains(in.Dsts, l) {
			param, is = in.Index, in.Op == OpParam
		}
	}
	return 0, false
}
