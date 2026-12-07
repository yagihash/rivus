package goir

import (
	"go/constant"
	"go/token"

	"golang.org/x/tools/go/ssa"
)

// The value of a key of a map that a constant names gets a cell of its own, as the element k of an array does (elem.go,
// internal/taint/elemidx.go): a lookup or an update of the map with the constant integer key k below maxFixedElem has
// ir.Instr.Index k+1; any other is any element (0), as before. A cell of its own is a claim that what the analysis reads there is
// all that may be there and nothing more, and the analysis does not take a value out of a cell (a write adds, a delete is
// not followed). So a key is given one only where nothing it does not see can change it:
//
//   - the map is made in this function (a make or a literal: *ssa.MakeMap), and its only uses are lookups, updates, ranges,
//     len and delete with a constant key: it is not given to any other call (clear included), stored but in a local
//     variable of its own, returned, captured, converted or merged by a φ, so no other code reads or writes it;
//   - every update has a constant key below the bound (an update with any other key may write over the value of k);
//   - the key k is not deleted, and each update of k reaches each lookup of k on a way that no other update of k and no
//     run of the make (a new map) is on: then what the cell holds may be what the lookup reads, and a value that a later
//     update always writes over, or one that only a lookup before it would read, is not in it. Two updates on the two
//     sides of an `if` are both kept; one that is always written over keeps the note.
//
// A constant key is a constant of go/ssa, or a local variable that is only ever given that one constant (go/ssa without
// lifting keeps `k := 1` a variable). A key that does not meet the last condition, and every key of a map that does not
// meet the first two, is any element: the read finds the other values as well, and says that the elements are not told
// apart (container_element_imprecision). A range over the map reads any element. The decision is made from the function
// alone, before the analysis runs.

// findMapElems decides, for the lookups and updates of the maps of this function, the Index they carry (0: any element).
func (c *conv) findMapElems() {
	for _, b := range c.fn.Blocks {
		for _, in := range b.Instrs {
			if m, ok := in.(*ssa.MakeMap); ok {
				c.mapElemsOf(m)
			}
		}
	}
}

