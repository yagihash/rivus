package goir

import (
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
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
//   - each update of k reaches each lookup of k on a way that no other update of k and no run of the make (a new map) is on:
//     then what the cell holds may be what the lookup reads, and a value that a later update always writes over, or one that
//     only a lookup before it would read, is not in it. Two updates on the two sides of an `if` are both kept; one that is
//     always written over keeps the note.
//   - a delete of the key k (a constant) is a strong write of the cell of k (internal/taint/strong.go), lowered as the
//     update of k with the zero value: it is on all the ways from an update to a lookup or on none (see mapKeyCell),
//     and the map has the cell of the function that its reads look at the order of (Index 1 of the alloc). A delete on one
//     of the two sides of an `if`, in a loop, or of a key that is not a constant is not that: the key is any element.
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
	deleted := map[int][]*ssa.Call{}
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
					// a delete of the key k takes its value out: it is a strong write of the cell of k (below), where the
					// cells can tell it; where they cannot, k is any element (the other keys are not touched)
					k, ok := mapKey(r.Call.Args[1])
					if !ok {
						return
					}
					deleted[k] = append(deleted[k], r)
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
	// the keys that have a cell of their own
	cell := map[int]bool{}
	for k, st := range stores {
		if c.mapKeyCell(m, st, loads[k], deleted[k]) {
			cell[k] = true
		}
	}
	// a delete is a strong write of the cell of its key (taint/strong.go), and the map is a cell of the function whose
	// reads look at the order (the alloc, below): that is so only where every key that is deleted has a cell, and its
	// delete is on none of the ways to a read but on all of them. If one key does not, the deletes are calls as before and
	// the keys that are deleted are any element.
	strong := len(deleted) > 0
	elem, isMap := m.Type().Underlying().(*types.Map)
	for k := range deleted {
		if len(stores[k]) == 0 || !cell[k] || !isMap || classOf(elem.Elem()) == ir.ClassPointer || classOf(elem.Elem()) == ir.ClassContainer {
			strong = false
		}
	}
	for k := range cell {
		if !strong && len(deleted[k]) > 0 {
			continue
		}
		for _, w := range stores[k] {
			c.mapElem[w] = k + 1
		}
		for _, l := range loads[k] {
			c.mapElem[l] = k + 1
		}
		for _, d := range deleted[k] {
			c.mapElem[d] = k + 1
		}
	}
	if strong {
		c.mapCell[m] = true
	}
}

// mapKeyCell decides whether the key with the updates st, the lookups ld and the deletes dels has a cell of its own (the
// conditions are in the comment at the top). For each update w and lookup l:
//
//   - w is live at l: it reaches l on a way that no other update, no delete and no run of the make is on. Then it is in
//     the cell and may be read. Where a delete of the key may also be on a way from w to l, the cell says that the delete
//     is or is not run, which it cannot tell: the key is any element;
//   - or every way from w to l goes through a delete (and one exists): the delete writes over w there, and the analysis
//     leaves it out at l (taint/strong.go).
//
// A way that goes through another update and no delete does not write w over for the cell, so it is not that.
func (c *conv) mapKeyCell(m *ssa.MakeMap, st []*ssa.MapUpdate, ld []*ssa.Lookup, dels []*ssa.Call) bool {
	carry := map[*ssa.MapUpdate]bool{}
	for _, w := range st {
		if len(dels) == 0 && carriesLookup(w, ld) {
			carry[w] = true
		}
	}
	for _, w := range st {
		if carry[w] {
			continue
		}
		stop := map[ssa.Instruction]bool{m: true}
		for _, o := range st {
			if o != w && !carry[o] {
				stop[o] = true
			}
		}
		stopD := map[ssa.Instruction]bool{}
		onlyD := map[ssa.Instruction]bool{}
		for k := range stop {
			stopD[k] = true
		}
		for _, d := range dels {
			stopD[d] = true
			onlyD[d] = true
		}
		for _, l := range ld {
			switch {
			case reaches(w, l, stopD):
				for _, d := range dels {
					if reaches(w, d, nil) && reaches(d, l, nil) {
						return false
					}
				}
			case len(dels) > 0 && !reaches(w, l, onlyD) && reaches(w, l, nil):
			default:
				return false
			}
		}
	}
	return true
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

// carriesLookup reports whether the update w writes back what the key held, with a constant added (`m[k]++`, `m[k] += 1`:
// go/ssa lowers it to `t := m[k]; m[k] = t + 1`): its value is a sum or a difference of a lookup of the same key and a
// constant, the lookup is in the block of w with no other update (of any map: the maps are not compared, as two
// values may be one map) and no delete (of any map) between them. What w writes is then made of what the key held, so it
// does not write over the update that reached the lookup (the cell keeps it, and the value of w holds what the lookup
// found); and nothing the lookup does not see is added to it. Such an update is not one that stops the others (mapKeyCell),
// and its own way to a lookup is not asked for. `m[k] += y` with a y that is not a constant is not that: the taint of y is
// not in what the lookup found.
func carriesLookup(w *ssa.MapUpdate, ld []*ssa.Lookup) bool {
	b, ok := w.Value.(*ssa.BinOp)
	if !ok || (b.Op != token.ADD && b.Op != token.SUB) {
		return false
	}
	var l *ssa.Lookup
	switch x, y := b.X, b.Y; {
	case isIntConst(y):
		l, _ = x.(*ssa.Lookup)
	case isIntConst(x):
		l, _ = y.(*ssa.Lookup)
	}
	if l == nil || l.CommaOk || l.Block() != w.Block() {
		return false
	}
	found := false
	for _, k := range ld {
		found = found || k == l
	}
	if !found {
		return false
	}
	seen := false
	for _, in := range w.Block().Instrs {
		switch in := in.(type) {
		case *ssa.Lookup:
			if in == l {
				seen = true
			}
		case *ssa.MapUpdate:
			if in == w {
				return seen
			}
			if seen {
				return false // another update of any map between the lookup and w
			}
		case *ssa.Call:
			if b, _ := in.Call.Value.(*ssa.Builtin); seen && b != nil && b.Name() == "delete" {
				return false
			}
		}
	}
	return false
}

// isIntConst reports whether v is a constant integer.
func isIntConst(v ssa.Value) bool {
	c, ok := v.(*ssa.Const)
	return ok && c.Value != nil && c.Value.Kind() == constant.Int
}