// mapElemsOf puts in c.mapElem the Index of the lookups and the updates of the map m that have a cell of their own.
//
// The values that hold the map are m and what is loaded from the local variables it is put in (go/ssa without lifting keeps
// a variable in an Alloc: `m := map[int]string{…}` stores m there, and each use loads it; `n := m` is another variable). A
// variable may hold only these values (a store of another map, or of nil, or an address of it that is taken, gives up).
func (c *conv) mapElemsOf(m *ssa.MakeMap) {
	vals := map[ssa.Value]bool{m: true}
	vars := map[*ssa.Alloc]bool{}
	stores := map[int][]*ssa.MapUpdate{}
	loads := map[int][]*ssa.Lookup{}
	deleted := map[int]bool{}
	work := []ssa.Value{m}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		refs := v.Referrers()
		if refs == nil {
			return
		}
		for _, r := range *refs {
			switch r := r.(type) {
			case *ssa.MapUpdate:
				if r.Map != v || r.Key == v || r.Value == v {
					return
				}
				k, ok := mapKey(r.Key)
				if !ok {
					return
				}
				stores[k] = append(stores[k], r)
			case *ssa.Lookup:
				if r.X != v || r.Index == v {
					return
				}
				if k, ok := mapKey(r.Index); ok {
					loads[k] = append(loads[k], r)
				}
			case *ssa.Range, *ssa.DebugRef:
			case *ssa.Call:
				switch b, _ := r.Call.Value.(*ssa.Builtin); {
				case b == nil || len(r.Call.Args) == 0 || r.Call.Args[0] != v:
					return
				case b.Name() == "len" && len(r.Call.Args) == 1:
				case b.Name() == "delete" && len(r.Call.Args) == 2 && r.Call.Args[1] != v:
					// a delete of the key k takes its value out, which the cells do not tell: k is any element, as
					// when it is written twice (the other keys are not touched)
					k, ok := mapKey(r.Call.Args[1])
					if !ok {
						return
					}
					deleted[k] = true
				default:
					return
				}
			case *ssa.Store:
				if r.Addr == v {
					continue // a store into the variable: what it stores is checked below
				}
				a, ok := r.Addr.(*ssa.Alloc)
				if !ok || r.Val != v || a.Heap || a.Parent() != c.fn {
					return
				}
				if !vars[a] {
					vars[a] = true
					work = append(work, a)
				}
			case *ssa.UnOp:
				a, ok := v.(*ssa.Alloc)
				if !ok || r.Op != token.MUL || !vars[a] {
					return
				}
				if !vals[r] {
					vals[r] = true
					work = append(work, r)
				}
			default:
				return
			}
		}
	}
	// every store into one of the variables stores a value that holds the map
	for a := range vars {
		for _, r := range *a.Referrers() {
			if st, ok := r.(*ssa.Store); ok && (st.Addr != ssa.Value(a) || !vals[st.Val]) {
				return
			}
		}
	}
	for k, st := range stores {
		if deleted[k] {
			continue
		}
		ok := true
		for _, w := range st {
			stop := map[ssa.Instruction]bool{m: true}
			for _, o := range st {
				if o != w {
					stop[o] = true
				}
			}
			for _, l := range loads[k] {
				if !reaches(w, l, stop) {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		for _, w := range st {
			c.mapElem[w] = k + 1
		}
		for _, l := range loads[k] {
			c.mapElem[l] = k + 1
		}
	}
}

// mapKey is k for a constant integer key k below maxFixedElem: a constant, or the load of a local variable that is given
// only that constant.
func mapKey(v ssa.Value) (int, bool) {
	if u, ok := v.(*ssa.UnOp); ok && u.Op == token.MUL {
		v = onlyConst(u.X)
	}
	c, ok := v.(*ssa.Const)
	if !ok || c.Value == nil || c.Value.Kind() != constant.Int {
		return 0, false
	}
	k, exact := constant.Int64Val(c.Value)
	if !exact || k < 0 || k >= maxFixedElem {
		return 0, false
	}
	return int(k), true
}

// onlyConst is the constant that the local variable a always holds (nil when it is not one): every store into it stores
// that constant, and its address is used for nothing else than loads. The first store is where the variable is declared, so no
// load reads it before (the zero value would be another constant: `var k int` stores 0 too).
func onlyConst(a ssa.Value) ssa.Value {
	al, ok := a.(*ssa.Alloc)
	if !ok || al.Heap {
		return nil
	}
	var c *ssa.Const
	for _, r := range *al.Referrers() {
		switch r := r.(type) {
		case *ssa.Store:
			x, ok := r.Val.(*ssa.Const)
			if !ok || r.Addr != a || x.Value == nil || (c != nil && !constant.Compare(c.Value, token.EQL, x.Value)) {
				return nil
			}
			c = x
		case *ssa.UnOp:
			if r.Op != token.MUL {
				return nil
			}
		case *ssa.DebugRef:
		default:
			return nil
		}
	}
	if c == nil {
		return nil
	}
	return c
}

// reaches reports whether a run of to may follow a run of from with none of the instructions of stop between them.
func reaches(from, to ssa.Instruction, stop map[ssa.Instruction]bool) bool {
	// scan reads the block b from its instruction i: whether to is met before an instruction of stop, and whether the end is
	scan := func(b *ssa.BasicBlock, i int) (found, through bool) {
		for _, in := range b.Instrs[i:] {
			switch {
			case in == to:
				return true, false
			case stop[in]:
				return false, false
			}
		}
		return false, true
	}
	start := from.Block()
	at := 0
	for i, in := range start.Instrs {
		if in == from {
			at = i + 1
		}
	}
	found, through := scan(start, at)
	if found {
		return true
	}
	if !through {
		return false
	}
	seen := map[*ssa.BasicBlock]bool{}
	work := append([]*ssa.BasicBlock(nil), start.Succs...)
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[b] {
			continue
		}
		seen[b] = true
		found, through := scan(b, 0)
		if found {
			return true
		}
		if through {
			work = append(work, b.Succs...)
		}
	}
	return false
}
